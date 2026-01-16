package entity

import (
	"time"

	"github.com/NeriG03/product-service/internal/domain/dto"
)

type Product struct {
	ID          string
	Name        string
	Description string
	Price       float64
	Stock       int
	CategoryID  uint64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (p *Product) ToResponse() *dto.ProductResponse {
	return &dto.ProductResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Stock:       p.Stock,
		CategoryID:  p.CategoryID,
		CreatedAt:   p.CreatedAt,
	}
}
