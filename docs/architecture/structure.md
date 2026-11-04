# Project structure

Posable architecture example

```
lumina-chat-gateway/
├── configs/                        # configuration files
├── cmd/
│   └── gateway/
│       └── main.go                 # entry point, DI wiring
├── internal/
│   ├── config/                     # configuration loading (env, yaml)
│   ├── domain/                     # entities and business rules (no dependencies)
│   │   ├── prompt.go               # Prompt
│   │   └── event.go                # LLMEvent / RequestEvent / ResponseEvent
│   ├── server/                     # servers
│   │   ├── http/
│   │   │   └── server.go
│   │   └── grpc/
│   │       └── server.go
│   ├── service/                    # orchestration business logic
│   │   ├── service_1
│   │   └── service_2
│   ├── transport/                  # edge adapters (driving)
│   │   ├── http/                   # HTTP: POST prompt, session management
│   │   │   └── v1/                 # API versioning
│   │   │       └── handler.go   
│   │   └── ws/                     # WebSocket server, client hub
│   │       ├── hub.go              # active connections registry
│   │       └── client.go
│   └── repository/                 # repository
│       ├── kafka/                  # Kafka broker repository
│       ├── redis/                  # Cache/pub-sub Redis repository
│       ├── postgres/               # Postgres database repository
│       └── others_repositories/
├── pkg/                            # reusable packages (if needed)
├── docs/                           # documentation for agents
│   └── api/                        # Swagger documentation
├── migrations                      # Database migrations  
├── go.mod
└── go.sum
```
