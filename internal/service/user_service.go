package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/afidyoga/go-restapi-boilerplate/internal/domain"
)

// ── DTOs ───────────────────────────────────────────────────────────────────

type UpdateUserInput struct {
	Name   *string `json:"name"   validate:"omitempty,min=2,max=100"`
	Avatar *string `json:"avatar" validate:"omitempty,url"`
}

type ChangePasswordInput struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password"     validate:"required,min=8"`
}

// ── Interface ──────────────────────────────────────────────────────────────

//go:generate mockgen -destination=../../tests/mocks/user_service_mock.go -package=mocks . UserService
type UserService interface {
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	Update(ctx context.Context, id uuid.UUID, in UpdateUserInput) (*domain.User, error)
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, params domain.PaginationParams) (*domain.PaginatedResult[domain.User], error)
}

// ── Implementation ─────────────────────────────────────────────────────────

type userService struct {
	userRepo domain.UserRepository
	deps     Deps
}

func NewUserService(d Deps) UserService {
	return &userService{userRepo: d.Repos.Users, deps: d}
}

func (s *userService) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

func (s *userService) Update(ctx context.Context, id uuid.UUID, in UpdateUserInput) (*domain.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	if in.Name != nil {
		user.Name = *in.Name
	}
	if in.Avatar != nil {
		user.Avatar = *in.Avatar
	}
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("update user: %w", err)
	}
	return user, nil
}

func (s *userService) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := s.userRepo.GetByID(ctx, id); err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	return s.userRepo.Delete(ctx, id)
}

func (s *userService) List(ctx context.Context, params domain.PaginationParams) (*domain.PaginatedResult[domain.User], error) {
	return s.userRepo.List(ctx, params)
}
