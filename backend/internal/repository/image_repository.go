// internal/repository/image_repository.go
package repository

import (
	"backend/internal/model"
	"context"

	"gorm.io/gorm"
)

type ImageRepository struct {
	db *gorm.DB
}

func NewImageRepository(db *gorm.DB) *ImageRepository {
	return &ImageRepository{db: db}
}

func (r *ImageRepository) CreateImage(ctx context.Context, image *model.Image) error {
	return r.db.WithContext(ctx).Create(image).Error
}

func (r *ImageRepository) GetImagesByProductID(ctx context.Context, productID uint) ([]model.Image, error) {
	var images []model.Image
	if err := r.db.WithContext(ctx).Where("product_id = ?", productID).Find(&images).Error; err != nil {
		return nil, err
	}
	return images, nil
}

func (r *ImageRepository) GetImageByID(ctx context.Context, imageID uint) (*model.Image, error) {
	var img model.Image
	if err := r.db.WithContext(ctx).First(&img, imageID).Error; err != nil {
		return nil, err
	}
	return &img, nil
}

func (r *ImageRepository) DeleteImage(ctx context.Context, imageID uint) error {
	return r.db.WithContext(ctx).Where("id = ?", imageID).Delete(&model.Image{}).Error
}
