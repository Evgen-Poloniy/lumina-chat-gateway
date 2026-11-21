package v1

import (
	"net/http"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/transport/http/middleware"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// createChatReq is the request body for creating a chat.
type createChatReq struct {
	Prompt string `json:"prompt" binding:"required"`
	Model  string `json:"model" binding:"required"`
}

// updateChatReq is the request body for updating a chat.
type updateChatReq struct {
	Name  string `json:"name" binding:"required"`
	Model string `json:"model" binding:"required"`
}

// chatResp is the response body for a chat.
type chatResp struct {
	ChatID   uuid.UUID `json:"chat_id" binding:"required"`
	UserID   uuid.UUID `json:"user_id" binding:"required"`
	ChatName string    `json:"chat_name" binding:"required"`
	Model    string    `json:"model" binding:"required"`
}

// sendMessageReq is the request body for sending a message.
type sendMessageReq struct {
	Prompt string `json:"prompt" binding:"required"`
	Model  string `json:"model" binding:"required"`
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

	createChat := domain.CreateChat{
		UserID: middleware.MustGetUserID(c),
		Prompt: req.Prompt,
		Model:  req.Model,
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
		ID:    id,
		Name:  req.Name,
		Model: req.Model,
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

	message := domain.PromptMessage{
		UserID: middleware.MustGetUserID(c),
		ChatID: id,
		Prompt: req.Prompt,
		Model:  req.Model,
	}

	if err := h.llm.PromptMessage(c.Request.Context(), message); err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusAccepted)
}
