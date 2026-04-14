// internal/service/review_service.go
package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"context"
)

type ReviewService struct {
	reviewRepo *repository.ReviewRepository
}

func NewReviewService(reviewRepo *repository.ReviewRepository) *ReviewService {
	return &ReviewService{reviewRepo: reviewRepo}
}

func (s *ReviewService) CreateReview(ctx context.Context, review *model.Review) error {
	return s.reviewRepo.CreateReview(ctx, review)
}

func (s *ReviewService) GetReviews(ctx context.Context, onlyApproved bool) ([]model.Review, error) {
	return s.reviewRepo.GetReviews(ctx, onlyApproved)
}

func (s *ReviewService) ApproveReview(ctx context.Context, reviewID uint) error {
	return s.reviewRepo.ApproveReview(ctx, reviewID)
}

func (s *ReviewService) SetApproved(ctx context.Context, reviewID uint, approved bool) error {
	return s.reviewRepo.SetApproved(ctx, reviewID, approved)
}
