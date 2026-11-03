# AGENTS.md — Lumina Gateway

## Description

**Lumina Gateway** is a Go service that sits between end-users and an **LLM
backend**. It is a realtime, **event-driven** service that runs four adapters
at once:

- a **REST API** — accepts requests and manages sessions;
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

## Requirements

Golang clear architecture, semantic code by Go rules, english description.
