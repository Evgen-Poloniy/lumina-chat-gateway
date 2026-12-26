# lumina-chat-gateway

Lumina Gateway is a realtime, event-driven Go service that sits between
end-users and an LLM backend — a llama.cpp server (`llama-server`). It accepts
prompts over REST, publishes them to Kafka, and relays LLM response events from
Redis Pub/Sub back to connected clients over WebSocket.

Implemented adapters: REST API for chats and messages, WebSocket streaming,
Kafka producer, Redis Pub/Sub subscriber, and a PostgreSQL repository for chats
and messages.

## Quick start

1. Generate local self-signed certificates:

```bash
make certs
```

2. Create a `.env` file in the repository root (it is ignored by git):

```dotenv
API_HOST=localhost
API_PORT=8080
IDP_API_KEY=dev-api-key

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=lumina
SSL_MODE=disable

REDIS_HOST=localhost
REDIS_PORT=6379
KAFKA_BOOTSTRAP_SERVERS=localhost:9092
```

3. Apply the database migrations:

```bash
for file in migrations/*.up.sql; do
  PGPASSWORD=postgres psql -h localhost -U postgres -d lumina -f "$file"
done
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
| `ws`       | WebSocket auth/write timeouts, ping interval, pong timeout, buffer sizes, and max incoming message size |
| `cors`     | Allowed origins, methods, headers, credentials, and max age     |
| `auth`     | JWKS URL, allowed signing algorithms, and JWKS refresh intervals |
| `llm`      | `chat_name_max_length` — chat name limit in runes (default 30)  |
| `postgres` | Connection pool settings (max open/idle connections, lifetimes) |
| `redis`    | Redis Pub/Sub connection and event channel                      |
| `kafka`    | Brokers, topic, client ID, producer timeouts, and TLS/SASL security |

Required environment variables: `API_HOST`, `API_PORT`, `IDP_API_KEY`,
`DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `SSL_MODE`,
`REDIS_HOST`, `REDIS_PORT`, `KAFKA_BOOTSTRAP_SERVERS`. `CHAT_NAME_MAX_LENGTH`
can override the chat name limit.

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

| Method | Path                       | Description        |
|--------|----------------------------|--------------------|
| GET    | `/healthz`                 | Liveness probe     |
| GET    | `/readyz`                  | Readiness probe    |
| GET    | `/api/v1/chats`            | List the user's chats |
| POST   | `/api/v1/chat`             | Create a chat and send the first prompt |
| PATCH  | `/api/v1/chat/{id}`        | Update a chat      |
| DELETE | `/api/v1/chat/{id}`        | Delete a chat      |
| POST   | `/api/v1/chat/{id}/messages` | Send a message   |
| GET    | `/api/v1/chat/{id}/messages` | Get chat messages |
| GET    | `/api/v1/ws`               | WebSocket streaming |
| GET    | `/swagger.json`            | OpenAPI specification |
| GET    | `/docs`                    | Swagger UI (redirect) |

All `/api/v1` REST endpoints require `Authorization: Bearer <JWT>`; the user ID
is taken from the token subject. Health endpoints are public.

### Get chats

```http
GET /api/v1/chats?limit=20&page=1
```

`limit` is optional (1..100); when it is omitted, all chats of the current user
are returned. `page` is 1-based and defaults to 1. Chats are ordered from newest
to oldest.

```http
200 OK

{
  "chats": [
    {
      "chat_id": "3d0f5c1e-7a2b-4c8d-9e1f-2a3b4c5d6e7f",
      "user_id": "b6f6c2f0-6f6f-4f6f-8f6f-6f6f6f6f6f6f",
      "chat_name": "Explain Go interfaces",
      "model": "model-name",
      "effort": "medium"
    }
  ]
}
```

### Create chat

```http
POST /api/v1/chat
Content-Type: application/json

{
  "prompt": "Explain Go interfaces",
  "model": "model-name",
  "effort": "medium"
}
```

```http
201 Created

{
  "chat_id": "3d0f5c1e-7a2b-4c8d-9e1f-2a3b4c5d6e7f",
  "user_id": "b6f6c2f0-6f6f-4f6f-8f6f-6f6f6f6f6f6f",
  "chat_name": "Explain Go interfaces",
  "model": "model-name",
  "effort": "medium"
}
```

The chat name is generated from the prompt and truncated to
`llm.chat_name_max_length` runes.

`model` selects the model for the prompt, and `effort` is an optional generation
budget:

| Effort   | Description                              |
|----------|------------------------------------------|
| `low`    | Minimal budget, fastest response         |
| `medium` | Balanced budget (default)                |
| `high`   | Larger budget, most thorough response    |

