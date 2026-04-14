// internal/repository/dashboard_repository.go
package repository

import (
	"gorm.io/gorm"
)

type DashboardRepository struct {
	db *gorm.DB
}

func NewDashboardRepository(db *gorm.DB) *DashboardRepository {
	return &DashboardRepository{db: db}
}

// возможно, позже добавить методы типа
// GetLatestOrders, GetLatestReviews, GetLatestFeedbacks и т.п.
