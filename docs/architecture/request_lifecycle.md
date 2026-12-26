# Request lifecycle

1. Client connects to server by websocket;
2. Client creates a chat and sends a prompt with the selected model and effort
   level via the `POST` REST endpoint;
3. Gateway stores the chat in PostgreSQL and produces a **request event** to
   Kafka topic `llm.requests`;
4. An external LLM worker consumes the event, forwards the prompt to the
   llama.cpp server (`llama-server`), and publishes **response events** to the
   single Redis Pub/Sub channel `events:llm` (configurable via
   `redis.channel` / `REDIS_EVENT_CHANNEL`);
5. Every gateway instance subscribes to that shared channel, decodes each flat
   JSON event, routes it by `user_id`, and pushes it to that user's WebSocket
   connection. Events for users without an active connection are silently dropped.
