package productdatacreate

import (
	"context"
	"pratice-test/domain/domerror"
	"pratice-test/domain/entity"
	"pratice-test/pkg/logger"
)

type interactor struct {
	outport Outport
}

func NewUsecase(outport Outport) Inport {
	return &interactor{outport: outport}
}

func (i *interactor) Execute(ctx context.Context, req InportRequest) (*InportResponse, error) {
	logger.Info(ctx, "Execute CALLED interacot >> create product")

	// typeProductID, _ := strconv.ParseInt(req.TypeProductID, 10, 64)

	_, err := i.outport.GetTypeProductByID(ctx, req.TypeProductID)
	if err != nil {
		return nil, domerror.ErrTypeProdukNotFound
	}

	newProduct := &entity.Product{
		SKU:           req.SKU,
		Name:          req.Name,
		TypeProductID: req.TypeProductID,
		Description:   req.Description,
		Price:         req.Price,
		Unit:          req.Unit,
		Stock:         req.Stock,
	}

	err = i.outport.SaveProduct(ctx, newProduct)
	if err != nil {
		return nil, err
	}

	return &InportResponse{
		ID:   newProduct.Id,
		Name: newProduct.Name,
	}, nil
}
