package persistence

import (
	"context"
	"database/sql"

	"github.com/NeriG03/product-service/internal/domain/entity"
	"github.com/NeriG03/product-service/internal/domain/repository"
)

type PostgresCategoryRepository struct {
	db *sql.DB
}

func NewPostgresCategoryRepository(db *sql.DB) repository.CategoryRepository {
	return &PostgresCategoryRepository{db: db}
}

func (r *PostgresCategoryRepository) CreateCategory(ctx context.Context, category entity.Category) (int64, error) {
	query := `
		INSERT INTO categories (name, description, code)
		VALUES ($1, $2, $3)
		RETURNING id
	`
	var id int64
	err := r.db.QueryRowContext(ctx, query, category.Name, category.Description, category.Code).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *PostgresCategoryRepository) GetCategoryByID(ctx context.Context, id int64) (*entity.Category, error) {
	query := `
		SELECT id, name, description, code, created_at FROM categories WHERE id = $1
	`
	var category entity.Category
	err := r.db.QueryRowContext(ctx, query, id).Scan(&category.ID, &category.Name, &category.Description, &category.Code, &category.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *PostgresCategoryRepository) GetAllCategories(ctx context.Context) ([]entity.Category, error) {
	query := `
		SELECT id, name, description, code, created_at FROM categories
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []entity.Category
	for rows.Next() {
		var category entity.Category
		err := rows.Scan(&category.ID, &category.Name, &category.Description, &category.Code, &category.CreatedAt)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, nil
}

func (r *PostgresCategoryRepository) UpdateCategory(ctx context.Context, id int64, category entity.Category) error {
	query := `
		UPDATE categories SET name = $1, description = $2, code = $3 WHERE id = $4
	`
	_, err := r.db.ExecContext(ctx, query, category.Name, category.Description, category.Code, id)
	if err != nil {
		return err
	}
	return nil
}

func (r *PostgresCategoryRepository) DeleteCategory(ctx context.Context, id int64) error {
	query := `
		DELETE FROM categories WHERE id = $1
	`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	return nil
}
