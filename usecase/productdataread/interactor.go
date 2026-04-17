package productdataread

import "context"

type interactor struct {
	outport Outport
}

func NewUsecase(outport Outport) Inport {
	return &interactor{outport: outport}
}

func (i *interactor) Execute(ctx context.Context, req InportRequest) (*InportResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 10
	}

	offset := (req.Page - 1) * req.Limit

	products, err := i.outport.GetAllProducts(ctx, req.FilterByName, req.TypeProductID, req.Limit, offset, req.SortBy, req.SortOrder)
	if err != nil {
		return nil, err
	}

	totalCount, err := i.outport.CountProducts(ctx, req.FilterByName, req.TypeProductID)
	if err != nil {
		return nil, err
	}

	items := make([]ProductItem, 0)
	for _, p := range products {
		items = append(items, ProductItem{
			ID:              p.Id,
			SKU:             p.SKU,
			Name:            p.Name,
			TypeProductID:   p.TypeProductID,
			TypeProductName: p.TypeProductName,
			Description:     p.Description,
			Unit:            p.Unit,
			Stock:           p.Stock,
			Price:           p.Price,
			CreatedAt:       p.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:       p.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &InportResponse{
		Items:      items,
		TotalCount: totalCount,
		Page:       req.Page,
		Limit:      req.Limit,
	}, nil
}
