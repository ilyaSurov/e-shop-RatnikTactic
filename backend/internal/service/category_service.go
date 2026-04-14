// internal/service/category_service.go
package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/util"
	"context"
)

type CategoryService struct {
	categoryRepo *repository.CategoryRepository
}

func NewCategoryService(categoryRepo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{categoryRepo: categoryRepo}
}

func (s *CategoryService) CreateCategory(ctx context.Context, title, srcImg string, mainCategoryID *uint) (*model.Category, error) {
	category := &model.Category{
		Title:          title,
		Slug:           util.ToSlug(title),
		SrcImg:         srcImg,
		MainCategoryID: mainCategoryID,
	}
	if err := s.categoryRepo.CreateCategory(ctx, category); err != nil {
		return nil, err
	}
	return category, nil
}

func (s *CategoryService) GetCategories(ctx context.Context) ([]model.Category, error) {
	return s.categoryRepo.GetCategories(ctx)
}
