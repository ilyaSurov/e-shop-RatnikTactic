package repository

import (
	"backend/internal/model"
	"context"

	"gorm.io/gorm"
)

type ProductCharacteristicRepository struct {
	db *gorm.DB
}

func NewProductCharacteristicRepository(db *gorm.DB) *ProductCharacteristicRepository {
	return &ProductCharacteristicRepository{db: db}
}

func (r *ProductCharacteristicRepository) GetByProductID(ctx context.Context, productID uint) ([]model.ProductCharacteristic, error) {
	var rows []model.ProductCharacteristic
	if err := r.db.WithContext(ctx).Where("product_id = ?", productID).Order("id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *ProductCharacteristicRepository) ReplaceByProductID(ctx context.Context, productID uint, rows []model.ProductCharacteristic) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("product_id = ?", productID).Delete(&model.ProductCharacteristic{}).Error; err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		return tx.Create(&rows).Error
	})
}

// ProductCharacteristicJoinedRow — строка JOIN для списка товаров.
type ProductCharacteristicJoinedRow struct {
	ID               uint   `gorm:"column:id"`
	ProductID        uint   `gorm:"column:product_id"`
	CharacteristicID uint   `gorm:"column:characteristic_id"`
	Value            string `gorm:"column:value"`
	Title            string `gorm:"column:title"`
}

func (r *ProductCharacteristicRepository) ListWithTitlesByProductIDs(ctx context.Context, productIDs []uint) ([]ProductCharacteristicJoinedRow, error) {
	if len(productIDs) == 0 {
		return nil, nil
	}
	var rows []ProductCharacteristicJoinedRow
	err := r.db.WithContext(ctx).
		Table("product_characteristics AS pc").
		Select("pc.id, pc.product_id, pc.characteristic_id, pc.value, COALESCE(c.title, '') AS title").
		Joins("LEFT JOIN characteristics c ON c.id = pc.characteristic_id").
		Where("pc.product_id IN ?", productIDs).
		Order("pc.product_id ASC, pc.id ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	return rows, nil
}
