package testcase

import (
	"context"

	"gorm.io/gorm"
)

type Repository interface {
	FindCases(ctx context.Context, suiteID uint) ([]TestCase, error)
	CreateCase(ctx context.Context, entity *TestCase) (*TestCase, error)
	FindCaseByID(ctx context.Context, suiteID, caseID uint) (*TestCase, error)
	UpdateCase(ctx context.Context, entity *TestCase) (*TestCase, error)
	DeleteCase(ctx context.Context, suiteID, caseID uint) error
	FindComments(ctx context.Context, caseID uint) ([]TestCaseComment, error)
	CreateComment(ctx context.Context, entity *TestCaseComment) (*TestCaseComment, error)
	DeleteComment(ctx context.Context, caseID, commentID uint) error
}

type gormRepo struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &gormRepo{db: db} }

func stubCtx(ctx context.Context) error { return ctx.Err() }

func (r *gormRepo) FindCases(ctx context.Context, suiteID uint) ([]TestCase, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) CreateCase(ctx context.Context, entity *TestCase) (*TestCase, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) FindCaseByID(ctx context.Context, suiteID, caseID uint) (*TestCase, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) UpdateCase(ctx context.Context, entity *TestCase) (*TestCase, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) DeleteCase(ctx context.Context, suiteID, caseID uint) error {
	return stubCtx(ctx)
}
func (r *gormRepo) FindComments(ctx context.Context, caseID uint) ([]TestCaseComment, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) CreateComment(ctx context.Context, entity *TestCaseComment) (*TestCaseComment, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) DeleteComment(ctx context.Context, caseID, commentID uint) error {
	return stubCtx(ctx)
}
