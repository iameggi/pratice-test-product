package typeproductdatadelete

import "context"

type Inport interface {
	Execute(ctx context.Context, req InportRequest) (*InportResponse, error)
}

type InportRequest struct {
	ID int64
}

type InportResponse struct {
	ID int64 `json:"id"`
}
