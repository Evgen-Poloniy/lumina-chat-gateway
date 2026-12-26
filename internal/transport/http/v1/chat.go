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

// paginationReq is the query parameters for paginated lists.
type paginationReq struct {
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

// chatsResp is the response body for a list of chats.
type chatsResp struct {
	Chats []chatResp `json:"chats"`
}

// createChat handles chat creation requests.
//
// @ID createChatV1
// @Summary Create a chat and send the first prompt
// @Tags chats
// @Accept json
// @Produce json
// @Param request body createChatReq true "Chat creation request"
// @Success 201 {object} chatResp
// @Failure 400 {object} middleware.Error
// @Failure 500 {object} middleware.Error
// @Security BearerAuth
// @Router /api/v1/chat [post]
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

	c.JSON(http.StatusCreated, newChatResp(chat))
}

// updateChat handles chat update requests.
//
// @ID updateChatV1
// @Summary Update a chat
// @Tags chats
// @Accept json
// @Produce json
// @Param id path string true "Chat ID"
// @Param request body updateChatReq true "Chat update request"
// @Success 200 {object} chatResp
// @Failure 400 {object} middleware.Error
// @Failure 404 {object} middleware.Error
// @Failure 500 {object} middleware.Error
// @Security BearerAuth
// @Router /api/v1/chat/{id} [patch]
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
		UserID: middleware.MustGetUserID(c),
		Name:   req.Name,
		Model:  req.Model,
		Effort: req.Effort,
	}

	chat, err := h.llm.UpdateChat(c.Request.Context(), &updateChat)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, newChatResp(chat))
}

// deleteChat handles chat deletion requests.
//
// @ID deleteChatV1
// @Summary Delete a chat
// @Tags chats
// @Param id path string true "Chat ID"
// @Success 204
// @Failure 400 {object} middleware.Error
// @Failure 404 {object} middleware.Error
// @Failure 500 {object} middleware.Error
// @Security BearerAuth
// @Router /api/v1/chat/{id} [delete]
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

	if err := h.llm.DeleteChat(c.Request.Context(), id, middleware.MustGetUserID(c)); err != nil {
		_ = c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}

// sendMessage handles message requests and publishes them for the LLM worker.
//
// @ID sendMessageV1
// @Summary Send a message
// @Tags messages
// @Accept json
// @Produce json
// @Param id path string true "Chat ID"
// @Param request body sendMessageReq true "Message request"
// @Success 202
// @Failure 400 {object} middleware.Error
// @Failure 500 {object} middleware.Error
// @Security BearerAuth
// @Router /api/v1/chat/{id}/messages [post]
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
//
// @ID getMessagesV1
// @Summary Get chat messages
// @Tags messages
// @Produce json
// @Param id path string true "Chat ID"
// @Param limit query int false "Page size (1..100); omitted returns all messages"
// @Param page query int false "Page number (1-based)"
// @Success 200 {object} messagesResp
// @Failure 400 {object} middleware.Error
// @Failure 404 {object} middleware.Error
// @Failure 500 {object} middleware.Error
// @Security BearerAuth
// @Router /api/v1/chat/{id}/messages [get]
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

	var req paginationReq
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

// getChats handles chat list requests.
// Chats are ordered from newest to oldest; limit and page control pagination.
//
// @ID getChatsV1
// @Summary List chats
// @Tags chats
// @Produce json
// @Param limit query int false "Page size (1..100); omitted returns all chats"
// @Param page query int false "Page number (1-based)"
// @Success 200 {object} chatsResp
// @Failure 400 {object} middleware.Error
// @Failure 500 {object} middleware.Error
// @Security BearerAuth
// @Router /api/v1/chats [get]
func (h *Handler) getChats(c *gin.Context) {
	var req paginationReq
	if err := c.ShouldBindQuery(&req); err != nil {
		_ = c.Error(domain.NewAppError(
			domain.InvalidQueryParam,
			"invalid query parameters",
			err,
		))
		return
	}

	chats, err := h.llm.GetChats(c.Request.Context(), &domain.GetChats{
		UserID: middleware.MustGetUserID(c),
		Limit:  req.Limit,
		Page:   req.Page,
	})
	if err != nil {
		_ = c.Error(err)
		return
	}

	resp := chatsResp{
		Chats: make([]chatResp, 0, len(chats)),
	}

	for _, chat := range chats {
		resp.Chats = append(resp.Chats, newChatResp(chat))
	}

	c.JSON(http.StatusOK, resp)
}

// newChatResp converts a domain chat to the response body.
func newChatResp(chat domain.Chat) chatResp {
	return chatResp{
		ChatID:   chat.ID,
		UserID:   chat.UserID,
		ChatName: chat.Name,
		Model:    chat.Model,
		Effort:   chat.Effort,
	}
}
