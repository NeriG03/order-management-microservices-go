package entity

import (
	"time"

	"github.com/NeriG03/product-service/internal/domain/dto"
)

type Category struct {
	ID          int64
	Name        string
	Code        string
	Description string
	Product     []Product
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (c *Category) ToResponse() *dto.CategoryResponse {
	return &dto.CategoryResponse{
		ID:          c.ID,
		Name:        c.Name,
		Description: c.Description,
		Code:        c.Code,
		CreatedAt:   c.CreatedAt,
	}
}
