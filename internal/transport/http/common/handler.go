package common

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Handler serves the non-versioned (common) HTTP endpoints.
type Handler struct{}

// NewHandler creates a common HTTP handler.
func NewHandler() *Handler {
	return &Handler{}
}

// RegisterRoutes registers the common routes on the router.
func (h *Handler) RegisterRoutes(router gin.IRouter) {
	router.GET("/healthz", h.health)
	router.GET("/readyz", h.ready)
}

func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) ready(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
