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

func (s *CharacteristicService) CreateCharacteristic(ctx context.Context, title string) error {
	ch := &model.Characteristic{Title: title}
	return s.characteristicRepo.CreateCharacteristic(ctx, ch)
}

func (s *CharacteristicService) GetCharacteristics(ctx context.Context) ([]model.Characteristic, error) {
	return s.characteristicRepo.GetCharacteristics(ctx)
}
