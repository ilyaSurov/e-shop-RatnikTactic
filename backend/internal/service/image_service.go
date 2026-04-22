// internal/service/image_service.go
package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/storage"
	"context"
	"io"
	"strings"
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

func normalizeImagePath(p string) string {
	return strings.TrimSpace(strings.ReplaceAll(strings.ToLower(p), "\\", "/"))
}

// GetGalleryImagesByProductID возвращает только изображения галереи (без дубликата главного фото).
func (s *ImageService) GetGalleryImagesByProductID(ctx context.Context, productID uint, mainSrc string) ([]model.Image, error) {
	images, err := s.imageRepo.GetImagesByProductID(ctx, productID)
	if err != nil {
		return nil, err
	}
	mainNorm := normalizeImagePath(mainSrc)
	if mainNorm == "" {
		return images, nil
	}
	out := make([]model.Image, 0, len(images))
	for _, img := range images {
		if normalizeImagePath(img.Src) != mainNorm {
			out = append(out, img)
		}
	}
	return out, nil
}

func (s *ImageService) DeleteImage(ctx context.Context, imageID uint) error {
	img, err := s.imageRepo.GetImageByID(ctx, imageID)
	if err != nil {
		return err
	}
	if err := s.imageRepo.DeleteImage(ctx, imageID); err != nil {
		return err
	}
	_ = storage.DeleteUploadByRelativePath(img.Src)
	return nil
}
