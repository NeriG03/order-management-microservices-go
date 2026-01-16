package service

import (
	"context"
	"errors"

	"github.com/NeriG03/product-service/internal/domain/dto"
	"github.com/NeriG03/product-service/internal/domain/entity"
	"github.com/NeriG03/product-service/internal/domain/repository"
)

type ProductService interface {
	CreateProduct(ctx context.Context, req dto.ProductRequest) (*dto.ProductResponse, error)
	GetProductByID(ctx context.Context, id string) (*dto.ProductResponse, error)
	GetAllProducts(ctx context.Context) ([]dto.ProductResponse, error)
	UpdateProduct(ctx context.Context, id string, req dto.ProductUpdateRequest) (*dto.ProductResponse, error)
	DeleteProduct(ctx context.Context, id string) error
}

type productService struct {
	productRepo repository.ProductRepository
}

func NewProductService(productRepo repository.ProductRepository) ProductService {
	return &productService{productRepo: productRepo}
}

func (s *productService) CreateProduct(ctx context.Context, req dto.ProductRequest) (*dto.ProductResponse, error) {
	product := entity.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		CategoryID:  req.CategoryID,
	}
	id, err := s.productRepo.CreateProduct(ctx, product)
	if err != nil {
		return nil, err
	}
	return &dto.ProductResponse{
		ID:          id,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
		CategoryID:  product.CategoryID,
		CreatedAt:   product.CreatedAt,
	}, nil
}

func (s *productService) GetProductByID(ctx context.Context, id string) (*dto.ProductResponse, error) {
	product, err := s.productRepo.GetProductByID(ctx, id)
	if err != nil {
		return nil, errors.New("product not found")
	}
	return &dto.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
		CategoryID:  product.CategoryID,
		CreatedAt:   product.CreatedAt,
	}, nil
}

func (s *productService) GetAllProducts(ctx context.Context) ([]dto.ProductResponse, error) {
	products, err := s.productRepo.GetAllProducts(ctx)
	if err != nil {
		return nil, err
	}
	var productResponses []dto.ProductResponse
	for _, product := range products {
		productResponses = append(productResponses, dto.ProductResponse{
			ID:          product.ID,
			Name:        product.Name,
			Description: product.Description,
			Price:       product.Price,
			Stock:       product.Stock,
			CategoryID:  product.CategoryID,
			CreatedAt:   product.CreatedAt,
		})
	}
	return productResponses, nil
}

func (s *productService) UpdateProduct(ctx context.Context, id string, req dto.ProductUpdateRequest) (*dto.ProductResponse, error) {
	// Primero obtenemos el producto existente
	existingProduct, err := s.productRepo.GetProductByID(ctx, id)
	if err != nil {
		return nil, errors.New("product not found")
	}

	// Solo actualizamos los campos que se enviaron (no son nil)
	if req.Name != nil {
		existingProduct.Name = *req.Name
	}
	if req.Description != nil {
		existingProduct.Description = *req.Description
	}
	if req.Price != nil {
		existingProduct.Price = *req.Price
	}
	if req.Stock != nil {
		existingProduct.Stock = *req.Stock
	}
	if req.CategoryID != nil {
		existingProduct.CategoryID = *req.CategoryID
	}

	err = s.productRepo.UpdateProduct(ctx, id, *existingProduct)
	if err != nil {
		return nil, err
	}

	// Obtenemos el producto actualizado para retornar datos frescos
	updatedProduct, err := s.productRepo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return &dto.ProductResponse{
		ID:          updatedProduct.ID,
		Name:        updatedProduct.Name,
		Description: updatedProduct.Description,
		Price:       updatedProduct.Price,
		Stock:       updatedProduct.Stock,
		CategoryID:  updatedProduct.CategoryID,
		CreatedAt:   updatedProduct.CreatedAt,
	}, nil
}

func (s *productService) DeleteProduct(ctx context.Context, id string) error {
	_, err := s.productRepo.GetProductByID(ctx, id)
	if err != nil {
		return errors.New("product not found")
	}
	err = s.productRepo.DeleteProduct(ctx, id)
	if err != nil {
		return err
	}
	return nil
}
