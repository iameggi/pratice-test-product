package typeproductdatareadone

import "context"

type Inport interface {
	Execute(ctx context.Context, req InportRequest) (*InportResponse, error)
}

type InportRequest struct {
	ID int64
}

type InportResponse struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}
