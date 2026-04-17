package typeproductdatacreate

import (
	"context"
	"pratice-test/domain/entity"
)

type interactor struct {
	outport Outport
}

func NewUsecase(o Outport) Inport {
	return &interactor{outport: o}
}

func (i *interactor) Execute(ctx context.Context, req InportRequest) (*InportResponse, error) {
	newTypeProduct := &entity.TypeProduct{
		Name:        req.Name,
		Description: req.Description,
	}

	err := i.outport.SaveTypeProduct(ctx, newTypeProduct)
	if err != nil {
		return nil, err
	}

	return &InportResponse{
		ID:   newTypeProduct.Id,
		Name: newTypeProduct.Name,
	}, nil
}
