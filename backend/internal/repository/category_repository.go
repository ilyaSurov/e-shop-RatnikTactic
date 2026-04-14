// internal/repository/category_repository.go
package repository

import (
	"backend/internal/model"
	"context"

	"gorm.io/gorm"
)

type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) CreateCategory(ctx context.Context, c *model.Category) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *CategoryRepository) GetCategories(ctx context.Context) ([]model.Category, error) {
	var c []model.Category
	if err := r.db.WithContext(ctx).Where("main_category_id is null").Find(&c).Error; err != nil {
		return nil, err
	}
	return c, nil
}
