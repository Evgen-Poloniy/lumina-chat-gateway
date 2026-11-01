# lumina-chat-gateway

Lumina Gateway is a realtime, event-driven Go service that sits between
end-users and an LLM backend. It accepts prompts over REST and WebSocket,
publishes them to Kafka, and relays LLM response events from Redis Pub/Sub back
to connected clients over WebSocket.

## How it works

1. Client connects to the server by WebSocket.
2. Client sends a prompt via the `POST` REST endpoint.
3. Gateway publishes a **request event** to the Kafka topic `llm.requests`.
4. An external LLM worker consumes the event and publishes **response events**
   to the Redis channel `events:user:<userID>`.
5. Gateway subscribes to that channel, decodes each event, and pushes it to the
   client over WebSocket.

## Architecture

- [Project structure](docs/architecture/structure.md)
- [Dependencies](docs/architecture/dependencies.md)
- [Request lifecycle](docs/architecture/request_lifecycle.md)

## Tech stack

- Go
- Gin for the HTTP API
- WebSocket for streaming
- PostgreSQL via sqlx
- Redis via go-redis
- Apache Kafka via confluent-kafka-go

## Documentation

- [Code style](docs/code_style.md)
- [Agent guide](AGENTS.md)
