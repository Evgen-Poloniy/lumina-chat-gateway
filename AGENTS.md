# AGENTS.md — Lumina Gateway

## Description

**Lumina Gateway** is a Go service that sits between end-users and an **LLM
backend** — a llama.cpp server (`llama-server`). It is a realtime,
**event-driven** service that runs four adapters at once:

- a **REST API** — manages chats and messages;
- a **WebSocket** server — streams LLM events to connected clients;
- a **Kafka producer** — publishes user prompts as request events for the LLM
  worker;
- a **Redis Pub/Sub subscriber** — consumes LLM response events and forwards
  them over WebSocket.

## Architecture

### Project structure

[Structure](docs/architecture/structure.md)

### Dependencies

[Dependencies](docs/architecture/dependencies.md)

### Request lifecycle

[Request lifecycle](docs/architecture/request_lifecycle.md)

## Testing

- **Unit tests** — standard library `testing` with table-driven test cases.
- **HTTP handlers** — standard library `net/http/httptest`.
- **Mocks** — uber-go/mock (`gomock` + `mockgen`), generated from interfaces via
  `//go:generate` and `make mocks`.
- **Database repository** — DATA-DOG/go-sqlmock.
- **Integration tests** — testcontainers-go in `tests/integration` under the
  `integration` build tag (requires Docker).

Commands:

- `make unit-test` — unit tests with coverage and `-race`;
- `go test -race ./...` — all package tests with the race detector;
- `make integration-test` — integration tests in `tests/integration` under the
  `integration` build tag (testcontainers-go, requires Docker);
- `make mocks` — regenerate mocks;
- `make swag-init` — regenerate the OpenAPI docs under `docs/api`.

## Requirements

Golang clear architecture, semantic code by Go rules, english description.
