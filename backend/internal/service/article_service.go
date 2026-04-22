package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/storage"
	"context"
	"errors"
	"io"

	"gorm.io/gorm"
)

var ErrArticleNotFound = errors.New("article not found")

type ArticleService struct {
	repo *repository.ArticleRepository
}

func NewArticleService(repo *repository.ArticleRepository) *ArticleService {
	return &ArticleService{repo: repo}
}

func (s *ArticleService) ListPublished(ctx context.Context) ([]model.Article, error) {
	return s.repo.ListPublished(ctx)
}

func (s *ArticleService) GetPublishedByID(ctx context.Context, id uint) (*model.Article, error) {
	a, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrArticleNotFound
		}
		return nil, err
	}
	if !a.Published {
		return nil, ErrArticleNotFound
	}
	return a, nil
}

func (s *ArticleService) ListAllAdmin(ctx context.Context) ([]model.Article, error) {
	return s.repo.ListAll(ctx)
}

func (s *ArticleService) Create(ctx context.Context, title, bodyHTML string, published bool) (*model.Article, error) {
	a := &model.Article{Title: title, BodyHTML: bodyHTML, Published: published}
	if err := s.repo.Create(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *ArticleService) Update(ctx context.Context, id uint, title, bodyHTML *string, published *bool) (*model.Article, error) {
	a, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if title != nil {
		a.Title = *title
	}
	if bodyHTML != nil {
		a.BodyHTML = *bodyHTML
	}
	if published != nil {
		a.Published = *published
	}
	if err := s.repo.Update(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *ArticleService) SetPublished(ctx context.Context, id uint, published bool) (*model.Article, error) {
	return s.Update(ctx, id, nil, nil, &published)
}

func (s *ArticleService) Delete(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}

func (s *ArticleService) UploadArticleImage(ctx context.Context, articleID uint, file io.Reader, filename string) (*model.Article, error) {
	a, err := s.repo.GetByID(ctx, articleID)
	if err != nil {
		return nil, err
	}
	src, err := storage.SaveArticleImage(file, articleID, filename)
	if err != nil {
		return nil, err
	}
	a.SrcImg = src
	if err := s.repo.Update(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}
