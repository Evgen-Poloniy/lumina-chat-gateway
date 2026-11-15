package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// reconnectDelay is the pause between subscription attempts.
const reconnectDelay = time.Second

// eventDTO is a flat event message published by the LLM worker.
type event struct {
	UserID string `json:"user_id"`
	ChatID string `json:"chat_id"`
	Token  string `json:"token"`
}

// Subscriber consumes LLM events from one Redis Pub/Sub channel.
type Subscriber struct {
	client  *redis.Client
	channel string
}

// NewSubscriber creates a Redis event subscriber.
func NewSubscriber(client *redis.Client, channel string) *Subscriber {
	return &Subscriber{
		client:  client,
		channel: channel,
	}
}

// Subscribe returns a channel of events.
// The channel is closed when the context is cancelled.
func (s *Subscriber) Subscribe(ctx context.Context) <-chan domain.LLMEvent {
	events := make(chan domain.LLMEvent)

	go s.run(ctx, events)

	return events
}

// run resubscribes until the context is cancelled.
func (s *Subscriber) run(ctx context.Context, events chan<- domain.LLMEvent) {
	defer close(events)

	for {
		err := s.subscribe(ctx, events)
		if err != nil {
			if ctx.Err() != nil {
				return
			}

			logrus.WithError(err).WithField("channel", s.channel).
				Error("redis event subscription stopped")
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(reconnectDelay):
		}
	}
}

// subscribe reads messages until the subscription fails.
func (s *Subscriber) subscribe(ctx context.Context, events chan<- domain.LLMEvent) error {
	pubsub := s.client.Subscribe(ctx, s.channel)

	defer func() {
		_ = pubsub.Close()
	}()

	// Subscribe does not wait for the Redis confirmation.
	if _, err := pubsub.Receive(ctx); err != nil {
		return fmt.Errorf("subscribe to redis channel %q: %w", s.channel, err)
	}

	logrus.WithField("channel", s.channel).Info("subscribed to redis channel")

	messages := pubsub.Channel()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-messages:
			if !ok {
				return domain.ErrRedisSubscriptionClosed
			}

			event, err := decodeEvent(msg.Payload)
			if err != nil {
				logrus.WithError(err).WithFields(logrus.Fields{
					"channel":      s.channel,
					"message_size": len(msg.Payload),
				}).Error("failed to decode redis event")

				continue
			}

			select {
			case events <- event:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
}

// decodeEvent converts a raw Redis payload into a domain event.
func decodeEvent(payload string) (domain.LLMEvent, error) {
	var dto event
	if err := json.Unmarshal([]byte(payload), &dto); err != nil {
		return domain.LLMEvent{}, fmt.Errorf("decode event JSON: %w", err)
	}

	if dto.UserID == "" {
		return domain.LLMEvent{}, domain.ErrMissingEventUserID
	}

	userID, err := uuid.Parse(dto.UserID)
	if err != nil {
		return domain.LLMEvent{}, fmt.Errorf("parse user_id: %w", err)
	}

	if dto.ChatID == "" {
		return domain.LLMEvent{}, domain.ErrMissingEventChatID
	}

	chatID, err := uuid.Parse(dto.ChatID)
	if err != nil {
		return domain.LLMEvent{}, fmt.Errorf("parse chat_id: %w", err)
	}

	return domain.LLMEvent{
		UserID: userID,
		ChatID: chatID,
		Token:  dto.Token,
	}, nil
}
