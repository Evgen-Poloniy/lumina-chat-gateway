//go:build integration

package redis_test

import (
	"context"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	redistest "github.com/testcontainers/testcontainers-go/modules/redis"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	redisrepo "github.com/Evgen-Poloniy/lumina-chat-gateway/internal/repository/redis"
)

var testClient *redis.Client

func TestMain(m *testing.M) {
	ctx := context.Background()

	container, err := redistest.Run(ctx, "redis:7-alpine")
	if err != nil {
		fmt.Fprintf(os.Stderr, "start redis container: %v\n", err)

		os.Exit(1)
	}

	endpoint, err := container.Endpoint(ctx, "")
	if err != nil {
		terminate(ctx, container)
		fmt.Fprintf(os.Stderr, "get redis endpoint: %v\n", err)

		os.Exit(1)
	}

	host, port, err := net.SplitHostPort(endpoint)
	if err != nil {
		terminate(ctx, container)
		fmt.Fprintf(os.Stderr, "parse redis endpoint: %v\n", err)

		os.Exit(1)
	}

	testClient, err = redisrepo.NewClient(ctx, &config.RedisConfig{
		Host:         host,
		Port:         port,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})
	if err != nil {
		terminate(ctx, container)
		fmt.Fprintf(os.Stderr, "connect to redis: %v\n", err)

		os.Exit(1)
	}

	code := m.Run()

	_ = testClient.Close()
	terminate(ctx, container)

	os.Exit(code)
}

func terminate(ctx context.Context, container testcontainers.Container) {
	if err := container.Terminate(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "terminate redis container: %v\n", err)
	}
}

func TestSubscriberReceivesEvent(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	channel := "events-test-" + uuid.NewString()

	subscriber := redisrepo.NewSubscriber(testClient, channel)
	events := subscriber.Subscribe(ctx)

	userID := uuid.New()
	chatID := uuid.New()

	payload := fmt.Sprintf(
		`{"user_id":%q,"chat_id":%q,"token":"hello"}`,
		userID.String(),
		chatID.String(),
	)

	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		if err := testClient.Publish(ctx, channel, payload).Err(); err != nil {
			t.Fatalf("publish event: %v", err)
		}

		select {
		case event, ok := <-events:
			if !ok {
				t.Fatal("subscription channel closed")
			}

			if event.UserID != userID || event.ChatID != chatID || event.Token != "hello" {
				t.Errorf("got event %+v, want user %v, chat %v, token %q", event, userID, chatID, "hello")
			}

			return
		case <-ticker.C:
			// The subscription may not be established yet; publish again.
		case <-ctx.Done():
			t.Fatal("event was not received")
		}
	}
}
