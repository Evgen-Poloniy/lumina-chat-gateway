package llm

import (
	"context"

	"github.com/google/uuid"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// Generate a mock of ChatRepository to test the LLM service in isolation from PostgreSQL.
//go:generate go tool mockgen -source=llm.go -destination=mocks/mock_chat_repository.go -package=mock_chat_repository

// ChatRepository stores chats.
type ChatRepository interface {
	// CreateChat creates a chat and returns it.
	CreateChat(ctx context.Context, chat *domain.CreateChat) (domain.Chat, error)

	// UpdateChat updates a chat's name and model and returns it.
	UpdateChat(ctx context.Context, chat *domain.UpdateChat) (domain.Chat, error)

	// DeleteChat deletes a chat by ID.
	DeleteChat(ctx context.Context, id uuid.UUID) error
}

// LLMService interacts with the LLM backend.
type LLMService struct {
	chat ChatRepository
	cfg  *config.LLMConfig
}

// NewLLMService creates an LLM service.
func NewLLMService(chat ChatRepository, cfg *config.LLMConfig) *LLMService {
	return &LLMService{
		chat: chat,
		cfg:  cfg,
	}
}
