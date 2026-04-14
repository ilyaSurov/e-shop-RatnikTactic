// internal/service/dashboard_service.go
package service

import (
	"backend/internal/repository"
)

type DashboardService struct {
	dashboardRepo *repository.DashboardRepository
}

func NewDashboardService(repo *repository.DashboardRepository) *DashboardService {
	return &DashboardService{dashboardRepo: repo}
}

// позже добавить методы:
// GetOrderStats, GetReviewStats, GetFeedbackStats и т.п.
