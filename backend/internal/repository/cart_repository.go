package repository

import (
	"backend/internal/model"
	"context"

	"gorm.io/gorm"
)

type CartRepository struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) *CartRepository {
	return &CartRepository{db: db}
}

func (r *CartRepository) GetCartByUserID(ctx context.Context, userID uint) ([]model.CartItem, error) {
	var items []model.CartItem
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (r *CartRepository) AddToCart(ctx context.Context, userID, productID uint, quantity uint) error {
	var item model.CartItem
	err := r.db.WithContext(ctx).Where("user_id = ? AND product_id = ?", userID, productID).
		First(&item).Error
	if err == nil {
		// если товар уже есть — увеличить количество
		item.Quantity += quantity
		return r.db.WithContext(ctx).Save(&item).Error
	}
	if err != gorm.ErrRecordNotFound {
		return err
	}

	// если товара ещё нет — создать новый
	item = model.CartItem{
		UserID:    userID,
		ProductID: productID,
		Quantity:  quantity,
	}
	return r.db.WithContext(ctx).Create(&item).Error
}

func (r *CartRepository) RemoveFromCart(ctx context.Context, userID, productID uint) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND product_id = ?", userID, productID).
		Delete(&model.CartItem{}).Error
}

func (r *CartRepository) UpdateQuantity(ctx context.Context, userID, productID, quantity uint) error {
	return r.db.WithContext(ctx).
		Model(&model.CartItem{}).
		Where("user_id = ? AND product_id = ?", userID, productID).
		Update("quantity", quantity).
		Error
}

func (r *CartRepository) ClearCart(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Delete(&model.CartItem{}).
		Error
}
