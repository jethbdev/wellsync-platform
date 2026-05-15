package testcase

import (
	"context"

	"github.com/jethbdev/speck-api/internal/access"
)

type Service interface {
	ListCases(ctx context.Context, projectID, suiteID uint) ([]TestCase, error)
	CreateCase(ctx context.Context, projectID, suiteID uint, payload *TestCase) (*TestCase, error)
	GetCase(ctx context.Context, projectID, suiteID, caseID uint) (*TestCase, error)
	UpdateCase(ctx context.Context, projectID, suiteID, caseID uint, payload *TestCase) (*TestCase, error)
	DeleteCase(ctx context.Context, projectID, suiteID, caseID uint) error
	ListComments(ctx context.Context, projectID, suiteID, caseID uint) ([]TestCaseComment, error)
	CreateComment(ctx context.Context, projectID, suiteID, caseID uint, payload *TestCaseComment) (*TestCaseComment, error)
	DeleteComment(ctx context.Context, projectID, suiteID, caseID, commentID uint) error
}

type service struct {
	repo         Repository
	roleResolver access.RoleResolver
}

func NewService(repo Repository, roleResolver access.RoleResolver) Service {
	return &service{repo: repo, roleResolver: roleResolver}
}

func (s *service) ListCases(ctx context.Context, projectID, suiteID uint) ([]TestCase, error) {
	return nil, nil
}
func (s *service) CreateCase(ctx context.Context, projectID, suiteID uint, payload *TestCase) (*TestCase, error) {
	return nil, nil
}
func (s *service) GetCase(ctx context.Context, projectID, suiteID, caseID uint) (*TestCase, error) {
	return nil, nil
}
func (s *service) UpdateCase(ctx context.Context, projectID, suiteID, caseID uint, payload *TestCase) (*TestCase, error) {
	return nil, nil
}
func (s *service) DeleteCase(ctx context.Context, projectID, suiteID, caseID uint) error { return nil }
func (s *service) ListComments(ctx context.Context, projectID, suiteID, caseID uint) ([]TestCaseComment, error) {
	return nil, nil
}
func (s *service) CreateComment(ctx context.Context, projectID, suiteID, caseID uint, payload *TestCaseComment) (*TestCaseComment, error) {
	return nil, nil
}
func (s *service) DeleteComment(ctx context.Context, projectID, suiteID, caseID, commentID uint) error {
	return nil
}
