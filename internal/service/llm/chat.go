package llm

import (
	"context"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
	"github.com/google/uuid"
)

// CreateChat creates a chat and returns it.
// The chat name is generated from the prompt and limited to the configured length.
func (s *LLMService) CreateChat(ctx context.Context, chat *domain.CreateChat) (domain.Chat, error) {
	chat.ID, _ = uuid.NewV7()

	chat.Name = domain.MakeChatName(chat.Prompt, s.cfg.ChatNameMaxLength)

	created, err := s.chat.CreateChat(ctx, chat)
	if err != nil {
		return domain.Chat{}, domain.NewAppError(
			domain.InternalError,
			"failed to create chat",
			err,
		)
	}

	return created, nil
}
