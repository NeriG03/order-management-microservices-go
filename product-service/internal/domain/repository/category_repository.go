package repository

import (
	"context"

	"github.com/NeriG03/product-service/internal/domain/entity"
)

type CategoryRepository interface {
	CreateCategory(ctx context.Context, category entity.Category) (int64, error)
	GetCategoryByID(ctx context.Context, id int64) (*entity.Category, error)
	GetAllCategories(ctx context.Context) ([]entity.Category, error)
	UpdateCategory(ctx context.Context, id int64, category entity.Category) error
	DeleteCategory(ctx context.Context, id int64) error
}
