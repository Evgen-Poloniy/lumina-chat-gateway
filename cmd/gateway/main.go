// Package main is the entry point of the Lumina Gateway service.
package main

import (
	"context"
	"errors"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/sirupsen/logrus"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/logs"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/repository/kafka"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/repository/postgres"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/repository/redis"
	http_server "github.com/Evgen-Poloniy/lumina-chat-gateway/internal/server/http"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/service/event"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/service/llm"
	http_router "github.com/Evgen-Poloniy/lumina-chat-gateway/internal/transport/http"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/transport/http/common"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/transport/http/middleware"
	v1 "github.com/Evgen-Poloniy/lumina-chat-gateway/internal/transport/http/v1"
	ws_v1 "github.com/Evgen-Poloniy/lumina-chat-gateway/internal/transport/ws/v1"
)

// @title Lumina Chat Gateway API
// @version 1.0
// @description API for creating and managing chats with an LLM, sending prompts, and reading message history.
// @description
// @description All /api/v1 endpoints require a Bearer JWT in the Authorization header. Users can access only their own chats.
// @description
// @description A chat has a name, a model, and an effort level. Creating a chat or sending a message takes a prompt, a model, and an optional effort. Effort selects the generation budget: low, medium (default), or high. Raw sampling parameters such as temperature or top_p are not accepted.
// @description
// @description List endpoints accept an optional limit (1..100; when omitted, all items are returned) and a 1-based page (default 1).
// @description
// @description Errors are returned as {"code": "...", "message": "..."} with the matching HTTP status.
// @description
// @description Real-time LLM events are delivered over WebSocket at /api/v1/ws: connect, send {"token": "<JWT>"} as the first message, then receive event objects.
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer <token>" to authenticate.
func main() {
	cfg, err := config.LoadConfig(config.DefaultConfigPath)
	if err != nil {
		logrus.Fatalf("error when loading config: %v", err)
	}

	logs.SetupLogger(
		logs.WithFormat(cfg.Logger.Format),
		logs.WithLevel(cfg.Logger.Level),
	)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := postgres.NewPostgreSQL(
		ctx,
		cfg.Postgres.DSN(),
		postgres.WithMaxOpenConns(cfg.Postgres.MaxOpenConns),
		postgres.WithMaxIdleConns(cfg.Postgres.MaxIdleConns),
		postgres.WithConnMaxLifetime(cfg.Postgres.ConnMaxLifetime),
		postgres.WithConnMaxIdleLifetime(cfg.Postgres.ConnMaxIdleLifetime),
	)
	if err != nil {
		logrus.Fatalf("error when connecting to postgres: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			logrus.Fatalf("error when closing connecting to postgres: %v", err)
		}
	}()

	kafkaClient, err := kafka.NewClient(
		&cfg.Kafka,
		kafka.WithSecurityProtocol(cfg.Kafka.SecurityProtocol),
		kafka.WithSASLMechanism(cfg.Kafka.SASLMechanism),
		kafka.WithSASLUsername(cfg.Kafka.SASLUsername),
		kafka.WithSASLPassword(cfg.Kafka.SASLPassword),
	)
	if err != nil {
		logrus.Fatalf("error when creating kafka client: %v", err)
	}
	defer func() {
		if err := kafkaClient.Close(); err != nil {
			logrus.Errorf("error when closing kafka client: %v", err)
		}
	}()

	redisClient, err := redis.NewClient(
		ctx,
		&cfg.Redis,
		redis.WithAddr(cfg.Redis.Host, cfg.Redis.Port),
		redis.WithPassword(cfg.Redis.Password),
		redis.WithDB(cfg.Redis.DB),
		redis.WithDialTimeout(cfg.Redis.DialTimeout),
		redis.WithReadTimeout(cfg.Redis.ReadTimeout),
		redis.WithWriteTimeout(cfg.Redis.WriteTimeout),
	)
	if err != nil {
		logrus.Fatalf("error when creating redis client: %v", err)
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			logrus.Errorf("error when closing redis client: %v", err)
		}
	}()

	chatRepository := postgres.NewPostgresRepository(db)
	kafkaRepository := kafka.NewKafkaRepository(kafkaClient)
	subscriber := redis.NewSubscriber(redisClient, cfg.Redis.Channel)

	llmService := llm.NewLLMService(chatRepository, kafkaRepository, &cfg.LLM)
	eventService := event.NewEventService(ctx, subscriber)
	wsHub := ws_v1.NewHub()

	go func() {
		if err := eventService.Run(ctx, wsHub); err != nil {
			logrus.Errorf("event service stopped: %v", err)

			stop()
		}
	}()

	jwks, err := middleware.InitKeyfunc(&cfg.Auth)
	if err != nil {
		logrus.Fatalf("error when creating JWKS keyfunc: %v", err)
	}

	router := http_router.NewRouter(
		common.NewHandler(),
		v1.NewHandler(&cfg.CORS, &cfg.Auth, jwks, llmService),
		ws_v1.NewHandler(wsHub, &cfg.WS, &cfg.CORS, &cfg.Auth, jwks),
	)

	server := http_server.NewServer(
		router,
		http_server.WithHost(cfg.Server.Host),
		http_server.WithPort(cfg.Server.Port),
		http_server.WithReadTimeout(cfg.Server.ReadTimeout),
		http_server.WithReadHeaderTimeout(cfg.Server.ReadHeaderTimeout),
		http_server.WithWriteTimeout(cfg.Server.WriteTimeout),
		http_server.WithIdleTimeout(cfg.Server.IdleTimeout),
		http_server.WithMaxHeaderBytes(cfg.Server.MaxHeaderBytes),
		http_server.WithTLS(cfg.Server.TLSCertFile, cfg.Server.TLSKeyFile),
	)

	go func() {
		logrus.Infof("server is running on %s:%d", cfg.Server.Host, cfg.Server.Port)
		if err := server.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logrus.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()

	// Graceful shutdown.
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		cfg.Server.TimeForGracefulShutdown,
	)
	defer cancel()

	wsHub.Close()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logrus.Errorf("error when shutting down http server: %v", err)
	}

	logrus.Info("http server stopped")
}
