package llm

import (
	"context"
	"errors"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
	"github.com/google/uuid"
)

// CreateChat creates a chat and returns it.
// The chat name is generated from the prompt and limited to the configured length.
func (s *LLMService) CreateChat(ctx context.Context, chat *domain.CreateChat) (domain.Chat, error) {
	chat.ID, _ = uuid.NewV7()

	chat.Name = domain.MakeChatName(chat.Prompt, s.cfg.ChatNameMaxLength)

	created, err := s.chatRepository.CreateChat(ctx, chat)
	if err != nil {
		return domain.Chat{}, domain.NewAppError(
			domain.InternalError,
			"failed to create chat",
			err,
		)
	}

	return created, nil
}

// UpdateChat updates a chat's name and model and returns it.
func (s *LLMService) UpdateChat(ctx context.Context, chat *domain.UpdateChat) (domain.Chat, error) {
	updated, err := s.chatRepository.UpdateChat(ctx, chat)
	if err != nil {
		if errors.Is(err, domain.ErrChatNotFound) {
			return domain.Chat{}, domain.NewAppError(
				domain.ChatNotFound,
				"chat not found",
				err,
			)
		}

		return domain.Chat{}, domain.NewAppError(
			domain.InternalError,
			"failed to update chat",
			err,
		)
	}

	return updated, nil
}

// DeleteChat deletes a chat by ID.
func (s *LLMService) DeleteChat(ctx context.Context, id uuid.UUID) error {
	if err := s.chatRepository.DeleteChat(ctx, id); err != nil {
		if errors.Is(err, domain.ErrChatNotFound) {
			return domain.NewAppError(
				domain.ChatNotFound,
				"chat not found",
				err,
			)
		}

		return domain.NewAppError(
			domain.InternalError,
			"failed to delete chat",
			err,
		)
	}

	return nil
}

// PromptMessage publishes a message request event for the LLM worker.
func (s *LLMService) PromptMessage(ctx context.Context, message domain.PromptMessage) error {
	if err := s.publisher.PublishRequest(ctx, message); err != nil {
		return domain.NewAppError(
			domain.InternalError,
			"failed to send message",
			err,
		)
	}

	return nil
}
