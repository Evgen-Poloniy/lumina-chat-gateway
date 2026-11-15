package v1

import (
	"sync"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// Hub keeps one active WebSocket connection per user ID.
// It is safe for concurrent use.
type Hub struct {
	mu    sync.RWMutex
	conns map[uuid.UUID]*websocket.Conn
}

// NewHub creates an empty connection hub.
func NewHub() *Hub {
	return &Hub{
		conns: make(map[uuid.UUID]*websocket.Conn),
	}
}

// Add stores the connection by user ID.
// It returns false when the user already has an active connection.
func (h *Hub) Add(userID uuid.UUID, conn *websocket.Conn) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.conns[userID]; ok {
		return false
	}

	h.conns[userID] = conn

	return true
}

// Remove deletes the connection if it is still the active connection for the user.
func (h *Hub) Remove(userID uuid.UUID, conn *websocket.Conn) {
	h.mu.Lock()

	if h.conns[userID] == conn {
		delete(h.conns, userID)
	}

	h.mu.Unlock()
}

// Count returns the number of active connections.
func (h *Hub) Count() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return len(h.conns)
}
