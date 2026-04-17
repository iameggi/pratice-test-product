package typeproductdatacreate

import (
	"context"
	"pratice-test/domain/request"
)

type Inport interface {
	Execute(ctx context.Context, req InportRequest) (*InportResponse, error)
}

type InportRequest struct {
	request.CreateTypeProductRequest
}

type InportResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}
