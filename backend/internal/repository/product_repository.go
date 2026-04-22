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

func productOrderClause(sort string) string {
	switch sort {
	case "price_asc":
		return "price ASC"
	case "price_desc":
		return "price DESC"
	case "title":
		return "title ASC"
	case "new":
		return "timestamp_create DESC"
	default:
		return "id DESC"
	}
}

// ListProducts filters by category subtree (categoryIDs empty = no filter), search in title/description, sort whitelist.
func (r *ProductRepository) ListProducts(ctx context.Context, limit, offset int, categoryIDs []uint, search string, sort string) ([]model.Product, error) {
	q := r.db.WithContext(ctx).Model(&model.Product{})
	if len(categoryIDs) > 0 {
		q = q.Where("category_id IN ?", categoryIDs)
	}
	if search != "" {
		pattern := "%" + search + "%"
		q = q.Where("title ILIKE ? OR description ILIKE ?", pattern, pattern)
	}
	q = q.Order(productOrderClause(sort))

	var products []model.Product
	if err := q.Limit(limit).Offset(offset).Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

func (r *ProductRepository) CountByBrandID(ctx context.Context, brandID uint) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&model.Product{}).Where("brand_id = ?", brandID).Count(&n).Error
	return n, err
}

// другие методы добавишь потом (по категории, по бренду и т.п.)
