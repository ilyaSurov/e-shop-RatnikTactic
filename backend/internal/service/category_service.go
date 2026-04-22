// internal/service/category_service.go
package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/storage"
	"backend/internal/util"
	"context"
	"errors"
	"io"
)

type CategoryService struct {
	categoryRepo *repository.CategoryRepository
}

// ErrCategorySlugTaken — slug категории уже занят (уникальный индекс в БД).
var ErrCategorySlugTaken = errors.New("category_slug_taken")

// ErrCategoryEmptySlug — из названия получается пустой slug.
var ErrCategoryEmptySlug = errors.New("empty_slug")

func NewCategoryService(categoryRepo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{categoryRepo: categoryRepo}
}

func (s *CategoryService) CreateCategory(ctx context.Context, title, srcImg string, mainCategoryID *uint) (*model.Category, error) {
	slug := util.ToSlug(title)
	if slug == "" {
		return nil, ErrCategoryEmptySlug
	}
	taken, err := s.categoryRepo.CategorySlugExists(ctx, slug, 0)
	if err != nil {
		return nil, err
	}
	if taken {
		return nil, ErrCategorySlugTaken
	}

	category := &model.Category{
		Title:          title,
		Slug:           slug,
		SrcImg:         srcImg,
		MainCategoryID: mainCategoryID,
	}
	if err := s.categoryRepo.CreateCategory(ctx, category); err != nil {
		if util.IsPostgresUniqueViolation(err) {
			return nil, ErrCategorySlugTaken
		}
		return nil, err
	}
	return category, nil
}

func (s *CategoryService) GetCategories(ctx context.Context) ([]model.Category, error) {
	return s.categoryRepo.GetCategories(ctx)
}

func (s *CategoryService) GetCategoryBySlug(ctx context.Context, slug string) (*model.Category, error) {
	return s.categoryRepo.GetCategoryBySlug(ctx, slug)
}

func (s *CategoryService) ListSubtreeCategoryIDs(ctx context.Context, rootID uint) ([]uint, error) {
	return s.categoryRepo.ListSubtreeCategoryIDs(ctx, rootID)
}

func (s *CategoryService) UpdateCategory(ctx context.Context, categoryID uint, title, srcImg *string, mainCategoryID *uint) (*model.Category, error) {
	category, err := s.categoryRepo.GetCategoryByID(ctx, categoryID)
	if err != nil {
		return nil, err
	}

	if title != nil {
		newSlug := util.ToSlug(*title)
		if newSlug == "" {
			return nil, ErrCategoryEmptySlug
		}
		if newSlug != category.Slug {
			taken, err := s.categoryRepo.CategorySlugExists(ctx, newSlug, categoryID)
			if err != nil {
				return nil, err
			}
			if taken {
				return nil, ErrCategorySlugTaken
			}
		}
		category.Title = *title
		category.Slug = newSlug
	}
	if srcImg != nil {
		category.SrcImg = *srcImg
	}
	if mainCategoryID != nil {
		category.MainCategoryID = mainCategoryID
	}

	if err := s.categoryRepo.UpdateCategory(ctx, category); err != nil {
		if util.IsPostgresUniqueViolation(err) {
			return nil, ErrCategorySlugTaken
		}
		return nil, err
	}
	return category, nil
}

func (s *CategoryService) DeleteCategory(ctx context.Context, categoryID uint) error {
	return s.categoryRepo.DeleteCategory(ctx, categoryID)
}

func (s *CategoryService) UploadCategoryImage(ctx context.Context, categoryID uint, file io.Reader, filename string) (*model.Category, error) {
	category, err := s.categoryRepo.GetCategoryByID(ctx, categoryID)
	if err != nil {
		return nil, err
	}

	src, err := storage.SaveCategoryImage(file, categoryID, filename)
	if err != nil {
		return nil, err
	}
	category.SrcImg = src
	if err := s.categoryRepo.UpdateCategory(ctx, category); err != nil {
		return nil, err
	}
	return category, nil
}
