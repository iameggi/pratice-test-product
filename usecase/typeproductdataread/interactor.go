package typeproductdataread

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

	products, err := i.outport.GetAllTypeProducts(ctx, req.FilterByName, req.Limit, offset)
	if err != nil {
		return nil, err
	}

	totalCount, err := i.outport.CountTypeProducts(ctx, req.FilterByName)
	if err != nil {
		return nil, err
	}

	items := make([]TypeProductItem, 0)
	for _, p := range products {
		items = append(items, TypeProductItem{
			ID:          p.Id,
			Name:        p.Name,
			Description: p.Description,
			CreatedAt:   p.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   p.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	return &InportResponse{
		Items:      items,
		TotalCount: totalCount,
		Page:       req.Page,
		Limit:      req.Limit,
	}, nil
}
