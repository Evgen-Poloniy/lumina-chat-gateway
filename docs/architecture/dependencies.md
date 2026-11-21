# Dependencies

- **Language**: Go 1.27.1.
- **HTTP router**: Gin.
- **Database**: PostgreSQL via sqlx.
- **Cache**: Redis (official go-redis client).
- **Message Queue**: Apache Kafka (segmentio/kafka-go, high-level `kafka.Writer`).
- **Configuration**: cleanenv (reading from env vars + YAML).
- **Migration**: migrate.
- **Logging**: logrus.
- **Testing**:
  - **Framework**: standard library `testing` (table-driven tests).
  - **HTTP handlers**: standard library `net/http/httptest`.
  - **Mocks**: uber-go/mock (`gomock` + `mockgen`, generated via `go generate`).
  - **Database unit tests**: DATA-DOG/go-sqlmock.
  - **Integration tests**: testcontainers-go (PostgreSQL and other services).
