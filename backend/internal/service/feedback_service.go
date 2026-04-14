// internal/service/feedback_service.go
package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"context"
)

type FeedbackService struct {
	feedbackRepo *repository.FeedbackRepository
}

func NewFeedbackService(feedbackRepo *repository.FeedbackRepository) *FeedbackService {
	return &FeedbackService{feedbackRepo: feedbackRepo}
}

func (s *FeedbackService) CreateFeedback(ctx context.Context, fullName, email, phone, message string) error {
	f := &model.Feedback{
		FullName: fullName,
		Email:    email,
		Phone:    phone,
		Message:  message,
	}
	return s.feedbackRepo.CreateFeedback(ctx, f)
}

func (s *FeedbackService) GetUnprocessed(ctx context.Context) ([]model.Feedback, error) {
	return s.feedbackRepo.GetUnprocessed(ctx)
}

func (s *FeedbackService) GetAll(ctx context.Context) ([]model.Feedback, error) {
	return s.feedbackRepo.GetAll(ctx)
}

func (s *FeedbackService) SetProcessed(ctx context.Context, feedbackID uint, processed bool) error {
	return s.feedbackRepo.SetProcessed(ctx, feedbackID, processed)
}
