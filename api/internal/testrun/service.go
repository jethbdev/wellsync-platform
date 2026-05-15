package testrun

import (
	"context"

	"github.com/jethbdev/speck-api/internal/access"
)

type Service interface {
	CreateSuiteRun(ctx context.Context, projectID, suiteID uint, payload *TestSuiteRun) (*TestSuiteRun, error)
	ListSuiteRuns(ctx context.Context, projectID, suiteID uint) ([]TestSuiteRun, error)
	GetSuiteRun(ctx context.Context, projectID, suiteID, runID uint) (*TestSuiteRun, error)
	DeleteSuiteRun(ctx context.Context, projectID, suiteID, runID uint) error
	CreateCaseRun(ctx context.Context, projectID, suiteID, caseID uint, payload *TestCaseRun) (*TestCaseRun, error)
	GetCaseRun(ctx context.Context, projectID, suiteID, caseID, caseRunID uint) (*TestCaseRun, error)
	GetCaseRunRecording(ctx context.Context, projectID, suiteID, caseID, caseRunID uint) (*TestCaseRunRecording, error)
}

type service struct {
	repo         Repository
	roleResolver access.RoleResolver
}

func NewService(repo Repository, roleResolver access.RoleResolver) Service {
	return &service{repo: repo, roleResolver: roleResolver}
}

func (s *service) CreateSuiteRun(ctx context.Context, projectID, suiteID uint, payload *TestSuiteRun) (*TestSuiteRun, error) {
	return nil, nil
}
func (s *service) ListSuiteRuns(ctx context.Context, projectID, suiteID uint) ([]TestSuiteRun, error) {
	return nil, nil
}
func (s *service) GetSuiteRun(ctx context.Context, projectID, suiteID, runID uint) (*TestSuiteRun, error) {
	return nil, nil
}
func (s *service) DeleteSuiteRun(ctx context.Context, projectID, suiteID, runID uint) error {
	return nil
}
func (s *service) CreateCaseRun(ctx context.Context, projectID, suiteID, caseID uint, payload *TestCaseRun) (*TestCaseRun, error) {
	return nil, nil
}
func (s *service) GetCaseRun(ctx context.Context, projectID, suiteID, caseID, caseRunID uint) (*TestCaseRun, error) {
	return nil, nil
}
func (s *service) GetCaseRunRecording(ctx context.Context, projectID, suiteID, caseID, caseRunID uint) (*TestCaseRunRecording, error) {
	return nil, nil
}
