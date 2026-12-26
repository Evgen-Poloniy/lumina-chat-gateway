//go:build integration

package kafka_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	kafkago "github.com/segmentio/kafka-go"
	"github.com/testcontainers/testcontainers-go"
	kafkatest "github.com/testcontainers/testcontainers-go/modules/kafka"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
	kafkarepo "github.com/Evgen-Poloniy/lumina-chat-gateway/internal/repository/kafka"
)

var testBrokers []string

func TestMain(m *testing.M) {
	ctx := context.Background()

	container, err := kafkatest.Run(
		ctx,
		"confluentinc/confluent-local:7.5.0",
		kafkatest.WithClusterID("test-cluster"),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "start kafka container: %v\n", err)

		os.Exit(1)
	}

	testBrokers, err = container.Brokers(ctx)
	if err != nil {
		terminate(ctx, container)
		fmt.Fprintf(os.Stderr, "get kafka brokers: %v\n", err)

		os.Exit(1)
	}

	code := m.Run()

	terminate(ctx, container)

	os.Exit(code)
}

func terminate(ctx context.Context, container testcontainers.Container) {
	if err := container.Terminate(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "terminate kafka container: %v\n", err)
	}
}

// createTopic creates a single-partition topic.
func createTopic(t *testing.T, ctx context.Context, topic string) {
	t.Helper()

	dialer := &kafkago.Dialer{Timeout: 10 * time.Second}

	conn, err := dialer.DialContext(ctx, "tcp", testBrokers[0])
	if err != nil {
		t.Fatalf("dial kafka: %v", err)
	}

	defer func() {
		_ = conn.Close()
	}()

	controller, err := conn.Controller()
	if err != nil {
		t.Fatalf("get kafka controller: %v", err)
	}

	controllerConn, err := dialer.DialContext(
		ctx,
		"tcp",
		net.JoinHostPort(controller.Host, strconv.Itoa(controller.Port)),
	)
	if err != nil {
		t.Fatalf("dial kafka controller: %v", err)
	}

	defer func() {
		_ = controllerConn.Close()
	}()

	if err := controllerConn.CreateTopics(kafkago.TopicConfig{
		Topic:             topic,
		NumPartitions:     1,
		ReplicationFactor: 1,
	}); err != nil {
		t.Fatalf("create topic: %v", err)
	}
}

func TestPublishRequest(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	topic := "requests-" + uuid.NewString()
	createTopic(t, ctx, topic)

	client, err := kafkarepo.NewClient(&config.KafkaConfig{
		Brokers:      testBrokers,
		Topic:        topic,
		ClientID:     "integration-test",
		MaxAttempts:  3,
		BatchSize:    1,
		BatchTimeout: 10 * time.Millisecond,
		WriteTimeout: 10 * time.Second,
	})
	if err != nil {
		t.Fatalf("create kafka client: %v", err)
	}

	defer func() {
		_ = client.Close()
	}()

	repo := kafkarepo.NewKafkaRepository(client)

	message := domain.PromptMessage{
		UserID: uuid.New(),
		ChatID: uuid.New(),
		Prompt: "hello",
		Model:  "test-model",
		Effort: domain.EffortHigh,
	}

	if err := repo.PublishRequest(ctx, message); err != nil {
		t.Fatalf("publish request: %v", err)
	}

	reader := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:     testBrokers,
		Topic:       topic,
		Partition:   0,
		MinBytes:    1,
		MaxBytes:    10e6,
		StartOffset: kafkago.FirstOffset,
	})

	defer func() {
		_ = reader.Close()
	}()

	readCtx, readCancel := context.WithTimeout(ctx, 10*time.Second)
	defer readCancel()

	got, err := reader.ReadMessage(readCtx)
	if err != nil {
		t.Fatalf("read message: %v", err)
	}

	if string(got.Key) != message.ChatID.String() {
		t.Errorf("got key %q, want %q", got.Key, message.ChatID)
	}

	var event struct {
		UserID uuid.UUID `json:"user_id"`
		ChatID uuid.UUID `json:"chat_id"`
		Prompt string    `json:"prompt"`
		Model  string    `json:"model"`
		Effort string    `json:"effort"`
	}
	if err := json.Unmarshal(got.Value, &event); err != nil {
		t.Fatalf("decode event: %v", err)
	}

	if event.UserID != message.UserID || event.ChatID != message.ChatID {
		t.Errorf("got event ids %v/%v, want %v/%v", event.UserID, event.ChatID, message.UserID, message.ChatID)
	}

	if event.Prompt != message.Prompt || event.Model != message.Model || event.Effort != message.Effort {
		t.Errorf("got event %+v, want %+v", event, message)
	}
}
