# Dependencies

- **Language**: Go 1.27.1.
- **HTTP router**: Gin.
- **Database**: PostgreSQL via sqlx.
- **Cache**: Redis (official go-redis client).
- **Message Queue**: Apache Kafka (confluent-kafka-go).
- **Configuration**: cleanenv (reading from env vars + YAML).
- **Migration**: migrate.
- **Logging**: logrus.
- **Testing**:
  - **Mocks**: uber-go/mock.
  - **Integration tests**: testcontainers-go.
  - **Unit tests**: testify, sqlmock.
