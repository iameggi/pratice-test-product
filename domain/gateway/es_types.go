package gateway

import "pratice-test/domain/entity"

// esProductDoc is the gateway-private DTO for an Elasticsearch product document.
// CreatedAt / UpdatedAt are deliberately excluded — they are persistence concerns,
// not search concerns.
type esProductDoc struct {
	ID              int64   `json:"id"`
	SKU             string  `json:"sku"`
	Name            string  `json:"name"`
	TypeProductID   int64   `json:"type_product_id"`
	TypeProductName string  `json:"type_product_name"`
	Description     string  `json:"description"`
	Unit            string  `json:"unit"`
	Stock           int64   `json:"stock"`
	Price           float64 `json:"price"`
}

// newESDoc maps a domain entity to the gateway-private ES document type.
// All field mapping is centralised here — callers never repeat the conversion.
func newESDoc(p *entity.Product) esProductDoc {
	return esProductDoc{
		ID:              p.Id,
		SKU:             p.SKU,
		Name:            p.Name,
		TypeProductID:   p.TypeProductID,
		TypeProductName: p.TypeProductName,
		Description:     p.Description,
		Unit:            p.Unit,
		Stock:           p.Stock,
		Price:           p.Price,
	}
}

// esSearchResponse is the gateway-private DTO for parsing an ES search response.
type esSearchResponse struct {
	Hits struct {
		Hits []struct {
			Source esProductDoc `json:"_source"`
		} `json:"hits"`
	} `json:"hits"`
}

const productIndexMapping = `{
  "mappings": {
    "properties": {
      "id":               {"type": "long"},
      "sku":              {"type": "keyword"},
      "name":             {"type": "text", "analyzer": "standard"},
      "type_product_id":  {"type": "long"},
      "type_product_name":{"type": "keyword"},
      "description":      {"type": "text", "analyzer": "standard"},
      "unit":             {"type": "keyword"},
      "stock":            {"type": "long"},
      "price":            {"type": "double"}
    }
  }
}`
