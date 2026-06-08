package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"pratice-test/domain/entity"
	"pratice-test/pkg/logger"
	"strings"

	"github.com/elastic/go-elasticsearch/v8/esapi"
)

// ensureProductIndex creates the products index with the correct mapping on
// startup if it does not already exist. Uses log (not logger) because it runs
// before any request context exists.
func (g *Gateway) ensureProductIndex() {
	existReq := esapi.IndicesExistsRequest{Index: []string{g.esCfg.Index}}
	res, err := existReq.Do(context.Background(), g.es)
	if err != nil {
		log.Printf("[ES][WARN] check index %q: %v", g.esCfg.Index, err)
		return
	}
	defer res.Body.Close()

	if res.StatusCode == 200 {
		return
	}

	createReq := esapi.IndicesCreateRequest{
		Index: g.esCfg.Index,
		Body:  strings.NewReader(productIndexMapping),
	}
	createRes, err := createReq.Do(context.Background(), g.es)
	if err != nil {
		log.Printf("[ES][WARN] create index %q: %v", g.esCfg.Index, err)
		return
	}
	defer createRes.Body.Close()

	if createRes.IsError() {
		body, _ := io.ReadAll(createRes.Body)
		log.Printf("[ES][WARN] create index %q rejected: %s", g.esCfg.Index, string(body))
	}
}

// InsertProductToElasticsearch upserts a product document into Elasticsearch.
// It implements repository.InsertProductToElasticsearchRepo and is the single
// write path used both by the RabbitMQ consumer and the direct-sync fallback.
func (g *Gateway) InsertProductToElasticsearch(ctx context.Context, p *entity.Product) error {
	if g.es == nil {
		return nil
	}

	logger.Info(ctx, "ES upsert product", "product_id", p.Id, "index", g.esCfg.Index)

	body, err := json.Marshal(newESDoc(p))
	if err != nil {
		return fmt.Errorf("ES marshal product %d: %w", p.Id, err)
	}

	req := esapi.IndexRequest{
		Index:      g.esCfg.Index,
		DocumentID: fmt.Sprintf("%d", p.Id),
		Body:       bytes.NewReader(body),
		Refresh:    "false",
	}
	res, err := req.Do(ctx, g.es)
	if err != nil {
		logger.Error(ctx, "ES upsert request failed", err, "product_id", p.Id)
		return fmt.Errorf("ES index product %d: %w", p.Id, err)
	}
	defer res.Body.Close()

	if res.IsError() {
		b, _ := io.ReadAll(res.Body)
		esErr := fmt.Errorf("status %d: %s", res.StatusCode, string(b))
		logger.Error(ctx, "ES upsert rejected", esErr, "product_id", p.Id)
		return fmt.Errorf("ES index product %d: %w", p.Id, esErr)
	}

	logger.Info(ctx, "ES upsert product ok", "product_id", p.Id)
	return nil
}

// DeleteProductFromElasticsearch removes a product document from Elasticsearch.
// It implements repository.DeleteProductFromElasticsearchRepo.
// A 404 response is treated as success — the document is already absent.
func (g *Gateway) DeleteProductFromElasticsearch(ctx context.Context, id int64) error {
	if g.es == nil {
		return nil
	}

	logger.Info(ctx, "ES delete product", "product_id", id, "index", g.esCfg.Index)

	req := esapi.DeleteRequest{
		Index:      g.esCfg.Index,
		DocumentID: fmt.Sprintf("%d", id),
	}
	res, err := req.Do(ctx, g.es)
	if err != nil {
		logger.Error(ctx, "ES delete request failed", err, "product_id", id)
		return fmt.Errorf("ES delete product %d: %w", id, err)
	}
	defer res.Body.Close()

	if res.IsError() && res.StatusCode != 404 {
		b, _ := io.ReadAll(res.Body)
		esErr := fmt.Errorf("status %d: %s", res.StatusCode, string(b))
		logger.Error(ctx, "ES delete rejected", esErr, "product_id", id)
		return fmt.Errorf("ES delete product %d: %w", id, esErr)
	}

	logger.Info(ctx, "ES delete product ok", "product_id", id)
	return nil
}

// SearchSimilarProducts finds products similar to the given productID using a
// More Like This query, boosting results that share the same type.
func (g *Gateway) SearchSimilarProducts(ctx context.Context, productID int64, typeProductID int64, limit int) ([]entity.Product, error) {
	if g.es == nil {
		return nil, nil
	}

	logger.Info(ctx, "ES search similar products", "product_id", productID, "type_product_id", typeProductID, "limit", limit)

	query := fmt.Sprintf(`{
  "query": {
    "bool": {
      "must": [{
        "more_like_this": {
          "fields": ["name", "description"],
          "like": [{"_index": %q, "_id": "%d"}],
          "min_term_freq": %d,
          "min_doc_freq": %d,
          "max_query_terms": %d
        }
      }],
      "should": [{
        "term": {"type_product_id": {"value": %d, "boost": 2.0}}
      }],
      "must_not": [{"ids": {"values": ["%d"]}}]
    }
  },
  "size": %d
}`, g.esCfg.Index, productID, g.esCfg.MinTermFreq, g.esCfg.MinDocFreq, g.esCfg.MaxQueryTerms, typeProductID, productID, limit)

	req := esapi.SearchRequest{
		Index: []string{g.esCfg.Index},
		Body:  strings.NewReader(query),
	}
	res, err := req.Do(ctx, g.es)
	if err != nil {
		logger.Error(ctx, "ES search request failed", err, "product_id", productID)
		return nil, fmt.Errorf("elasticsearch search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		b, _ := io.ReadAll(res.Body)
		esErr := fmt.Errorf("status %d: %s", res.StatusCode, string(b))
		logger.Error(ctx, "ES search rejected", esErr, "product_id", productID)
		return nil, fmt.Errorf("elasticsearch search: %w", esErr)
	}

	var result esSearchResponse
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		logger.Error(ctx, "ES decode search response failed", err, "product_id", productID)
		return nil, fmt.Errorf("elasticsearch decode response: %w", err)
	}

	products := make([]entity.Product, 0, len(result.Hits.Hits))
	for _, hit := range result.Hits.Hits {
		src := hit.Source
		products = append(products, entity.Product{
			Id:              src.ID,
			SKU:             src.SKU,
			Name:            src.Name,
			TypeProductID:   src.TypeProductID,
			TypeProductName: src.TypeProductName,
			Description:     src.Description,
			Unit:            src.Unit,
			Stock:           src.Stock,
			Price:           src.Price,
		})
	}

	logger.Info(ctx, "ES search similar products ok", "product_id", productID, "results", len(products))
	return products, nil
}
