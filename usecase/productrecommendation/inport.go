package productrecommendation

import "context"

type Inport interface {
	Execute(ctx context.Context, req InportRequest) (*InportResponse, error)
}

type InportRequest struct {
	ProductID int64
	Limit     int
}

type RecommendationItem struct {
	ID              int64   `json:"id"`
	SKU             string  `json:"sku"`
	Name            string  `json:"name"`
	TypeProductID   int64   `json:"type_product_id"`
	TypeProductName string  `json:"type_product_name"`
	Description     string  `json:"description"`
	Unit            string  `json:"unit"`
	Stock           int64   `json:"stock"`
	Price           float64 `json:"price"`
}

type InportResponse struct {
	ProductID       int64                `json:"product_id"`
	Recommendations []RecommendationItem `json:"recommendations"`
}
