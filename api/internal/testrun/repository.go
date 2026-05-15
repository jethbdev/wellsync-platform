package testrun

import (
	"context"

	"gorm.io/gorm"
)

type Repository interface {
	CreateSuiteRun(ctx context.Context, entity *TestSuiteRun) (*TestSuiteRun, error)
	FindSuiteRuns(ctx context.Context, suiteID uint) ([]TestSuiteRun, error)
	FindSuiteRunByID(ctx context.Context, suiteID, runID uint) (*TestSuiteRun, error)
	DeleteSuiteRun(ctx context.Context, suiteID, runID uint) error
	CreateCaseRun(ctx context.Context, entity *TestCaseRun) (*TestCaseRun, error)
	FindCaseRunByID(ctx context.Context, caseID, caseRunID uint) (*TestCaseRun, error)
	FindCaseRunRecording(ctx context.Context, caseRunID uint) (*TestCaseRunRecording, error)
}

type gormRepo struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &gormRepo{db: db} }

func stubCtx(ctx context.Context) error { return ctx.Err() }

func (r *gormRepo) CreateSuiteRun(ctx context.Context, entity *TestSuiteRun) (*TestSuiteRun, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) FindSuiteRuns(ctx context.Context, suiteID uint) ([]TestSuiteRun, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) FindSuiteRunByID(ctx context.Context, suiteID, runID uint) (*TestSuiteRun, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) DeleteSuiteRun(ctx context.Context, suiteID, runID uint) error {
	return stubCtx(ctx)
}
func (r *gormRepo) CreateCaseRun(ctx context.Context, entity *TestCaseRun) (*TestCaseRun, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) FindCaseRunByID(ctx context.Context, caseID, caseRunID uint) (*TestCaseRun, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) FindCaseRunRecording(ctx context.Context, caseRunID uint) (*TestCaseRunRecording, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
