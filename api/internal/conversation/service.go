package conversation

import (
	"context"
	"time"

	"github.com/jethbdev/speck-api/internal/access"
)

type Service interface {
	ListConversations(ctx context.Context, projectID uint) ([]Conversation, error)
	CreateConversation(ctx context.Context, projectID uint, payload *Conversation) (*Conversation, error)
	GetConversation(ctx context.Context, projectID, conversationID uint) (*Conversation, error)
	UpdateConversation(ctx context.Context, projectID, conversationID uint, payload *Conversation) (*Conversation, error)
	DeleteConversation(ctx context.Context, projectID, conversationID uint) error
	CreateMessage(ctx context.Context, projectID, conversationID uint, payload *Message) (*Message, error)
	ListMessages(ctx context.Context, projectID, conversationID uint) ([]Message, error)
	ListToolCalls(ctx context.Context, projectID, conversationID uint) ([]ToolCall, error)

	GetProjectChat(ctx context.Context, projectID uint) (*Conversation, error)
	CreateProjectChatMessage(ctx context.Context, projectID uint, payload *Message) (*Message, error)
	ListProjectChatMessages(ctx context.Context, projectID uint, limit int, before *uint) ([]Message, error)
}

type service struct {
	repo         Repository
	roleResolver access.RoleResolver
}

func NewService(repo Repository, roleResolver access.RoleResolver) Service {
	return &service{repo: repo, roleResolver: roleResolver}
}

func (s *service) ListConversations(ctx context.Context, projectID uint) ([]Conversation, error) {
	return nil, nil
}
func (s *service) CreateConversation(ctx context.Context, projectID uint, payload *Conversation) (*Conversation, error) {
	return nil, nil
}

// GetConversation loads a conversation by ID with a bounded DB deadline (inherits request cancellation from ctx).
func (s *service) GetConversation(ctx context.Context, projectID, conversationID uint) (*Conversation, error) {
	callCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	return s.repo.FindConversationByID(callCtx, projectID, conversationID)
}

func (s *service) UpdateConversation(ctx context.Context, projectID, conversationID uint, payload *Conversation) (*Conversation, error) {
	return nil, nil
}
func (s *service) DeleteConversation(ctx context.Context, projectID, conversationID uint) error {
	return nil
}
func (s *service) CreateMessage(ctx context.Context, projectID, conversationID uint, payload *Message) (*Message, error) {
	return nil, nil
}
func (s *service) ListMessages(ctx context.Context, projectID, conversationID uint) ([]Message, error) {
	return nil, nil
}
func (s *service) ListToolCalls(ctx context.Context, projectID, conversationID uint) ([]ToolCall, error) {
	return nil, nil
}

func (s *service) GetProjectChat(ctx context.Context, projectID uint) (*Conversation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, nil
}

func (s *service) CreateProjectChatMessage(ctx context.Context, projectID uint, payload *Message) (*Message, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, nil
}

func (s *service) ListProjectChatMessages(ctx context.Context, projectID uint, limit int, before *uint) ([]Message, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, nil
}
