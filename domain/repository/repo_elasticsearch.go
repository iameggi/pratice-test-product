package repository

import (
	"context"
	"pratice-test/domain/entity"
)

type SearchSimilarProductsRepo interface {
	SearchSimilarProducts(ctx context.Context, productID int64, typeProductID int64, limit int) ([]entity.Product, error)
}

type InsertProductToElasticsearchRepo interface {
	InsertProductToElasticsearch(ctx context.Context, product *entity.Product) error
}

type DeleteProductFromElasticsearchRepo interface {
	DeleteProductFromElasticsearch(ctx context.Context, productID int64) error
}
