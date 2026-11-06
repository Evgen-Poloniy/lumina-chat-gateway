package v1

import (
	"net/http"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// createChatReq is the request body for creating a chat.
type createChatReq struct {
	UserID uuid.UUID `json:"user_id" binding:"required"`
	Prompt string    `json:"prompt" binding:"required"`
	Model  string    `json:"model" binding:"required"`
}

// createChatResp is the response body for a created chat.
type createChatResp struct {
	ChatID   uuid.UUID `json:"chat_id" binding:"required"`
	UserID   uuid.UUID `json:"user_id" binding:"required"`
	ChatName string    `json:"chat_name" binding:"required"`
	Model    string    `json:"model" binding:"required"`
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
		UserID: req.UserID,
		Prompt: req.Prompt,
		Model:  req.Model,
	}

	chat, err := h.llm.CreateChat(c.Request.Context(), &createChat)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, createChatResp{
		ChatID:   chat.ID,
		UserID:   chat.UserID,
		ChatName: chat.Name,
		Model:    chat.Model,
	})
}
