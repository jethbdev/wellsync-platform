package conversation

import (
	"time"

	"gorm.io/gorm"
)

// Conversation is a thread scoped to a project: AI chats are user-owned; CHAT may use nil UserID.
type Conversation struct {
	gorm.Model
	ProjectID     uint             `gorm:"index"`
	UserID        *uint            `gorm:"index"` // nil = CHAT type
	Type          ConversationType `gorm:"index;default:'AI'"`
	Title         string
	Status        ConversationStatus `gorm:"index;default:'ACTIVE'"`
	LastMessageAt *time.Time         `gorm:"index"`
}

// Message is a single turn in a conversation.
// Role mirrors the Anthropic API format so history can be fed to the API as-is.
type Message struct {
	gorm.Model
	ConversationID uint        `gorm:"index"`
	Role           MessageRole `gorm:"index"` // "user" | "assistant" | "tool"
	Content        string      `gorm:"type:text"`
	// InputTokens / OutputTokens track per-message usage for cost visibility.
	InputTokens  int
	OutputTokens int
}

// MessageMention records an @mention of a domain entity within a message.
// EntityType is the Go type name: "TestSuite" | "TestCase" | "ProjectEnvironment".
// DisplayName is snapshotted at mention time so it survives renames.
type MessageMention struct {
	gorm.Model
	MessageID   uint   `gorm:"index"`
	EntityType  string `gorm:"index"` // "TestSuite" | "TestCase" | "ProjectEnvironment"
	EntityID    uint   `gorm:"index"`
	DisplayName string // snapshotted at mention time
}

// ToolCall records a single MCP tool invocation made by the agent during a message turn.
// Stored as rows (not a JSON blob) so the audit trail is queryable —
// useful for debugging what the agent actually did (e.g. "why did the AI overwrite my test case").
type ToolCall struct {
	gorm.Model
	MessageID    uint           `gorm:"index"`
	ToolName     string         `gorm:"index"`     // MCP tool name e.g. "create_test_case", "run_suite"
	Input        string         `gorm:"type:text"` // JSON-encoded arguments sent to the tool
	Output       string         `gorm:"type:text"` // JSON-encoded result returned by the tool
	Status       ToolCallStatus `gorm:"index;default:'PENDING'"`
	ErrorMessage string         `gorm:"type:text"`
	StartedAt    *time.Time
	CompletedAt  *time.Time
	Duration     *int // milliseconds
}

// ─── ENUMS ────────────────────────────────────────────────────────────────────

type ConversationStatus string

const (
	ConversationActive   ConversationStatus = "ACTIVE"
	ConversationArchived ConversationStatus = "ARCHIVED"
)

type ConversationType string

const (
	ConversationTypeAI   ConversationType = "AI"
	ConversationTypeChat ConversationType = "CHAT"
)

type MessageRole string

const (
	MessageRoleUser      MessageRole = "user"
	MessageRoleAssistant MessageRole = "assistant"
	MessageRoleTool      MessageRole = "tool"
)

type ToolCallStatus string

const (
	ToolCallPending ToolCallStatus = "PENDING"
	ToolCallRunning ToolCallStatus = "RUNNING"
	ToolCallSuccess ToolCallStatus = "SUCCESS"
	ToolCallFailed  ToolCallStatus = "FAILED"
	ToolCallTimeout ToolCallStatus = "TIMEOUT"
)
