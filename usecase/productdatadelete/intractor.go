package productdatadelete

import "context"

type interactor struct {
	outport Outport
}

func NewUsecase(outport Outport) Inport {
	return &interactor{outport: outport}
}

func (i *interactor) Execute(ctx context.Context, req InportRequest) (*InportResponse, error) {
	err := i.outport.DeleteProduct(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	return &InportResponse{
		ID: req.ID,
	}, nil
}
