// internal/repository/feedback_repository.go
package repository

import (
	"backend/internal/model"
	"context"

	"gorm.io/gorm"
)

type FeedbackRepository struct {
	db *gorm.DB
}

func NewFeedbackRepository(db *gorm.DB) *FeedbackRepository {
	return &FeedbackRepository{db: db}
}

func (r *FeedbackRepository) CreateFeedback(ctx context.Context, f *model.Feedback) error {
	return r.db.WithContext(ctx).Create(f).Error
}

func (r *FeedbackRepository) GetUnprocessed(ctx context.Context) ([]model.Feedback, error) {
	var f []model.Feedback
	if err := r.db.WithContext(ctx).Where("is_processed = ?", false).Order("created_at DESC").Find(&f).Error; err != nil {
		return nil, err
	}
	return f, nil
}

func (r *FeedbackRepository) GetAll(ctx context.Context) ([]model.Feedback, error) {
	var f []model.Feedback
	if err := r.db.WithContext(ctx).Order("created_at DESC").Find(&f).Error; err != nil {
		return nil, err
	}
	return f, nil
}

func (r *FeedbackRepository) SetProcessed(ctx context.Context, feedbackID uint, processed bool) error {
	return r.db.WithContext(ctx).
		Model(&model.Feedback{}).
		Where("id = ?", feedbackID).
		Update("is_processed", processed).
		Error
}
