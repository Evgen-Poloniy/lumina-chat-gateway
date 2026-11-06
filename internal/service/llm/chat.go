package llm

import (
	"context"
	"fmt"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// CreateChat creates a chat and returns it.
// The chat name is generated from the prompt and limited to the configured length.
func (s *LLMService) CreateChat(ctx context.Context, chat *domain.CreateChat) (domain.Chat, error) {
	chat.Name = domain.MakeChatName(chat.Prompt, s.cfg.ChatNameMaxLength)

	created, err := s.chat.CreateChat(ctx, chat)
	if err != nil {
		return domain.Chat{}, fmt.Errorf("create chat error: %w", err)
	}

	return created, nil
}
