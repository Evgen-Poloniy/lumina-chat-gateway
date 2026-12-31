# Dependencies

- **Language**: Go 1.27.5.
- **HTTP router**: Gin.
- **WebSocket**: gorilla/websocket.
- **Database**: PostgreSQL via sqlx.
- **Pub/Sub**: Redis (official go-redis client).
- **Message Queue**: Apache Kafka (segmentio/kafka-go, high-level `kafka.Writer`).
- **Authentication**: JWT validation against JWKS (golang-jwt, MicahParks/keyfunc).
- **LLM backend**: llama.cpp server (`llama-server`); an external worker bridges
  it with Kafka and Redis.
- **Configuration**: cleanenv (reading from env vars + YAML).
- **Migration**: migrate.
- **Logging**: logrus.
- **Testing**:
  - **Framework**: standard library `testing` (table-driven tests).
  - **HTTP handlers**: standard library `net/http/httptest`.
  - **Mocks**: uber-go/mock (`gomock` + `mockgen`, generated via `go generate`).
  - **Database unit tests**: DATA-DOG/go-sqlmock.
  - **Integration tests**: testcontainers-go (PostgreSQL, Kafka and Redis).
