package user

import (
	"context"
	"errors"
	"regexp"
)

type Service interface {
	GetMe(ctx context.Context, userID uint) (*User, error)
	UpdateMe(ctx context.Context, userID uint, req *UpdateMeRequest) error
	ChangePassword(ctx context.Context, userID uint, currentPassword, newPassword string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetMe(ctx context.Context, userID uint) (*User, error) {
	return s.repo.FindByID(ctx, userID)
}

func (s *service) UpdateMe(ctx context.Context, userID uint, req *UpdateMeRequest) error {
	updates := map[string]any{}

	if req.Name != nil {
		if *req.Name == "" {
			return errors.New("name cannot be empty")
		}
		updates["name"] = *req.Name
	}

	if len(updates) == 0 {
		return errors.New("no fields to update")
	}

	return s.repo.UpdateMe(ctx, userID, updates)
}

func (s *service) ChangePassword(ctx context.Context, userID uint, currentPassword, newPassword string) error {
	return nil
}

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func IsValidEmail(email string) bool {
	return emailRegex.MatchString(email)
}
