# lumina-chat-gateway

Lumina Gateway is a realtime, event-driven Go service that sits between
end-users and an LLM backend. It accepts prompts over REST and WebSocket,
publishes them to Kafka, and relays LLM response events from Redis Pub/Sub back
to connected clients over WebSocket.

## Quick start

1. Generate local self-signed certificates:

```bash
make certs
```

2. Create a `.env` file in the repository root (it is ignored by git):

```dotenv
API_HOST=localhost
API_PORT=8080
API_KEY=dev-api-key
```

3. Run the service:

```bash
make run
```

Configuration is read from `configs/config.yml` and can be overridden with
environment variables. The server serves HTTPS with the certificates specified
by `server.tls_cert_file` / `server.tls_key_file`; use `curl -k` for the local
self-signed certificate.

## Endpoints

| Method | Path        | Description                     |
|--------|-------------|---------------------------------|
| GET    | `/healthz`  | Liveness probe (non-versioned)  |
| GET    | `/readyz`   | Readiness probe (non-versioned) |

Versioned business routes will live under `/api/v1`.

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
