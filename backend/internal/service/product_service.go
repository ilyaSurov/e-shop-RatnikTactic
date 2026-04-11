// internal/service/product_service.go
package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"context"
)

type ProductService struct {
	productRepo *repository.ProductRepository
}

func NewProductService(productRepo *repository.ProductRepository) *ProductService {
	return &ProductService{productRepo: productRepo}
}

func (s *ProductService) CreateProduct(ctx context.Context, p *model.Product) error {
	return s.productRepo.CreateProduct(ctx, p)
}

func (s *ProductService) UpdateProduct(ctx context.Context, p *model.Product) error {
	return s.productRepo.UpdateProduct(ctx, p)
}

func (s *ProductService) DeleteProduct(ctx context.Context, productID uint) error {
	return s.productRepo.DeleteProduct(ctx, productID)
}

func (s *ProductService) GetProductByID(ctx context.Context, productID uint) (*model.Product, error) {
	return s.productRepo.GetProductByID(ctx, productID)
}

func (s *ProductService) GetProducts(ctx context.Context, limit, offset int) ([]model.Product, error) {
	return s.productRepo.GetProducts(ctx, limit, offset)
}
