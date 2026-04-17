package repository

import (
	"context"
	"pratice-test/domain/entity"
)

type CreateProductRepo interface {
	SaveProduct(ctx context.Context, product *entity.Product) error
}

type ReadProductRepo interface {
	GetAllProducts(ctx context.Context, name string, typeID string, limit int, offset int, sortBy string, sortOrder string) ([]entity.Product, error)
	GetProductByID(ctx context.Context, id int64) (*entity.Product, error)
}

type UpdateProductRepo interface {
	UpdateProduct(ctx context.Context, product *entity.Product) error
}

type DeleteProductRepo interface {
	DeleteProduct(ctx context.Context, id int64) error
}

type HelperProductRepo interface {
	CountProducts(ctx context.Context, name string, typeID string) (int64, error)
}
