package service

import (
	"backend/internal/model"
	"backend/internal/repository"
	"backend/internal/util"
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

// Register creates a new user, hashing password
func (s *AuthService) Register(ctx context.Context, email, password, firstName, lastName, phone string) (*model.User, error) {
	hashedPassword, err := util.HashPassword(password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Email:        email,
		PasswordHash: hashedPassword,
		FirstName:    firstName,
		LastName:     lastName,
		Phone:        phone,
		Role:         model.RoleUser,
	}

	err = s.userRepo.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// Login verifies email/password and returns JWT tokens
func (s *AuthService) Login(ctx context.Context, email, password string) (string, string, error) {
	user, err := s.userRepo.FindUserByEmail(ctx, email)
	if err != nil {
		return "", "", err
	}

	ok := util.CheckPasswordHash(password, user.PasswordHash)
	if !ok {
		return "", "", ErrInvalidCredentials
	}

	accessToken, err := util.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := util.GenerateRefreshToken(user.ID, user.Role)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// GenerateRefreshToken generates a new refresh token (placeholder for now)
func (s *AuthService) GenerateRefreshToken(ctx context.Context, userID uint) (string, error) {
	user, err := s.userRepo.FindUserByID(ctx, userID)
	if err != nil {
		return "", err
	}
	return util.GenerateRefreshToken(user.ID, user.Role)
}

func (s *AuthService) RefreshByToken(ctx context.Context, refreshToken string) (string, string, error) {
	claims, err := util.ParseToken(refreshToken)
	if err != nil {
		return "", "", ErrInvalidCredentials
	}

	user, err := s.userRepo.FindUserByID(ctx, claims.UserID)
	if err != nil {
		return "", "", ErrInvalidCredentials
	}

	accessToken, err := util.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return "", "", err
	}
	nextRefreshToken, err := util.GenerateRefreshToken(user.ID, user.Role)
	if err != nil {
		return "", "", err
	}
	return accessToken, nextRefreshToken, nil
}

// ErrInvalidCredentials — custom error constant
var ErrInvalidCredentials = errors.New("invalid credentials")

func (s *AuthService) SeedInitialAdmin(ctx context.Context, email, password string) (bool, error) {
	adminCount, err := s.userRepo.CountByRole(ctx, model.RoleAdmin)
	if err != nil {
		return false, err
	}
	if adminCount > 0 {
		return false, nil
	}

	email = strings.TrimSpace(email)
	if email == "" || password == "" {
		return false, errors.New("admin seed requires ADMIN_EMAIL and ADMIN_PASSWORD")
	}

	existing, err := s.userRepo.FindUserByEmail(ctx, email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}
	if existing != nil {
		existing.Role = model.RoleAdmin
		if err := s.userRepo.UpdateUser(ctx, existing); err != nil {
			return false, err
		}
		return true, nil
	}

	hashedPassword, err := util.HashPassword(password)
	if err != nil {
		return false, err
	}
	admin := &model.User{
		Email:        email,
		PasswordHash: hashedPassword,
		Role:         model.RoleAdmin,
	}
	if err := s.userRepo.CreateUser(ctx, admin); err != nil {
		return false, err
	}
	return true, nil
}
