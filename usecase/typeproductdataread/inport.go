package typeproductdataread

import (
	"context"
)

type Inport interface {
	Execute(ctx context.Context, req InportRequest) (*InportResponse, error)
}

type InportRequest struct {
	Page         int
	Limit        int
	FilterByName string
}

type TypeProductItem struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type InportResponse struct {
	Items      []TypeProductItem `json:"items"`
	TotalCount int64             `json:"total_count"`
	Page       int               `json:"page"`
	Limit      int               `json:"limit"`
}
