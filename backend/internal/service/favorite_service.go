// internal/service/favorite_service.go
package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"context"
)

type FavoriteService struct {
	favoriteRepo *repository.FavoriteRepository
}

func NewFavoriteService(favoriteRepo *repository.FavoriteRepository) *FavoriteService {
	return &FavoriteService{favoriteRepo: favoriteRepo}
}

func (s *FavoriteService) GetFavoritesByUser(ctx context.Context, userID uint) ([]model.Favorite, error) {
	return s.favoriteRepo.GetFavoritesByUserID(ctx, userID)
}

func (s *FavoriteService) AddToFavorite(ctx context.Context, userID, productID uint) error {
	return s.favoriteRepo.AddToFavorite(ctx, userID, productID)
}

func (s *FavoriteService) RemoveFromFavorite(ctx context.Context, userID, productID uint) error {
	return s.favoriteRepo.RemoveFromFavorite(ctx, userID, productID)
}
