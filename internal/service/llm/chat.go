package llm

import (
	"context"
	"errors"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
	"github.com/google/uuid"
)

// CreateChat creates a chat and publishes its first prompt.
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

	err = s.publisher.PublishRequest(ctx, domain.PromptMessage{
		UserID: created.UserID,
		ChatID: created.ID,
		Prompt: chat.Prompt,
		Model:  chat.Model,
		Effort: chat.Effort,
	})
	if err != nil {
		// The chat has no messages yet, so remove it to let the client retry.
		_ = s.chatRepository.DeleteChat(ctx, created.ID, created.UserID)

		return domain.Chat{}, domain.NewAppError(
			domain.InternalError,
			"failed to send message",
			err,
		)
	}

	return created, nil
}

// UpdateChat updates a chat's name, model and effort and returns it.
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

// DeleteChat deletes a chat owned by the user.
func (s *LLMService) DeleteChat(ctx context.Context, id, userID uuid.UUID) error {
	if err := s.chatRepository.DeleteChat(ctx, id, userID); err != nil {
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

// GetMessages returns messages of a chat.
// Messages are ordered by ID, so the client can pass the last received ID as the next cursor.
// Message IDs are expected to be UUIDv7: their order matches the creation order.
func (s *LLMService) GetMessages(
	ctx context.Context,
	params *domain.GetMessages,
) ([]domain.Message, error) {
	query := *params
	if query.Limit > domain.MaxPageLimit {
		query.Limit = domain.MaxPageLimit
	}

	if query.Page <= 0 {
		query.Page = 1
	}

	messages, err := s.chatRepository.GetMessages(ctx, &query)
	if err != nil {
		if errors.Is(err, domain.ErrChatNotFound) {
			return nil, domain.NewAppError(
				domain.ChatNotFound,
				"chat not found",
				err,
			)
		}

		return nil, domain.NewAppError(
			domain.InternalError,
			"failed to get messages",
			err,
		)
	}

	return messages, nil
}

// GetChats returns a user's chats ordered from newest to oldest.
func (s *LLMService) GetChats(ctx context.Context, params *domain.GetChats) ([]domain.Chat, error) {
	query := *params
	if query.Limit > domain.MaxPageLimit {
		query.Limit = domain.MaxPageLimit
	}

	if query.Page <= 0 {
		query.Page = 1
	}

	chats, err := s.chatRepository.GetChats(ctx, &query)
	if err != nil {
		return nil, domain.NewAppError(
			domain.InternalError,
			"failed to get chats",
			err,
		)
	}

	return chats, nil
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
