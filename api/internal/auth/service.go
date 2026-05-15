package auth

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jethbdev/speck-api/internal/user"
	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Register(ctx context.Context, req *RegisterRequest) (*user.User, error)
	Login(ctx context.Context, req *LoginRequest) (string, *user.User, error)
}

type service struct {
	repo      user.Repository
	jwtSecret string
}

func NewService(repo user.Repository, jwtSecret string) Service {
	return &service{repo: repo, jwtSecret: jwtSecret}
}

func (s *service) Register(ctx context.Context, req *RegisterRequest) (*user.User, error) {

	if !user.IsValidEmail(req.Email) {
		return nil, errors.New("invalid email")
	}

	if req.Name == "" {
		return nil, errors.New("name cannot be empty")
	}

	if req.Password == "" {
		return nil, errors.New("password cannot be empty")
	}

	_, err := s.repo.FindByEmail(ctx, req.Email)
	if err == nil {
		return nil, errors.New("email already exists")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)

	if err != nil {
		return nil, err
	}

	user := &user.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hash),
	}

	createdUser, err := s.repo.Create(ctx, user)

	if err != nil {
		return nil, err
	}

	return createdUser, nil
}

func (s *service) Login(ctx context.Context, req *LoginRequest) (string, *user.User, error) {

	user, err := s.repo.FindByEmail(ctx, req.Email)

	if err != nil {
		return "", nil, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return "", nil, errors.New("invalid credentials")
	}

	// create JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", nil, err
	}

	return tokenString, user, nil
}
