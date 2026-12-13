package v1

import (
	"context"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/transport/http/middleware"
)

// Generate a mock of LLMService to test HTTP handlers with httptest without a real service.
//go:generate go tool mockgen -source=handler.go -destination=mocks/mock_llm_service.go -package=mock_llm_service

// LLMService defines the chat operations used by the v1 HTTP API.
type LLMService interface {
	// CreateChat creates a chat and returns it.
	CreateChat(ctx context.Context, chat *domain.CreateChat) (domain.Chat, error)

	// UpdateChat updates a chat's name, model and effort and returns it.
	UpdateChat(ctx context.Context, chat *domain.UpdateChat) (domain.Chat, error)

	// DeleteChat deletes a chat owned by the user.
	DeleteChat(ctx context.Context, id, userID uuid.UUID) error

	// PromptMessage publishes a message request event for the LLM worker.
	PromptMessage(ctx context.Context, message domain.PromptMessage) error

	// GetMessages returns messages of a chat owned by the user.
	GetMessages(ctx context.Context, params *domain.GetMessages) ([]domain.Message, error)

	// GetChats returns a user's chats ordered from newest to oldest.
	GetChats(ctx context.Context, params *domain.GetChats) ([]domain.Chat, error)
}

// Handler serves the v1 HTTP API.
type Handler struct {
	corsConfig *config.CORSConfig
	authConfig *config.AuthConfig
	keys       keyfunc.Keyfunc
	llm        LLMService
}

// NewHandler creates a v1 API handler.
// Authentication is enabled when the JWKS keyfunc is provided.
func NewHandler(
	corsConfig *config.CORSConfig,
	authConfig *config.AuthConfig,
	keys keyfunc.Keyfunc,
	llm LLMService,
) *Handler {
	return &Handler{
		corsConfig: corsConfig,
		authConfig: authConfig,
		keys:       keys,
		llm:        llm,
	}
}

// RegisterRoutes registers the v1 API routes on the router.
func (h *Handler) RegisterRoutes(router gin.IRouter) {
	api := router.Group("/api/v1")
	api.Use(middleware.CORS(h.corsConfig))

	if h.keys != nil {
		api.Use(middleware.Auth(h.keys, h.authConfig))
	}

	chats := api.Group("/chats")
	{
		chats.GET("", h.getChats)
	}

	chat := api.Group("/chat")
	{
		chat.POST("", h.createChat)
		chat.PATCH("/:id", h.updateChat)
		chat.DELETE("/:id", h.deleteChat)

		messages := chat.Group("/:id/messages")
		{
			messages.POST("", h.sendMessage)
			messages.GET("", h.getMessages)
		}
	}
}
