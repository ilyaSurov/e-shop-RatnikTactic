// internal/repository/characteristic_repository.go
package repository

import (
	"backend/internal/model"
	"context"

	"gorm.io/gorm"
)

type CharacteristicRepository struct {
	db *gorm.DB
}

func NewCharacteristicRepository(db *gorm.DB) *CharacteristicRepository {
	return &CharacteristicRepository{db: db}
}

func (r *CharacteristicRepository) CreateCharacteristic(ctx context.Context, ch *model.Characteristic) error {
	return r.db.WithContext(ctx).Create(ch).Error
}

func (r *CharacteristicRepository) GetCharacteristics(ctx context.Context) ([]model.Characteristic, error) {
	var ch []model.Characteristic
	if err := r.db.WithContext(ctx).Find(&ch).Error; err != nil {
		return nil, err
	}
	return ch, nil
}

func (r *CharacteristicRepository) GetCharacteristicByID(ctx context.Context, characteristicID uint) (*model.Characteristic, error) {
	var characteristic model.Characteristic
	if err := r.db.WithContext(ctx).First(&characteristic, characteristicID).Error; err != nil {
		return nil, err
	}
	return &characteristic, nil
}

func (r *CharacteristicRepository) UpdateCharacteristic(ctx context.Context, characteristic *model.Characteristic) error {
	return r.db.WithContext(ctx).Save(characteristic).Error
}

func (r *CharacteristicRepository) DeleteCharacteristic(ctx context.Context, characteristicID uint) error {
	return r.db.WithContext(ctx).Where("id = ?", characteristicID).Delete(&model.Characteristic{}).Error
}
