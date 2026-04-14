// internal/repository/favorite_repository.go
package repository

import (
	"backend/internal/model"
	"context"

	"gorm.io/gorm"
)

type FavoriteRepository struct {
	db *gorm.DB
}

func NewFavoriteRepository(db *gorm.DB) *FavoriteRepository {
	return &FavoriteRepository{db: db}
}

func (r *FavoriteRepository) GetFavoritesByUserID(ctx context.Context, userID uint) ([]model.Favorite, error) {
	var favorites []model.Favorite
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&favorites).Error; err != nil {
		return nil, err
	}
	return favorites, nil
}

func (r *FavoriteRepository) AddToFavorite(ctx context.Context, userID, productID uint) error {
	favorite := &model.Favorite{
		UserID:    userID,
		ProductID: productID,
	}
	return r.db.WithContext(ctx).Create(favorite).Error
}

func (r *FavoriteRepository) RemoveFromFavorite(ctx context.Context, userID, productID uint) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND product_id = ?", userID, productID).
		Delete(&model.Favorite{}).Error
}
