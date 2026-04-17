package productdataread

import (
	"context"
)

type Inport interface {
	Execute(ctx context.Context, req InportRequest) (*InportResponse, error)
}

type InportRequest struct {
	Page          int
	Limit         int
	FilterByName  string
	TypeProductID string
	SortBy        string
	SortOrder     string
}

type ProductItem struct {
	ID              int64   `json:"id"`
	SKU             string  `json:"sku"`
	Name            string  `json:"name"`
	TypeProductID   int64   `json:"type_product_id"`
	TypeProductName string  `json:"type_product_name"`
	Description     string  `json:"description"`
	Unit            string  `json:"unit"`
	Stock           int64   `json:"stock"`
	Price           float64 `json:"price"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

type InportResponse struct {
	Items      []ProductItem `json:"items"`
	TotalCount int64         `json:"total_count"`
	Page       int           `json:"page"`
	Limit      int           `json:"limit"`
}