The gateway does not accept sampling parameters. It forwards `effort` to the LLM
worker, which maps it to the concrete model parameters. Mode presets
(`fast`/`medium`/`hard`) and a separate thinking mode are not supported: the
model has no such switches.

Creating a chat also publishes the first prompt with the selected `model` and
`effort`. If publishing fails, the chat is removed and an error is returned.

### Update chat

```http
PATCH /api/v1/chat/{chat_id}
Content-Type: application/json

{
  "name": "New chat name",
  "model": "model-name",
  "effort": "high"
}
```

```http
200 OK

{
  "chat_id": "3d0f5c1e-7a2b-4c8d-9e1f-2a3b4c5d6e7f",
  "user_id": "b6f6c2f0-6f6f-4f6f-8f6f-6f6f6f6f6f6f",
  "chat_name": "New chat name",
  "model": "model-name",
  "effort": "high"
}
```

The chat stores its current `model` and `effort`, so they can be shown when the
chat is loaded. All three fields are required.

### Send message

```http
POST /api/v1/chat/{chat_id}/messages
Content-Type: application/json

{
  "prompt": "Explain Go interfaces",
  "model": "model-name",
  "effort": "medium"
}
```

```http
202 Accepted
```

`prompt` and `model` are required. `effort` is optional and defaults to
`medium`; allowed values are `low`, `medium` and `high`.

### Get chat messages

```http
GET /api/v1/chat/{chat_id}/messages?limit=50&page=1
```

`limit` is optional (1..100); when it is omitted, all messages of the chat are
returned and `page` has no effect. `page` is 1-based (default 1). Response:

```http
200 OK

{
  "chat_id": "3d0f5c1e-7a2b-4c8d-9e1f-2a3b4c5d6e7f",
  "messages": [
    {
      "id": "019a1b2c-3d4e-7f62-8a9b-0c1d2e3f4a5d",
      "content": "Explain Go interfaces",
      "created_at": "2026-11-21T12:00:00Z"
    }
  ]
}
```

Messages are ordered by ID; each message stores its `model` and `effort`, which
are not returned by this endpoint.

### WebSocket

```http
GET /api/v1/ws
```

After the upgrade, the client sends the access token as the first message:

```json
{ "token": "<JWT>" }
```

The server authenticates the token, registers the connection, and pushes LLM
events (`user_id`, `chat_id`, `token`) to every connection of that user.
Clients that do not keep up with the event stream are disconnected.

The server sends ping frames every `ws.ping_interval` and expects a pong within
`ws.pong_timeout`; otherwise the connection is closed. When the access token
expires, the server closes the connection with code `4401` and reason
`access token expired`; the client should reconnect with a fresh token.

### API documentation

- `GET /docs` — Swagger UI (redirects to `/swagger/index.html`);
- `GET /swagger.json` — generated OpenAPI specification.

The docs are generated from handler annotations with `make swag-init` and
committed under `docs/api`.

## How it works

Target request lifecycle:

1. Client connects to the server by WebSocket.
2. Client creates a chat with the first prompt, model, and effort, or sends a
   message to an existing chat via the `POST` REST endpoint.
3. Gateway stores the chat and publishes a **request event** to the Kafka topic
   `llm.requests`.
4. An external LLM worker consumes the event, forwards the prompt to the
   llama.cpp server (`llama-server`), and publishes **response events** to the
   single Redis Pub/Sub channel `events:llm` (configurable via
   `redis.channel` / `REDIS_EVENT_CHANNEL`).
5. Every gateway instance subscribes to that shared channel, decodes each flat
   JSON event, routes it by `user_id`, and pushes it to that user's WebSocket
   connection. Events for users without an active connection are silently
   dropped.

## Docker

Build the image:

```bash
docker build -t lumina-chat-gateway .
```

Run it (with the local `.env` and TLS certificates):

```bash
docker run --rm -p 8080:8080 \
  --env-file .env \
  -v "$PWD/configs/config.yml:/app/configs/config.yml:ro" \
  -v "$PWD/certs:/app/certs:ro" \
  lumina-chat-gateway
```

`configs/config.yml` is baked into the image as a default; mount your own file to
override it per environment. TLS certificates are not included in the image
(`certs/` is git-ignored) — mount them or disable TLS in the mounted config when
TLS is terminated by an external balancer. Run `make certs` to generate local
self-signed certificates.

## Architecture

- [Project structure](docs/architecture/structure.md)
- [Dependencies](docs/architecture/dependencies.md)
- [Request lifecycle](docs/architecture/request_lifecycle.md)

## Tech stack

- Go 1.27.5
- Gin for the HTTP API
- PostgreSQL via sqlx
- WebSocket via gorilla/websocket
- Redis via go-redis for Pub/Sub
- Apache Kafka via segmentio/kafka-go
