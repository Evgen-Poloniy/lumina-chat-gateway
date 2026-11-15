package v1

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/domain"
)

// sendQueueSize is the buffer size of the per-client send queue.
const sendQueueSize = 64

// eventMessage is an LLM event sent to a WebSocket client.
type eventMessage struct {
	UserID uuid.UUID `json:"user_id"`
	ChatID uuid.UUID `json:"chat_id"`
	Token  string    `json:"token"`
}

// client is a WebSocket connection with its own write lock and send queue.
type client struct {
	mu   sync.Mutex
	conn *websocket.Conn
	send chan []byte

	ctx    context.Context
	cancel context.CancelFunc
}

// newClient creates a client for the connection.
func newClient(conn *websocket.Conn) *client {
	ctx, cancel := context.WithCancel(context.Background())

	return &client{
		conn:   conn,
		send:   make(chan []byte, sendQueueSize),
		ctx:    ctx,
		cancel: cancel,
	}
}

// stop signals the writer goroutine to exit and closes the connection.
// It is safe to call multiple times: cancel is idempotent and Close is ignored.
func (c *client) stop() {
	c.cancel()
	_ = c.conn.Close()
}

// Hub keeps one active WebSocket client per user ID.
// It is safe for concurrent use.
type Hub struct {
	mu      sync.RWMutex
	clients map[uuid.UUID]*client
}

// NewHub creates an empty client hub.
func NewHub() *Hub {
	return &Hub{
		clients: make(map[uuid.UUID]*client),
	}
}

// Add stores the connection by user ID and returns its client.
// If the user already has an active connection, the previous one is closed and replaced.
func (h *Hub) Add(userID uuid.UUID, conn *websocket.Conn) *client {
	h.mu.Lock()
	defer h.mu.Unlock()

	if prev, ok := h.clients[userID]; ok {
		prev.stop()
	}

	c := newClient(conn)
	h.clients[userID] = c

	return c
}

// Remove deletes the client if it is still the active client for the user and stops it.
func (h *Hub) Remove(userID uuid.UUID, c *client) {
	h.mu.Lock()

	if current, ok := h.clients[userID]; ok && current == c {
		delete(h.clients, userID)
	}

	h.mu.Unlock()

	c.stop()
}

// Close closes all active client connections.
func (h *Hub) Close() {
	h.mu.Lock()

	clients := make([]*client, 0, len(h.clients))
	for userID, c := range h.clients {
		delete(h.clients, userID)

		clients = append(clients, c)
	}

	h.mu.Unlock()

	for _, c := range clients {
		c.stop()
	}
}

// Send queues the event for the active connection of the event's user.
// It returns domain.ErrClientNotConnected when the user is offline and
// domain.ErrClientSendQueueFull when the client does not keep up.
func (h *Hub) Send(event domain.LLMEvent) error {
	h.mu.RLock()
	c, ok := h.clients[event.UserID]
	h.mu.RUnlock()

	if !ok {
		return domain.ErrClientNotConnected
	}

	payload, err := json.Marshal(eventMessage{
		UserID: event.UserID,
		ChatID: event.ChatID,
		Token:  event.Token,
	})
	if err != nil {
		return fmt.Errorf("encode websocket event: %w", err)
	}

	select {
	case <-c.ctx.Done():
		return domain.ErrClientNotConnected
	default:
	}

	select {
	case c.send <- payload:
		return nil
	default:
		// The client does not keep up with the event stream: disconnect it
		// so that it can reconnect with an empty queue.
		h.Remove(event.UserID, c)

		return domain.ErrClientSendQueueFull
	}
}
