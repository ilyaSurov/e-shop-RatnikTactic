// internal/service/characteristic_service.go
package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"context"
)

type CharacteristicService struct {
	characteristicRepo *repository.CharacteristicRepository
}

func NewCharacteristicService(repo *repository.CharacteristicRepository) *CharacteristicService {
	return &CharacteristicService{characteristicRepo: repo}
}

func (s *CharacteristicService) CreateCharacteristic(ctx context.Context, title string) (*model.Characteristic, error) {
	ch := &model.Characteristic{Title: title}
	if err := s.characteristicRepo.CreateCharacteristic(ctx, ch); err != nil {
		return nil, err
	}
	return ch, nil
}

func (s *CharacteristicService) GetCharacteristics(ctx context.Context) ([]model.Characteristic, error) {
	return s.characteristicRepo.GetCharacteristics(ctx)
}

func (s *CharacteristicService) UpdateCharacteristic(ctx context.Context, characteristicID uint, title string) (*model.Characteristic, error) {
	characteristic, err := s.characteristicRepo.GetCharacteristicByID(ctx, characteristicID)
	if err != nil {
		return nil, err
	}
	characteristic.Title = title
	if err := s.characteristicRepo.UpdateCharacteristic(ctx, characteristic); err != nil {
		return nil, err
	}
	return characteristic, nil
}

func (s *CharacteristicService) DeleteCharacteristic(ctx context.Context, characteristicID uint) error {
	return s.characteristicRepo.DeleteCharacteristic(ctx, characteristicID)
}
