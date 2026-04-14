package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"context"
)

type CartService struct {
	cartRepo *repository.CartRepository
}

func NewCartService(cartRepo *repository.CartRepository) *CartService {
	return &CartService{cartRepo: cartRepo}
}

func (s *CartService) GetCart(ctx context.Context, userID uint) ([]model.CartItem, error) {
	return s.cartRepo.GetCartByUserID(ctx, userID)
}

func (s *CartService) AddToCart(ctx context.Context, userID, productID uint, quantity uint) error {
	if quantity == 0 {
		quantity = 1
	}
	return s.cartRepo.AddToCart(ctx, userID, productID, quantity)
}

func (s *CartService) RemoveFromCart(ctx context.Context, userID, productID uint) error {
	return s.cartRepo.RemoveFromCart(ctx, userID, productID)
}

func (s *CartService) UpdateQuantity(ctx context.Context, userID, productID, quantity uint) error {
	if quantity == 0 {
		quantity = 1
	}
	return s.cartRepo.UpdateQuantity(ctx, userID, productID, quantity)
}
