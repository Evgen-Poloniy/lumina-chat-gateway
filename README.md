# lumina-chat-gateway

Lumina Gateway is a realtime, event-driven Go service that sits between
end-users and an LLM backend. The target architecture accepts prompts over REST
and WebSocket, publishes them to Kafka, and relays LLM response events from
Redis Pub/Sub back to connected clients.

Currently implemented: the HTTP server, common health endpoints, CORS and
security middleware, the v1 REST endpoint for creating chats, and a PostgreSQL
chat repository. Kafka, WebSocket, and Redis adapters are in progress.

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

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=lumina
SSL_MODE=disable
```

3. Apply the database migrations, for example:

```bash
PGPASSWORD=postgres psql -h localhost -U postgres -d lumina \
  -f migrations/000001_create_chats.up.sql
```

4. Run the service:

```bash
make run
```

Configuration is read from `configs/config.yml` and can be overridden with
environment variables. The server serves HTTPS when `server.tls_cert_file` and
`server.tls_key_file` are set; use `curl -k` for the local self-signed
certificate.

## Configuration

| Section    | Description                                                     |
|------------|-----------------------------------------------------------------|
| `server`   | Host, port, timeouts, limits, TLS certificate and key files     |
| `logger`   | Log level and format (`json` or `text`)                         |
| `ws`       | WebSocket timeouts, buffer sizes, and max incoming message size |
| `cors`     | Allowed origins, methods, headers, credentials, and max age     |
| `llm`      | `chat_name_max_length` — chat name limit in runes (default 30)  |
| `postgres` | Connection pool settings (max open/idle connections, lifetimes) |
| `redis`    | Redis Pub/Sub connection and event channel                      |
| `kafka`    | Brokers, topic, client ID, producer timeouts, and TLS/SASL security |

Required environment variables: `API_HOST`, `API_PORT`, `API_KEY`,
`DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `SSL_MODE`.
`CHAT_NAME_MAX_LENGTH` can override the chat name limit.

Redis settings can be overridden with `REDIS_HOST`, `REDIS_PORT`,
`REDIS_PASSWORD`, `REDIS_DB`, `REDIS_EVENT_CHANNEL`, `REDIS_DIAL_TIMEOUT`,
`REDIS_READ_TIMEOUT` and `REDIS_WRITE_TIMEOUT`.

PostgreSQL pool settings can be overridden with `DB_MAX_OPEN_CONNS`,
`DB_MAX_IDLE_CONNS`, `DB_CONN_MAX_LIFETIME` and `DB_CONN_MAX_IDLE_LIFETIME`.

Kafka producer settings can be overridden with `KAFKA_BOOTSTRAP_SERVERS`,
`KAFKA_REQUEST_TOPIC`, `KAFKA_CLIENT_ID`, `KAFKA_MAX_ATTEMPTS`,
`KAFKA_BATCH_SIZE`, `KAFKA_BATCH_TIMEOUT` and `KAFKA_WRITE_TIMEOUT`.

Kafka security is configured with `KAFKA_SECURITY_PROTOCOL` (`PLAINTEXT`, `SSL`,
`SASL_PLAINTEXT` or `SASL_SSL`) and, for SASL protocols, `KAFKA_SASL_MECHANISM`
(`PLAIN`, `SCRAM-SHA-256` or `SCRAM-SHA-512`) plus `KAFKA_USER` and
`KAFKA_PASSWORD`.

## Endpoints

| Method | Path                   | Description        |
|--------|------------------------|--------------------|
| GET    | `/healthz`             | Liveness probe     |
| GET    | `/readyz`              | Readiness probe    |
| POST   | `/api/v1/chat/create`  | Create a chat      |

### Create chat

```http
POST /api/v1/chat/create
Content-Type: application/json

{
  "user_id": "b6f6c2f0-6f6f-4f6f-8f6f-6f6f6f6f6f6f",
  "prompt": "Explain Go interfaces",
  "model": "gpt-4o"
}
```

```http
201 Created

{
  "chat_id": "3d0f5c1e-7a2b-4c8d-9e1f-2a3b4c5d6e7f",
  "user_id": "b6f6c2f0-6f6f-4f6f-8f6f-6f6f6f6f6f6f",
  "chat_name": "Explain Go interfaces",
  "model": "gpt-4o"
}
```

The chat name is generated from the prompt and truncated to
`llm.chat_name_max_length` runes.

## How it works

Target request lifecycle:

1. Client connects to the server by WebSocket.
2. Client sends a prompt via the `POST` REST endpoint.
3. Gateway publishes a **request event** to the Kafka topic `llm.requests`.
4. An external LLM worker consumes the event and publishes **response events**
   to the single Redis Pub/Sub channel `events:llm` (configurable via
   `redis.channel` / `REDIS_EVENT_CHANNEL`).
5. Every gateway instance subscribes to that shared channel, decodes each flat
   JSON event, routes it by `user_id`, and pushes it to that user's WebSocket
   connection. Events for users without an active connection are silently
   dropped.

## Architecture

- [Project structure](docs/architecture/structure.md)
- [Dependencies](docs/architecture/dependencies.md)
- [Request lifecycle](docs/architecture/request_lifecycle.md)

## Tech stack

- Go
- Gin for the HTTP API
- PostgreSQL via sqlx
- WebSocket for streaming (in progress)
- Redis via go-redis (in progress)
- Apache Kafka via confluent-kafka-go (in progress)
