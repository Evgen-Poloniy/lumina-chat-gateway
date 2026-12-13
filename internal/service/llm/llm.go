package llm

import (
	"context"

	"github.com/google/uuid"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

//go:generate go tool mockgen -destination=mocks/mock_chat_repository.go -package=mock_llm github.com/Evgen-Poloniy/lumina-chat-gateway/internal/service/llm ChatRepository

// ChatRepository stores chats.
type ChatRepository interface {
	// CreateChat creates a chat and returns it.
	CreateChat(ctx context.Context, chat *domain.CreateChat) (domain.Chat, error)

	// UpdateChat updates a chat's name, model and effort and returns it.
	UpdateChat(ctx context.Context, chat *domain.UpdateChat) (domain.Chat, error)

	// DeleteChat deletes a chat owned by the user.
	DeleteChat(ctx context.Context, id, userID uuid.UUID) error

	// GetMessages returns messages of a chat ordered by ID, using limit and page.
	GetMessages(ctx context.Context, params *domain.GetMessages) ([]domain.Message, error)

	// GetChats returns a user's chats ordered from newest to oldest.
	GetChats(ctx context.Context, params *domain.GetChats) ([]domain.Chat, error)
}

//go:generate go tool mockgen -destination=mocks/mock_prompt_repository.go -package=mock_llm github.com/Evgen-Poloniy/lumina-chat-gateway/internal/service/llm PromptRepository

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
