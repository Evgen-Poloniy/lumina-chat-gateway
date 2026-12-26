# Project structure

```
lumina-chat-gateway/
├── configs/                        # configuration files
├── cmd/
│   └── gateway/
│       └── main.go                 # entry point, DI wiring
├── internal/
│   ├── config/                     # configuration loading (env, yaml)
│   ├── domain/                     # entities and business rules (no dependencies)
│   │   ├── chat.go                 # chat and message entities
│   │   ├── prompt.go               # PromptMessage and effort levels
│   │   ├── event.go                # LLMEvent
│   │   ├── error.go                # domain errors
│   │   └── error_code.go           # application error codes
│   ├── server/
│   │   └── http/
│   │       └── server.go           # HTTP server and graceful shutdown
│   ├── service/                    # orchestration business logic
│   │   ├── event/                  # LLM event forwarding
│   │   └── llm/                    # chat and message operations
│   ├── transport/                  # edge adapters (driving)
│   │   ├── http/
│   │   │   ├── common/             # health endpoints
│   │   │   ├── middleware/         # auth, CORS, logging, error handling
│   │   │   ├── v1/                 # versioned REST API
│   │   │   └── router.go           # router assembly
│   │   └── ws/
│   │       └── v1/                 # WebSocket handler and client hub
│   └── repository/                 # repository (driven adapters)
│       ├── kafka/                  # Kafka request-event producer
│       ├── postgres/               # PostgreSQL chat and message repository
│       └── redis/                  # Redis Pub/Sub event subscriber
├── docs/                           # documentation
│   └── architecture/
├── migrations/                     # database migrations
├── go.mod
└── go.sum
```
