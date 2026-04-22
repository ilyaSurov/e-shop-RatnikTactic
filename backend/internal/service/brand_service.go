package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/storage"
	"context"
	"errors"
	"io"
)

var ErrBrandInUse = errors.New("brand is referenced by products")

type BrandService struct {
	brandRepo   *repository.BrandRepository
	productRepo *repository.ProductRepository
}

func NewBrandService(brandRepo *repository.BrandRepository, productRepo *repository.ProductRepository) *BrandService {
	return &BrandService{brandRepo: brandRepo, productRepo: productRepo}
}

func (s *BrandService) CreateBrand(ctx context.Context, title, srcImg string) (*model.Brand, error) {
	b := &model.Brand{Title: title, SrcImg: srcImg}
	if err := s.brandRepo.Create(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *BrandService) GetBrands(ctx context.Context) ([]model.Brand, error) {
	return s.brandRepo.GetAll(ctx)
}

func (s *BrandService) GetBrandByID(ctx context.Context, id uint) (*model.Brand, error) {
	return s.brandRepo.GetByID(ctx, id)
}

func (s *BrandService) UpdateBrand(ctx context.Context, brandID uint, title, srcImg *string) (*model.Brand, error) {
	b, err := s.brandRepo.GetByID(ctx, brandID)
	if err != nil {
		return nil, err
	}
	if title != nil {
		b.Title = *title
	}
	if srcImg != nil {
		b.SrcImg = *srcImg
	}
	if err := s.brandRepo.Update(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *BrandService) DeleteBrand(ctx context.Context, brandID uint) error {
	n, err := s.productRepo.CountByBrandID(ctx, brandID)
	if err != nil {
		return err
	}
	if n > 0 {
		return ErrBrandInUse
	}
	return s.brandRepo.Delete(ctx, brandID)
}

func (s *BrandService) UploadBrandImage(ctx context.Context, brandID uint, file io.Reader, filename string) (*model.Brand, error) {
	b, err := s.brandRepo.GetByID(ctx, brandID)
	if err != nil {
		return nil, err
	}
	src, err := storage.SaveBrandImage(file, brandID, filename)
	if err != nil {
		return nil, err
	}
	b.SrcImg = src
	if err := s.brandRepo.Update(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}
