package testsuite

import (
	"context"

	"github.com/jethbdev/speck-api/internal/access"
)

type Service interface {
	ListSuites(ctx context.Context, projectID uint) ([]TestSuite, error)
	CreateSuite(ctx context.Context, projectID uint, payload *TestSuite) (*TestSuite, error)
	GetSuite(ctx context.Context, projectID, suiteID uint) (*TestSuite, error)
	UpdateSuite(ctx context.Context, projectID, suiteID uint, payload *TestSuite) (*TestSuite, error)
	DeleteSuite(ctx context.Context, projectID, suiteID uint) error
}

type service struct {
	repo         Repository
	roleResolver access.RoleResolver
}

func NewService(repo Repository, roleResolver access.RoleResolver) Service {
	return &service{repo: repo, roleResolver: roleResolver}
}

func (s *service) ListSuites(ctx context.Context, projectID uint) ([]TestSuite, error) {
	return nil, nil
}
func (s *service) CreateSuite(ctx context.Context, projectID uint, payload *TestSuite) (*TestSuite, error) {
	return nil, nil
}
func (s *service) GetSuite(ctx context.Context, projectID, suiteID uint) (*TestSuite, error) {
	return nil, nil
}
func (s *service) UpdateSuite(ctx context.Context, projectID, suiteID uint, payload *TestSuite) (*TestSuite, error) {
	return nil, nil
}
func (s *service) DeleteSuite(ctx context.Context, projectID, suiteID uint) error { return nil }
