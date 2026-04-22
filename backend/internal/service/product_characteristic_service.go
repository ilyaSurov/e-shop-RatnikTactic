package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"context"
	"errors"
	"strings"
)

type ProductCharacteristicService struct {
	repo *repository.ProductCharacteristicRepository
}

func NewProductCharacteristicService(repo *repository.ProductCharacteristicRepository) *ProductCharacteristicService {
	return &ProductCharacteristicService{repo: repo}
}

type ProductCharacteristicUpsert struct {
	CharacteristicID uint   `json:"characteristic_id"`
	Value            string `json:"value"`
}

func (s *ProductCharacteristicService) GetByProductID(ctx context.Context, productID uint) ([]model.ProductCharacteristic, error) {
	return s.repo.GetByProductID(ctx, productID)
}

func (s *ProductCharacteristicService) ReplaceByProductID(ctx context.Context, productID uint, data []ProductCharacteristicUpsert) error {
	rows := make([]model.ProductCharacteristic, 0, len(data))
	for _, item := range data {
		if item.CharacteristicID == 0 {
			return errors.New("characteristic_id is required")
		}
		if strings.TrimSpace(item.Value) == "" {
			return errors.New("value is required")
		}
		rows = append(rows, model.ProductCharacteristic{
			ProductID:        productID,
			CharacteristicID: item.CharacteristicID,
			Value:            strings.TrimSpace(item.Value),
		})
	}
	return s.repo.ReplaceByProductID(ctx, productID, rows)
}
