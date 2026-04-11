// internal/repository/product_repository.go
package repository

import (
	"backend/internal/model"
	"context"

	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) CreateProduct(ctx context.Context, p *model.Product) error {
	return r.db.WithContext(ctx).Create(p).Error
}

func (r *ProductRepository) UpdateProduct(ctx context.Context, p *model.Product) error {
	return r.db.WithContext(ctx).Save(p).Error
}

func (r *ProductRepository) DeleteProduct(ctx context.Context, productID uint) error {
	return r.db.WithContext(ctx).
		Where("id = ?", productID).
		Delete(&model.Product{}).Error
}

func (r *ProductRepository) GetProductByID(ctx context.Context, productID uint) (*model.Product, error) {
	var p model.Product
	if err := r.db.WithContext(ctx).First(&p, productID).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProductRepository) GetProducts(ctx context.Context, limit, offset int) ([]model.Product, error) {
	var products []model.Product
	if err := r.db.WithContext(ctx).Limit(limit).Offset(offset).Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

// другие методы добавишь потом (по категории, по бренду и т.п.)
