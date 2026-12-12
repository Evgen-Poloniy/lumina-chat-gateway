package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// requestEvent is the JSON message published for the LLM worker.
type requestEvent struct {
	UserID uuid.UUID `json:"user_id"`
	ChatID uuid.UUID `json:"chat_id"`
	Prompt string    `json:"prompt"`
	Model  string    `json:"model"`
	Effort string    `json:"effort"`
}

// PublishRequest publishes a request event for the LLM worker.
// The chat ID is used as the message key so that events of one chat stay ordered.
func (r *KafkaRepository) PublishRequest(ctx context.Context, message domain.PromptMessage) error {
	payload, err := json.Marshal(requestEvent{
		UserID: message.UserID,
		ChatID: message.ChatID,
		Prompt: message.Prompt,
		Model:  message.Model,
		Effort: message.Effort,
	})
	if err != nil {
		return fmt.Errorf("encode kafka request event: %w", err)
	}

	if err := r.client.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(message.ChatID.String()),
		Value: payload,
	}); err != nil {
		return fmt.Errorf("write kafka request event: %w", err)
	}

	return nil
}
