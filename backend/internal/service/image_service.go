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
	storage   *storage.LocalStorage
}

func NewImageService(imageRepo *repository.ImageRepository, localStorage *storage.LocalStorage) *ImageService {
	return &ImageService{
		imageRepo: imageRepo,
		storage:   localStorage,
	}
}

func (s *ImageService) UploadImage(ctx context.Context, productID uint, file io.Reader, filename string) (string, error) {
	src, err := s.storage.SaveImage(file, productID, filename)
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
