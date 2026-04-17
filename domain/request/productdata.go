package request

type CreateProductRequest struct {
	SKU           string  `json:"sku" validate:"required,max=100"`
	Name          string  `json:"name" validate:"required,min=3,max=100"`
	Description   string  `json:"description" validate:"min=5,max=255"`
	TypeProductID int64   `json:"type_product" validate:"required"`
	Unit          string  `json:"unit" validate:"required,max=50"`
	Stock         int64   `json:"stock" validate:"required,gt=0"`
	Price         float64 `json:"price" validate:"required,gt=0"`
}

type UpdateProductRequest struct {
	SKU           string  `json:"sku" validate:"required,max=100"`
	Name          string  `json:"name" validate:"required,min=3,max=100"`
	Description   string  `json:"description" validate:"min=5,max=255"`
	TypeProductID int64   `json:"type_product" validate:"required"`
	Unit          string  `json:"unit" validate:"required,max=50"`
	Stock         int64   `json:"stock" validate:"required,gt=0"`
	Price         float64 `json:"price" validate:"required,gt=0"`
}
