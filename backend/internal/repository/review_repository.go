// internal/repository/review_repository.go
package repository

import (
	"backend/internal/model"
	"context"

	"gorm.io/gorm"
)

type ReviewRepository struct {
	db *gorm.DB
}

func NewReviewRepository(db *gorm.DB) *ReviewRepository {
	return &ReviewRepository{db: db}
}

func (r *ReviewRepository) CreateReview(ctx context.Context, review *model.Review) error {
	return r.db.WithContext(ctx).Create(review).Error
}

func (r *ReviewRepository) GetReviews(ctx context.Context, onlyApproved bool) ([]model.Review, error) {
	var reviews []model.Review
	q := r.db.WithContext(ctx)
	if onlyApproved {
		q = q.Where("is_approved = ?", true)
	}
	if err := q.Order("created_at DESC").Find(&reviews).Error; err != nil {
		return nil, err
	}
	return reviews, nil
}

func (r *ReviewRepository) ApproveReview(ctx context.Context, reviewID uint) error {
	return r.db.WithContext(ctx).
		Model(&model.Review{}).
		Where("id = ?", reviewID).
		Update("is_approved", true).
		Error
}

func (r *ReviewRepository) SetApproved(ctx context.Context, reviewID uint, approved bool) error {
	return r.db.WithContext(ctx).
		Model(&model.Review{}).
		Where("id = ?", reviewID).
		Update("is_approved", approved).
		Error
}
