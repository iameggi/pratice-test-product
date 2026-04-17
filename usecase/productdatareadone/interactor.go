package productdatareadone

import "context"

type interactor struct {
	outport Outport
}

func NewUsecase(outport Outport) Inport {
	return &interactor{outport: outport}
}

func (i *interactor) Execute(ctx context.Context, req InportRequest) (*InportResponse, error) {
	product, err := i.outport.GetProductByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	return &InportResponse{
		ID:              product.Id,
		Name:            product.Name,
		Description:     product.Description,
		Price:           product.Price,
		Unit:            product.Unit,
		Stock:           product.Stock,
		TypeProductId:   product.TypeProductID,
		TypeProductName: product.TypeProductName,
		CreatedAt:       product.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt:       product.UpdatedAt.Format("2006-01-02 15:04:05"),
	}, nil
}
