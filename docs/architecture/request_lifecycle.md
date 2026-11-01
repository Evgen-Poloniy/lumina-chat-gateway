# Request lifecycle

1. Client connects to server by websocket;
2. Client sends a prompt via `POST` REST endpoint;
3. Gateway produces a **request event** to Kafka topic `llm.requests`;
4. An external LLM worker consumes the event and publishes **response events**;
   to Redis channel `events:user:<userID>`;
5. Gateway subscribes to that channel, decodes each event, and pushes it to
   the client over WebSocket.
