package conversation

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func replyErr(ctx *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
	return true
}

type Handler struct{ svc Service }

func NewHandler(svc Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup) {
	h.registerAIRoutes(rg)
	h.registerProjectChatRoutes(rg)
}

func (h *Handler) registerAIRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/projects/:projectId/conversations")
	g.GET("", h.ListConversations)
	g.POST("", h.CreateConversation)
	g.GET("/:conversationId", h.GetConversation)
	g.PATCH("/:conversationId", h.UpdateConversation)
	g.DELETE("/:conversationId", h.DeleteConversation)
	g.POST("/:conversationId/messages", h.CreateMessage)
	g.GET("/:conversationId/messages", h.ListMessages)
	g.GET("/:conversationId/tool-calls", h.ListToolCalls)
}

func (h *Handler) registerProjectChatRoutes(rg *gin.RouterGroup) {
	g := rg.Group("/projects/:projectId/chat")
	g.GET("", h.GetProjectChat)
	g.POST("/messages", h.CreateProjectChatMessage)
	g.GET("/messages", h.ListProjectChatMessages)
}

// ListConversations godoc
// @Summary      List conversations
// @Tags         conversations-ai-agent
// @Produce      json
// @Param        projectId  path  integer  true  "Project ID"
// @Success      200        {object}  ConversationListEnvelope
// @Router       /projects/{projectId}/conversations [get]
func (h *Handler) ListConversations(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.ListConversations(reqCtx, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, ConversationListEnvelope{Data: []ConversationResponse{}, Meta: ListMeta{Total: 0}})
}

