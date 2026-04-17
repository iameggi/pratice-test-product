package repository

import (
	"context"
	"pratice-test/domain/entity"
)

type CreateTypeProductRepo interface {
	SaveTypeProduct(ctx context.Context, typeproduct *entity.TypeProduct) error
}

type GetTypeProductRepo interface {
	GetAllTypeProducts(ctx context.Context, name string, limit int, offset int) ([]entity.TypeProduct, error)
	GetTypeProductByID(ctx context.Context, id int64) (*entity.TypeProduct, error)
}

type UpdateTypeProductRepo interface {
	UpdateTypeProduct(ctx context.Context, typeproduct *entity.TypeProduct) error
}

type DeleteTypeProductRepo interface {
	DeleteTypeProduct(ctx context.Context, id int64) error
}

type HelperTypeProductRepo interface {
	CountTypeProducts(ctx context.Context, name string) (int64, error)
}
