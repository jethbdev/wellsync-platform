package notification

import "context"

type Service interface {
	ListNotifications(ctx context.Context, userID uint, isRead *bool, limit uint) ([]Notification, error)
	MarkAsRead(ctx context.Context, userID, notificationID uint) (*Notification, error)
	MarkAllAsRead(ctx context.Context, userID uint) (uint, error)
	DeleteNotification(ctx context.Context, userID, notificationID uint) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) ListNotifications(ctx context.Context, userID uint, isRead *bool, limit uint) ([]Notification, error) {
	return nil, nil
}

func (s *service) MarkAsRead(ctx context.Context, userID, notificationID uint) (*Notification, error) {
	return nil, nil
}

func (s *service) MarkAllAsRead(ctx context.Context, userID uint) (uint, error) {
	return 0, nil
}

func (s *service) DeleteNotification(ctx context.Context, userID, notificationID uint) error {
	return nil
}
