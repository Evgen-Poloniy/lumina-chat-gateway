package v1

import (
	"github.com/gin-gonic/gin"
)

// Handler serves the v1 HTTP API.
type Handler struct{}

// NewHandler creates a v1 API handler.
func NewHandler() *Handler {
	return &Handler{}
}

// RegisterRoutes registers the v1 API routes on the router.
func (h *Handler) RegisterRoutes(router gin.IRouter) {
	router.Group("/api/v1")
}
