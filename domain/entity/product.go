package entity

import "time"

const (
	TableProduct = "products"
)

type Product struct {
	Id              int64
	SKU             string
	Name            string
	TypeProductID   int64
	TypeProductName string
	Description     string
	Unit            string
	Stock           int64
	Price           float64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
