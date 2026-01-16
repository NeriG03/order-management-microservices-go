package repository

import (
	"context"

	"github.com/NeriG03/product-service/internal/domain/entity"
)

type ProductRepository interface {
	CreateProduct(ctx context.Context, product entity.Product) (string, error)
	GetProductByID(ctx context.Context, id string) (*entity.Product, error)
	GetAllProducts(ctx context.Context) ([]entity.Product, error)
	UpdateProduct(ctx context.Context, id string, product entity.Product) error
	DeleteProduct(ctx context.Context, id string) error
}
