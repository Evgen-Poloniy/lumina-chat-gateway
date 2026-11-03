package v1

import (
	"github.com/gin-gonic/gin"

	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/config"
	"github.com/Evgen-Poloniy/lumina-chat-gateway/internal/transport/http/middleware"
)

const basePath = "/api/v1"

// Handler serves the v1 HTTP API.
type Handler struct {
	corsConfig *config.CORSConfig
}

// NewHandler creates a v1 API handler.
func NewHandler(corsConfig *config.CORSConfig) *Handler {
	return &Handler{
		corsConfig: corsConfig,
	}
}

// RegisterRoutes registers the v1 API routes on the router.
func (h *Handler) RegisterRoutes(router gin.IRouter) {
	api := router.Group(basePath)
	api.Use(middleware.CORS(h.corsConfig))
}
