package productdataupdate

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
	logger.Info(ctx, "Execute >> update product", "data >>", req.ID)

	// typeProductID, _ := strconv.ParseInt(req.TypeProductID, 10, 64)

	_, err := i.outport.GetTypeProductByID(ctx, req.TypeProductID)
	if err != nil {
		return nil, domerror.ErrTypeProdukNotFound
	}

	updateData := &entity.Product{
		Id:            req.ID,
		SKU:           req.SKU,
		Name:          req.Name,
		Description:   req.Description,
		TypeProductID: req.TypeProductID,
		Unit:          req.Unit,
		Stock:         req.Stock,
		Price:         req.Price,
	}

	err = i.outport.UpdateProduct(ctx, updateData)
	if err != nil {
		return nil, err
	}

	return &InportResponse{
		ID: updateData.Id,
	}, nil
}
