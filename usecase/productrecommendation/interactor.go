package productrecommendation

import (
	"context"
	"pratice-test/pkg/logger"
)

type interactor struct {
	outport Outport
}

func NewUsecase(outport Outport) Inport {
	return &interactor{outport: outport}
}

func (i *interactor) Execute(ctx context.Context, req InportRequest) (*InportResponse, error) {
	logger.Info(ctx, "Execute CALLED interactor >> product recommendation", "product_id", req.ProductID)

	product, err := i.outport.GetProductByID(ctx, req.ProductID)
	if err != nil {
		return nil, err
	}

	limit := req.Limit
	if limit <= 0 || limit > 10 {
		limit = 5
	}

	similar, err := i.outport.SearchSimilarProducts(ctx, product.Id, product.TypeProductID, limit)
	if err != nil {
		logger.Info(ctx, "SearchSimilarProducts error (returning empty)", "err", err)
		similar = nil
	}

	items := make([]RecommendationItem, 0, len(similar))
	for _, p := range similar {
		items = append(items, RecommendationItem{
			ID:              p.Id,
			SKU:             p.SKU,
			Name:            p.Name,
			TypeProductID:   p.TypeProductID,
			TypeProductName: p.TypeProductName,
			Description:     p.Description,
			Unit:            p.Unit,
			Stock:           p.Stock,
			Price:           p.Price,
		})
	}

	return &InportResponse{
		ProductID:       product.Id,
		Recommendations: items,
	}, nil
}
