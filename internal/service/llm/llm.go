package llm

import (
	"context"

	"github.com/google/uuid"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

//go:generate go tool mockgen -source=llm.go -destination=mocks/mock_chat_repository.go -package=mock_llm

// ChatRepository stores chats.
type ChatRepository interface {
	// CreateChat creates a chat and returns it.
	CreateChat(ctx context.Context, chat *domain.CreateChat) (domain.Chat, error)

	// UpdateChat updates a chat's name and model and returns it.
	UpdateChat(ctx context.Context, chat *domain.UpdateChat) (domain.Chat, error)

	// DeleteChat deletes a chat by ID.
	DeleteChat(ctx context.Context, id uuid.UUID) error
}

//go:generate go tool mockgen -source=publisher.go -destination=mocks/mock_prompt_repository.go -package=mock_llm

// PromptRepository publishes prompt request events.
type PromptRepository interface {
	// PublishRequest publishes a request event for the LLM worker.
	PublishRequest(ctx context.Context, message domain.PromptMessage) error
}

// LLMService interacts with the LLM backend.
type LLMService struct {
	chatRepository ChatRepository
	publisher      PromptRepository
	cfg            *config.LLMConfig
}

// NewLLMService creates an LLM service.
func NewLLMService(
	chatRepository ChatRepository,
	publisher PromptRepository,
	cfg *config.LLMConfig,
) *LLMService {
	return &LLMService{
		chatRepository: chatRepository,
		publisher:      publisher,
		cfg:            cfg,
	}
}
