package conversation

import (
	"context"

	"gorm.io/gorm"
)

type Repository interface {
	FindConversations(ctx context.Context, projectID uint) ([]Conversation, error)
	CreateConversation(ctx context.Context, entity *Conversation) (*Conversation, error)
	FindConversationByID(ctx context.Context, projectID, conversationID uint) (*Conversation, error)
	UpdateConversation(ctx context.Context, entity *Conversation) (*Conversation, error)
	DeleteConversation(ctx context.Context, projectID, conversationID uint) error
	CreateMessage(ctx context.Context, entity *Message) (*Message, error)
	FindMessages(ctx context.Context, conversationID uint) ([]Message, error)
	FindToolCalls(ctx context.Context, conversationID uint) ([]ToolCall, error)
}

type gormRepo struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &gormRepo{db: db} }

func stubCtx(ctx context.Context) error { return ctx.Err() }

func (r *gormRepo) FindConversations(ctx context.Context, projectID uint) ([]Conversation, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) CreateConversation(ctx context.Context, entity *Conversation) (*Conversation, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) FindConversationByID(ctx context.Context, projectID, conversationID uint) (*Conversation, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) UpdateConversation(ctx context.Context, entity *Conversation) (*Conversation, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) DeleteConversation(ctx context.Context, projectID, conversationID uint) error {
	return stubCtx(ctx)
}
func (r *gormRepo) CreateMessage(ctx context.Context, entity *Message) (*Message, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) FindMessages(ctx context.Context, conversationID uint) ([]Message, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
func (r *gormRepo) FindToolCalls(ctx context.Context, conversationID uint) ([]ToolCall, error) {
	if err := stubCtx(ctx); err != nil {
		return nil, err
	}
	return nil, nil
}
