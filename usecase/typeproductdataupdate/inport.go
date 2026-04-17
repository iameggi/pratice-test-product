package typeproductdataupdate

import (
	"context"
	"pratice-test/domain/request"
)

type Inport interface {
	Execute(ctx context.Context, req InportRequest) (*InportResponse, error)
}

type InportRequest struct {
	ID int64 `json:"-"`
	request.UpdateTypeProductRequest
}

type InportResponse struct {
	ID int64 `json:"id"`
}
