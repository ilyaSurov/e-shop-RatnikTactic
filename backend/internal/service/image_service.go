// internal/service/image_service.go
package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/storage"
	"context"
	"io"
)

type ImageService struct {
	imageRepo *repository.ImageRepository
}

func NewImageService(imageRepo *repository.ImageRepository) *ImageService {
	return &ImageService{
		imageRepo: imageRepo,
	}
}

func (s *ImageService) UploadImage(ctx context.Context, productID uint, file io.Reader, filename string) (string, error) {
	src, err := storage.SaveImage(file, productID, filename)
	if err != nil {
		return "", err
	}

	image := &model.Image{
		ProductID: productID,
		Src:       src,
		Alt:       "", // пока пусто
	}

	if err := s.imageRepo.CreateImage(ctx, image); err != nil {
		return "", err
	}

	return src, nil
}

func (s *ImageService) GetImagesByProductID(ctx context.Context, productID uint) ([]model.Image, error) {
	return s.imageRepo.GetImagesByProductID(ctx, productID)
}
