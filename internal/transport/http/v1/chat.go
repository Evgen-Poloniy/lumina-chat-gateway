package v1

import (
	"net/http"
	"time"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/transport/http/middleware"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// createChatReq is the request body for creating a chat.
type createChatReq struct {
	Prompt string `json:"prompt" binding:"required"`
	Model  string `json:"model" binding:"required"`
	Effort string `json:"effort" binding:"omitempty,oneof=low medium high"`
}

// updateChatReq is the request body for updating a chat.
type updateChatReq struct {
	Name   string `json:"name" binding:"required"`
	Model  string `json:"model" binding:"required"`
	Effort string `json:"effort" binding:"required,oneof=low medium high"`
}

// chatResp is the response body for a chat.
type chatResp struct {
	ChatID   uuid.UUID `json:"chat_id"`
	UserID   uuid.UUID `json:"user_id"`
	ChatName string    `json:"chat_name"`
	Model    string    `json:"model"`
	Effort   string    `json:"effort"`
}

// sendMessageReq is the request body for sending a message.
type sendMessageReq struct {
	Prompt string `json:"prompt" binding:"required"`
	Model  string `json:"model" binding:"required"`
	Effort string `json:"effort" binding:"omitempty,oneof=low medium high"`
}

// getMessagesReq is the query parameters for getting chat messages.
type getMessagesReq struct {
	Limit int `form:"limit" binding:"omitempty,gt=0,lte=100"`
	Page  int `form:"page" binding:"omitempty,gt=0"`
}

// messageResp is the response body for a message.
type messageResp struct {
	ID        uuid.UUID `json:"id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// messagesResp is the response body for a page of messages.
type messagesResp struct {
	ChatID   uuid.UUID     `json:"chat_id"`
	Messages []messageResp `json:"messages"`
}

// createChat handles chat creation requests.
func (h *Handler) createChat(c *gin.Context) {
	var req createChatReq
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(domain.NewAppError(
			domain.InvalidRequestBody,
			"invalid request body",
			err,
		))
		return
	}

	effort := req.Effort
	if effort == "" {
		effort = domain.DefaultEffort
	}

	createChat := domain.CreateChat{
		UserID: middleware.MustGetUserID(c),
		Prompt: req.Prompt,
		Model:  req.Model,
		Effort: effort,
	}

	chat, err := h.llm.CreateChat(c.Request.Context(), &createChat)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, chatResp{
		ChatID:   chat.ID,
		UserID:   chat.UserID,
		ChatName: chat.Name,
		Model:    chat.Model,
		Effort:   chat.Effort,
	})
}

// updateChat handles chat update requests.
func (h *Handler) updateChat(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		_ = c.Error(domain.NewAppError(
			domain.InvalidChatID,
			"invalid chat id",
			err,
		))
		return
	}

	var req updateChatReq
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(domain.NewAppError(
			domain.InvalidRequestBody,
			"invalid request body",
			err,
		))
		return
	}

	updateChat := domain.UpdateChat{
		ID:     id,
		Name:   req.Name,
		Model:  req.Model,
		Effort: req.Effort,
	}

	chat, err := h.llm.UpdateChat(c.Request.Context(), &updateChat)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, chatResp{
		ChatID:   chat.ID,
		UserID:   chat.UserID,
		ChatName: chat.Name,
		Model:    chat.Model,
		Effort:   chat.Effort,
	})
}

// deleteChat handles chat deletion requests.
func (h *Handler) deleteChat(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		_ = c.Error(domain.NewAppError(
			domain.InvalidChatID,
			"invalid chat id",
			err,
		))
		return
	}

	if err := h.llm.DeleteChat(c.Request.Context(), id); err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

// sendMessage handles message requests and publishes them for the LLM worker.
func (h *Handler) sendMessage(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		_ = c.Error(domain.NewAppError(
			domain.InvalidChatID,
			"invalid chat id",
			err,
		))
		return
	}

	var req sendMessageReq
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(domain.NewAppError(
			domain.InvalidRequestBody,
			"invalid request body",
			err,
		))
		return
	}

	effort := req.Effort
	if effort == "" {
		effort = domain.DefaultEffort
	}

	message := domain.PromptMessage{
		UserID: middleware.MustGetUserID(c),
		ChatID: id,
		Prompt: req.Prompt,
		Model:  req.Model,
		Effort: effort,
	}

	if err := h.llm.PromptMessage(c.Request.Context(), message); err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusAccepted)
}

// getMessages handles chat message history requests.
// Messages are ordered by ID; limit and page control pagination.
func (h *Handler) getMessages(c *gin.Context) {
	chatID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		_ = c.Error(domain.NewAppError(
			domain.InvalidChatID,
			"invalid chat id",
			err,
		))
		return
	}

	var req getMessagesReq
	if err := c.ShouldBindQuery(&req); err != nil {
		_ = c.Error(domain.NewAppError(
			domain.InvalidQueryParam,
			"invalid query parameters",
			err,
		))
		return
	}

	messages, err := h.llm.GetMessages(c.Request.Context(), &domain.GetMessages{
		UserID: middleware.MustGetUserID(c),
		ChatID: chatID,
		Limit:  req.Limit,
		Page:   req.Page,
	})
	if err != nil {
		_ = c.Error(err)
		return
	}

	resp := messagesResp{
		ChatID:   chatID,
		Messages: make([]messageResp, 0, len(messages)),
	}

	for _, message := range messages {
		resp.Messages = append(resp.Messages, messageResp{
			ID:        message.ID,
			Content:   message.Content,
			CreatedAt: message.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, resp)
}
