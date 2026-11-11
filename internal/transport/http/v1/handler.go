package v1

import (
	"context"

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

	// UpdateChat updates a chat's name and model and returns it.
	UpdateChat(ctx context.Context, chat *domain.UpdateChat) (domain.Chat, error)

	// DeleteChat deletes a chat by ID.
	DeleteChat(ctx context.Context, id uuid.UUID) error
}

// Handler serves the v1 HTTP API.
type Handler struct {
	corsConfig *config.CORSConfig
	llm        LLMService
}

// NewHandler creates a v1 API handler.
func NewHandler(corsConfig *config.CORSConfig, llm LLMService) *Handler {
	return &Handler{
		corsConfig: corsConfig,
		llm:        llm,
	}
}

// RegisterRoutes registers the v1 API routes on the router.
func (h *Handler) RegisterRoutes(router gin.IRouter) {
	api := router.Group("/api/v1")
	api.Use(middleware.CORS(h.corsConfig))

	api.POST("/chat", h.createChat)
	api.PATCH("/chat/:id", h.updateChat)
	api.DELETE("/chat/:id", h.deleteChat)
}
