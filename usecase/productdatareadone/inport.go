package productdatareadone

import (
	"context"
)

type Inport interface {
	Execute(ctx context.Context, req InportRequest) (*InportResponse, error)
}

type InportRequest struct {
	ID int64
}

type InportResponse struct {
	ID              int64   `json:"id"`
	Name            string  `json:"name"`
	Description     string  `json:"description"`
	Price           float64 `json:"price"`
	Unit            string  `json:"unit"`
	Stock           int64   `json:"stock"`
	TypeProductId   int64   `json:"type_product_id"`
	TypeProductName string  `json:"type_product_name"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}
