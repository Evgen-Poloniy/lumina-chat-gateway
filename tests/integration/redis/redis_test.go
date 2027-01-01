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
	goredis "github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	redistest "github.com/testcontainers/testcontainers-go/modules/redis"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
	redisrepo "github.com/Evgen-Poloniy/lumina-chat-gateway/internal/transport/redis"
)

var testRedisConfig *config.RedisConfig

// handlerFunc adapts a function to the Redis event handler interface.
type handlerFunc func(event domain.LLMEvent) error

func (f handlerFunc) HandleEvent(event domain.LLMEvent) error {
	return f(event)
}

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

	testRedisConfig = &config.RedisConfig{
		Host:           host,
		Port:           port,
		DialTimeout:    5 * time.Second,
		ReadTimeout:    3 * time.Second,
		WriteTimeout:   3 * time.Second,
		ReconnectDelay: time.Second,
	}

	code := m.Run()

	terminate(ctx, container)

	os.Exit(code)
}

func terminate(ctx context.Context, container testcontainers.Container) {
	if err := container.Terminate(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "terminate redis container: %v\n", err)
	}
}

func TestTransportReceivesEvent(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	cfg := *testRedisConfig
	cfg.Channel = "events-test-" + uuid.NewString()

	events := make(chan domain.LLMEvent, 1)

	redisConsumer, err := redisrepo.NewConsumer(ctx, &cfg, handlerFunc(func(event domain.LLMEvent) error {
		events <- event

		return nil
	}))
	if err != nil {
		t.Fatalf("create redis transport: %v", err)
	}

	runDone := make(chan struct{})

	go func() {
		defer close(runDone)

		_ = redisConsumer.Run(ctx)
	}()

	defer func() {
		cancel()
		<-runDone

		_ = redisConsumer.Close()
	}()

	publisher := goredis.NewClient(&goredis.Options{Addr: cfg.Addr()})

	defer func() {
		_ = publisher.Close()
	}()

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
		if err := publisher.Publish(ctx, cfg.Channel, payload).Err(); err != nil {
			t.Fatalf("publish event: %v", err)
		}

		select {
		case event := <-events:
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
