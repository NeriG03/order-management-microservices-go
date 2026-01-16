package service

import (
	"context"
	"errors"

	"github.com/NeriG03/product-service/internal/domain/dto"
	"github.com/NeriG03/product-service/internal/domain/entity"
	"github.com/NeriG03/product-service/internal/domain/repository"
)

type CategoryService interface {
	GetAllCategories(ctx context.Context) ([]dto.CategoryResponse, error)
	CreateCategory(ctx context.Context, req dto.CategoryRequest) (*dto.CategoryResponse, error)
	GetCategoryByID(ctx context.Context, id int64) (*dto.CategoryResponse, error)
	UpdateCategory(ctx context.Context, id int64, req dto.CategoryUpdateRequest) (*dto.CategoryResponse, error)
	DeleteCategory(ctx context.Context, id int64) error
}

type categoryService struct {
	categoryRepo repository.CategoryRepository
}

func NewCategoryService(categoryRepo repository.CategoryRepository) CategoryService {
	return &categoryService{categoryRepo: categoryRepo}
}

func (s *categoryService) GetAllCategories(ctx context.Context) ([]dto.CategoryResponse, error) {
	categories, err := s.categoryRepo.GetAllCategories(ctx)
	if err != nil {
		return nil, err
	}
	var categoryResponses []dto.CategoryResponse
	for _, category := range categories {
		categoryResponses = append(categoryResponses, dto.CategoryResponse{
			ID:          category.ID,
			Name:        category.Name,
			Description: category.Description,
			Code:        category.Code,
			CreatedAt:   category.CreatedAt,
		})
	}
	return categoryResponses, nil
}

func (s *categoryService) CreateCategory(ctx context.Context, req dto.CategoryRequest) (*dto.CategoryResponse, error) {
	category := entity.Category{
		Name:        req.Name,
		Description: req.Description,
		Code:        req.Code,
	}
	id, err := s.categoryRepo.CreateCategory(ctx, category)
	if err != nil {
		return nil, err
	}
	return &dto.CategoryResponse{
		ID:          id,
		Name:        category.Name,
		Description: category.Description,
		Code:        category.Code,
		CreatedAt:   category.CreatedAt,
	}, nil
}

func (s *categoryService) GetCategoryByID(ctx context.Context, id int64) (*dto.CategoryResponse, error) {
	category, err := s.categoryRepo.GetCategoryByID(ctx, id)
	if err != nil {
		return nil, errors.New("category not found")
	}
	return &dto.CategoryResponse{
		ID:          category.ID,
		Name:        category.Name,
		Description: category.Description,
		Code:        category.Code,
		CreatedAt:   category.CreatedAt,
	}, nil
}

func (s *categoryService) UpdateCategory(ctx context.Context, id int64, req dto.CategoryUpdateRequest) (*dto.CategoryResponse, error) {
	// Primero obtenemos la categoría existente
	existingCategory, err := s.categoryRepo.GetCategoryByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Solo actualizamos los campos que se enviaron (no son nil)
	if req.Name != nil {
		existingCategory.Name = *req.Name
	}
	if req.Description != nil {
		existingCategory.Description = *req.Description
	}
	if req.Code != nil {
		existingCategory.Code = *req.Code
	}

	err = s.categoryRepo.UpdateCategory(ctx, id, *existingCategory)
	if err != nil {
		return nil, err
	}

	// Obtenemos la categoría actualizada para retornar datos frescos
	updatedCategory, err := s.categoryRepo.GetCategoryByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &dto.CategoryResponse{
		ID:          updatedCategory.ID,
		Name:        updatedCategory.Name,
		Description: updatedCategory.Description,
		Code:        updatedCategory.Code,
		CreatedAt:   updatedCategory.CreatedAt,
	}, nil
}

func (s *categoryService) DeleteCategory(ctx context.Context, id int64) error {
	err := s.categoryRepo.DeleteCategory(ctx, id)
	if err != nil {
		return err
	}
	return nil
}
