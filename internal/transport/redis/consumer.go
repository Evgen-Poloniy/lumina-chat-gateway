package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// channelField is the log field name for the Redis channel.
const channelField = "channel"

// defaultReconnectDelay is used when the configured reconnect delay is not positive.
const defaultReconnectDelay = time.Second

// event is a flat event message published by the LLM worker.
type event struct {
	UserID string `json:"user_id"`
	ChatID string `json:"chat_id"`
	Token  string `json:"token"`
}

// EventService handles LLM events received from Redis.
type EventService interface {
	// HandleEvent delivers the event to the clients of its user.
	HandleEvent(event domain.LLMEvent) error
}

// Consumer is the Redis transport consumer.
// It owns the Redis client and forwards received events to the event service.
type Consumer struct {
	client         *redis.Client
	channel        string
	reconnectDelay time.Duration
	eventService   EventService
}

// NewConsumer creates the Redis transport consumer and verifies connectivity.
// The event service receives every event published to the configured channel.
func NewConsumer(
	ctx context.Context,
	cfg *config.RedisConfig,
	eventService EventService,
	opts ...Option,
) (*Consumer, error) {
	client, err := newClient(ctx, cfg, opts...)
	if err != nil {
		return nil, err
	}

	reconnectDelay := cfg.ReconnectDelay
	if reconnectDelay <= 0 {
		reconnectDelay = defaultReconnectDelay
	}

	return &Consumer{
		client:         client,
		channel:        cfg.Channel,
		reconnectDelay: reconnectDelay,
		eventService:   eventService,
	}, nil
}

// Close closes the underlying Redis client.
func (c *Consumer) Close() error {
	return c.client.Close()
}

// Run subscribes to the configured channel and forwards events to the event
// service until the context is cancelled, reconnecting on subscription failures.
func (c *Consumer) Run(ctx context.Context) error {
	timer := time.NewTimer(c.reconnectDelay)

	defer timer.Stop()

	for {
		err := c.subscribe(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}

			logrus.WithError(err).WithField(channelField, c.channel).
				Error("redis event subscription stopped")
		}

		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}

		timer.Reset(c.reconnectDelay)

		select {
		case <-ctx.Done():
			return nil
		case <-timer.C:
		}
	}
}

// subscribe reads messages until the subscription fails.
func (c *Consumer) subscribe(ctx context.Context) error {
	pubsub := c.client.Subscribe(ctx, c.channel)

	defer func() {
		_ = pubsub.Close()
	}()

	// Subscribe does not wait for the Redis confirmation.
	if _, err := pubsub.Receive(ctx); err != nil {
		return fmt.Errorf("subscribe to redis channel %q: %w", c.channel, err)
	}

	logrus.WithField(channelField, c.channel).Info("subscribed to redis channel")

	messages := pubsub.Channel()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-messages:
			if !ok {
				return ErrSubscriptionClosed
			}

			c.handle(msg.Payload)
		}
	}
}

// handle decodes a message and passes the event to the event service.
func (c *Consumer) handle(payload string) {
	event, err := decodeEvent(payload)
	if err != nil {
		logrus.WithError(err).WithFields(logrus.Fields{
			channelField:   c.channel,
			"message_size": len(payload),
		}).Error("failed to decode redis event")

		return
	}

	if err := c.eventService.HandleEvent(event); err != nil {
		logrus.WithError(err).WithFields(logrus.Fields{
			channelField: c.channel,
			"user_id":    event.UserID,
			"chat_id":    event.ChatID,
		}).Error("failed to handle redis event")
	}
}

// decodeEvent converts a raw Redis payload into a domain event.
func decodeEvent(payload string) (domain.LLMEvent, error) {
	var dto event
	if err := json.Unmarshal([]byte(payload), &dto); err != nil {
		return domain.LLMEvent{}, fmt.Errorf("decode event JSON: %w", err)
	}

	if dto.UserID == "" {
		return domain.LLMEvent{}, ErrMissingEventUserID
	}

	userID, err := uuid.Parse(dto.UserID)
	if err != nil {
		return domain.LLMEvent{}, fmt.Errorf("parse user_id: %w", err)
	}

	if dto.ChatID == "" {
		return domain.LLMEvent{}, ErrMissingEventChatID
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
