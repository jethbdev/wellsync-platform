package testsuite

import (
	"context"

	"gorm.io/gorm"
)

type Repository interface {
	FindSuites(ctx context.Context, projectID uint) ([]TestSuite, error)
	CreateSuite(ctx context.Context, entity *TestSuite) (*TestSuite, error)
	FindSuiteByID(ctx context.Context, projectID, suiteID uint) (*TestSuite, error)
	UpdateSuite(ctx context.Context, entity *TestSuite) (*TestSuite, error)
	DeleteSuite(ctx context.Context, projectID, suiteID uint) error
}

type gormRepo struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &gormRepo{db: db} }

func stubCtx(ctx context.Context) error { return ctx.Err() }

func (r *gormRepo) FindSuites(ctx context.Context, projectID uint) ([]TestSuite, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) CreateSuite(ctx context.Context, entity *TestSuite) (*TestSuite, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) FindSuiteByID(ctx context.Context, projectID, suiteID uint) (*TestSuite, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) UpdateSuite(ctx context.Context, entity *TestSuite) (*TestSuite, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) DeleteSuite(ctx context.Context, projectID, suiteID uint) error {
	return stubCtx(ctx)
}
