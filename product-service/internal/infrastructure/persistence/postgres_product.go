package persistence

import (
	"context"
	"database/sql"

	"github.com/NeriG03/product-service/internal/domain/entity"
	"github.com/NeriG03/product-service/internal/domain/repository"
)

type PostgresProductRepository struct {
	db *sql.DB
}

func NewPostgresProductRepository(db *sql.DB) repository.ProductRepository {
	return &PostgresProductRepository{db: db}
}

func (r *PostgresProductRepository) CreateProduct(ctx context.Context, product entity.Product) (string, error) {
	query := `
		INSERT INTO products (name, description, price, stock, category_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	var id string
	err := r.db.QueryRowContext(ctx, query, product.Name, product.Description, product.Price, product.Stock, product.CategoryID).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (r *PostgresProductRepository) GetProductByID(ctx context.Context, id string) (*entity.Product, error) {
	query := `
		SELECT id, name, description, price, stock, category_id, created_at FROM products WHERE id = $1
	`
	var product entity.Product
	err := r.db.QueryRowContext(ctx, query, id).Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Stock, &product.CategoryID, &product.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *PostgresProductRepository) GetAllProducts(ctx context.Context) ([]entity.Product, error) {
	query := `
		SELECT id, name, description, price, stock, category_id, created_at FROM products
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []entity.Product
	for rows.Next() {
		var product entity.Product
		err := rows.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Stock, &product.CategoryID, &product.CreatedAt)
		if err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, nil
}

func (r *PostgresProductRepository) UpdateProduct(ctx context.Context, id string, product entity.Product) error {
	query := `
		UPDATE products SET name = $1, description = $2, price = $3, stock = $4, category_id = $5 WHERE id = $6
	`
	_, err := r.db.ExecContext(ctx, query, product.Name, product.Description, product.Price, product.Stock, product.CategoryID, id)
	if err != nil {
		return err
	}
	return nil
}

func (r *PostgresProductRepository) DeleteProduct(ctx context.Context, id string) error {
	query := `
		DELETE FROM products WHERE id = $1
	`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	return nil
}
