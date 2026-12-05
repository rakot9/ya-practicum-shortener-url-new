package service

import (
	"context"
	"fmt"

	"github.com/rakot9/ya-practicum-shortener-url-new/internal/ctxkey"
	"github.com/rakot9/ya-practicum-shortener-url-new/internal/repository"
)

type UserService struct {
	userRepo *repository.UserRepository
}

// UserService .
func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

func (u *UserService) getUser(ctx context.Context) (*int32, error) {
	userUUID, ok := ctxkey.GetUserID(ctx)

	if !ok {
		return nil, fmt.Errorf("failed to get userUUID from context")
	}

	if u.userRepo == nil {
		return nil, nil
	}

	var userID *int32

	userID, err := u.userRepo.CreateUser(ctx, userUUID)

	if err != nil || userID == nil {
		return nil, fmt.Errorf("failed use user for the store: %w", err)
	}

	return userID, nil
}
