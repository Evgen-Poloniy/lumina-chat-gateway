// Package kafka provides a Kafka-backed event repository.
package kafka

import (
	"fmt"

	"github.com/segmentio/kafka-go"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
)

// Client is a Kafka client that writes messages to one topic.
type Client struct {
	writer    *kafka.Writer
	transport *kafka.Transport
}

// NewClient creates a Kafka client.
// The options override the security settings taken from the application configuration.
func NewClient(cfg *config.KafkaConfig, opts ...Option) (*Client, error) {
	transport, err := newTransport(cfg, opts...)
	if err != nil {
		return nil, err
	}

	return &Client{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(cfg.Brokers...),
			Topic:        cfg.Topic,
			Balancer:     &kafka.Hash{},
			RequiredAcks: kafka.RequireAll,
			MaxAttempts:  cfg.MaxAttempts,
			BatchSize:    cfg.BatchSize,
			BatchTimeout: cfg.BatchTimeout,
			WriteTimeout: cfg.WriteTimeout,
			Async:        false,
			Transport:    transport,
		},
		transport: transport,
	}, nil
}

// Close flushes pending messages and closes the client.
func (c *Client) Close() error {
	err := c.writer.Close()

	c.transport.CloseIdleConnections()

	if err != nil {
		return fmt.Errorf("close kafka writer: %w", err)
	}

	return nil
}

// KafkaRepository publishes events to Kafka.
type KafkaRepository struct {
	client *Client
}

// NewKafkaRepository creates a Kafka repository over the client.
func NewKafkaRepository(client *Client) *KafkaRepository {
	return &KafkaRepository{client: client}
}
