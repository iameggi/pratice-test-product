package typeproductdataupdate

import (
	"context"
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
	logger.Info(ctx, "Execute >> update type product", "data >>", req.ID)

	updateData := &entity.TypeProduct{
		Id:          req.ID,
		Name:        req.Name,
		Description: req.Description,
	}

	err := i.outport.UpdateTypeProduct(ctx, updateData)
	if err != nil {
		return nil, err
	}

	return &InportResponse{
		ID: updateData.Id,
	}, nil
}
