package notification

import (
	"context"

	"gorm.io/gorm"
)

type Repository interface {
	FindByID(ctx context.Context, notificationID uint) (*Notification, error)
	FindByUser(ctx context.Context, userID uint, isRead *bool, limit uint) ([]Notification, error)
	Update(ctx context.Context, entity *Notification) (*Notification, error)
	MarkAllAsRead(ctx context.Context, userID uint) (uint, error)
	Delete(ctx context.Context, notificationID uint) error
}

type gormRepo struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &gormRepo{db: db} }

func stubCtx(ctx context.Context) error { return ctx.Err() }

func (r *gormRepo) FindByID(ctx context.Context, notificationID uint) (*Notification, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}

func (r *gormRepo) FindByUser(ctx context.Context, userID uint, isRead *bool, limit uint) ([]Notification, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}

func (r *gormRepo) Update(ctx context.Context, entity *Notification) (*Notification, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}

func (r *gormRepo) MarkAllAsRead(ctx context.Context, userID uint) (uint, error) {
	if err := stubCtx(ctx); err != nil {
		return 0, err
	}
	return 0, nil
}

func (r *gormRepo) Delete(ctx context.Context, notificationID uint) error {
	return stubCtx(ctx)
}
