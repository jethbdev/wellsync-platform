package conversation

import "time"

type CreateConversationRequest struct {
	Title string `json:"title"`
}

type UpdateConversationRequest struct {
	Title  string             `json:"title"`
	Status ConversationStatus `json:"status"`
}

type CreateMessageRequest struct {
	Content string `json:"content"`
}

type ChatMentionInput struct {
	EntityType  string `json:"entity_type"`
	EntityID    uint   `json:"entity_id"`
	DisplayName string `json:"display_name"`
}

type CreateProjectChatMessageRequest struct {
	Content  string             `json:"content"`
	Mentions []ChatMentionInput `json:"mentions,omitempty"`
}

type ConversationResponse struct {
	ID            uint             `json:"id"`
	ProjectID     uint             `json:"project_id"`
	UserID        *uint            `json:"user_id,omitempty"`
	Type          ConversationType `json:"type"`
	Title         string           `json:"title"`
	Status        string           `json:"status"`
	LastMessageAt *time.Time       `json:"last_message_at,omitempty"`
}

type MessageResponse struct {
	ID             uint   `json:"id"`
	ConversationID uint   `json:"conversation_id"`
	Role           string `json:"role"`
	Content        string `json:"content"`
}

type ToolCallResponse struct {
	ID        uint   `json:"id"`
	MessageID uint   `json:"message_id"`
	ToolName  string `json:"tool_name"`
	Status    string `json:"status"`
	Output    string `json:"output"`
}

type ListMeta struct {
	Total int `json:"total"`
}

type ConversationEnvelope struct {
	Data ConversationResponse `json:"data"`
}

type ConversationListEnvelope struct {
	Data []ConversationResponse `json:"data"`
	Meta ListMeta               `json:"meta"`
}

type MessageEnvelope struct {
	Data MessageResponse `json:"data"`
}

type MessageListEnvelope struct {
	Data []MessageResponse `json:"data"`
	Meta ListMeta          `json:"meta"`
}

type ToolCallListEnvelope struct {
	Data []ToolCallResponse `json:"data"`
	Meta ListMeta           `json:"meta"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}