// CreateConversation godoc
// @Summary      Create conversation
// @Tags         conversations-ai-agent
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                 true  "Project ID"
// @Param        body       body      CreateConversationRequest  true  "Conversation payload"
// @Success      201        {object}  ConversationEnvelope
// @Router       /projects/{projectId}/conversations [post]
func (h *Handler) CreateConversation(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.CreateConversation(reqCtx, 0, &Conversation{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusCreated, ConversationEnvelope{Data: ConversationResponse{}})
}

// GetConversation godoc
// @Summary      Get conversation
// @Tags         conversations-ai-agent
// @Produce      json
// @Param        projectId         path  integer  true  "Project ID"
// @Param        conversationId    path  integer  true  "Conversation ID"
// @Success      200               {object}  ConversationEnvelope
// @Router       /projects/{projectId}/conversations/{conversationId} [get]
func (h *Handler) GetConversation(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.GetConversation(reqCtx, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, ConversationEnvelope{Data: ConversationResponse{}})
}

// UpdateConversation godoc
// @Summary      Update conversation
// @Tags         conversations-ai-agent
// @Accept       json
// @Produce      json
// @Param        projectId         path      integer                 true  "Project ID"
// @Param        conversationId    path      integer                 true  "Conversation ID"
// @Param        body              body      UpdateConversationRequest  true  "Update payload"
// @Success      200               {object}  ConversationEnvelope
// @Router       /projects/{projectId}/conversations/{conversationId} [patch]
func (h *Handler) UpdateConversation(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.UpdateConversation(reqCtx, 0, 0, &Conversation{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, ConversationEnvelope{Data: ConversationResponse{}})
}

// DeleteConversation godoc
// @Summary      Delete conversation
// @Tags         conversations-ai-agent
// @Param        projectId         path  integer  true  "Project ID"
// @Param        conversationId    path  integer  true  "Conversation ID"
// @Success      204               "No Content"
// @Router       /projects/{projectId}/conversations/{conversationId} [delete]
func (h *Handler) DeleteConversation(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if err := h.svc.DeleteConversation(reqCtx, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.Status(http.StatusNoContent)
}

// CreateMessage godoc
// @Summary      Create message
// @Description  Full message history is loaded from the database ordered by created_at ascending and passed directly to the Anthropic API. MessageRole values map 1:1 to the Anthropic API format — no transformation needed. User message is persisted first, then the AI response is streamed; tool calls are persisted as ToolCall rows during execution; last_message_at on the conversation is updated on completion.
// @Tags         conversations-ai-agent
// @Accept       json
// @Produce      json
// @Param        projectId         path      integer                 true  "Project ID"
// @Param        conversationId    path      integer                 true  "Conversation ID"
// @Param        body              body      CreateMessageRequest  true  "Message payload"
// @Success      201               {object}  MessageEnvelope
// @Router       /projects/{projectId}/conversations/{conversationId}/messages [post]
func (h *Handler) CreateMessage(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.CreateMessage(reqCtx, 0, 0, &Message{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusCreated, MessageEnvelope{Data: MessageResponse{}})
}

// ListMessages godoc
// @Summary      List messages
// @Tags         conversations-ai-agent
// @Produce      json
// @Param        projectId         path  integer  true  "Project ID"
// @Param        conversationId    path  integer  true  "Conversation ID"
// @Success      200               {object}  MessageListEnvelope
// @Router       /projects/{projectId}/conversations/{conversationId}/messages [get]
func (h *Handler) ListMessages(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.ListMessages(reqCtx, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, MessageListEnvelope{Data: []MessageResponse{}, Meta: ListMeta{Total: 0}})
}

// ListToolCalls godoc
// @Summary      List tool calls
// @Tags         conversations-ai-agent
// @Produce      json
// @Param        projectId         path  integer  true  "Project ID"
// @Param        conversationId    path  integer  true  "Conversation ID"
// @Success      200               {object}  ToolCallListEnvelope
// @Router       /projects/{projectId}/conversations/{conversationId}/tool-calls [get]
func (h *Handler) ListToolCalls(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.ListToolCalls(reqCtx, 0, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, ToolCallListEnvelope{Data: []ToolCallResponse{}, Meta: ListMeta{Total: 0}})
}

// GetProjectChat godoc
// @Summary      Get or create project chat
// @Description  Returns the single CHAT-type conversation for the project. Auto-created on first access if it does not exist.
// @Tags         conversations-project-chat
// @Produce      json
// @Param        projectId  path  integer  true  "Project ID"
// @Success      200        {object}  ConversationEnvelope
// @Router       /projects/{projectId}/chat [get]
func (h *Handler) GetProjectChat(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.GetProjectChat(reqCtx, 0); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, ConversationEnvelope{Data: ConversationResponse{}})
}

// CreateProjectChatMessage godoc
// @Summary      Post project chat message
// @Description  No AI, no tool calls — message is persisted and broadcast to all project members.
// @Tags         conversations-project-chat
// @Accept       json
// @Produce      json
// @Param        projectId  path      integer                         true  "Project ID"
// @Param        body       body      CreateProjectChatMessageRequest  true  "Message payload"
// @Success      201        {object}  MessageEnvelope
// @Router       /projects/{projectId}/chat/messages [post]
func (h *Handler) CreateProjectChatMessage(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	if _, err := h.svc.CreateProjectChatMessage(reqCtx, 0, &Message{}); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusCreated, MessageEnvelope{Data: MessageResponse{}})
}

// ListProjectChatMessages godoc
// @Summary      List project chat messages
// @Tags         conversations-project-chat
// @Produce      json
// @Param        projectId  path  integer  true  "Project ID"
// @Param        limit     query  int     false "Default 50"
// @Param        before    query  int     false "Message ID cursor"
// @Success      200       {array}  MessageResponse
// @Router       /projects/{projectId}/chat/messages [get]
func (h *Handler) ListProjectChatMessages(ctx *gin.Context) {
	reqCtx := ctx.Request.Context()
	limit := 50
	if v := ctx.DefaultQuery("limit", "50"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	var before *uint
	if v := ctx.Query("before"); v != "" {
		if n, err := strconv.ParseUint(v, 10, 64); err == nil {
			u := uint(n)
			before = &u
		}
	}
	if _, err := h.svc.ListProjectChatMessages(reqCtx, 0, limit, before); replyErr(ctx, err) {
		return
	}
	ctx.JSON(http.StatusOK, []MessageResponse{})
}
