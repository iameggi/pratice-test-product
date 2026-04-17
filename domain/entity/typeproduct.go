package entity

import "time"

const (
	TableTypeProduct = "type_products"
)

type TypeProduct struct {
	Id          int64
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
