package handlers

import (
	"net/http"

	"github.com/eThiqa/back/user-service/internal/client"
	"github.com/gin-gonic/gin"
)

// HealthHandler handles health-check endpoints.
type HealthHandler struct {
	authClient *client.AuthClient
}

// NewHealthHandler creates a new HealthHandler.
func NewHealthHandler(ac *client.AuthClient) *HealthHandler {
	return &HealthHandler{authClient: ac}
}

// Health returns the service status.
func (h *HealthHandler) Health(c *gin.Context) {
	authStatus := "ok"
	if err := h.authClient.HealthCheck(); err != nil {
		authStatus = "unreachable"
	}

	c.JSON(http.StatusOK, gin.H{
		"status":       "ok",
		"service":      "user-service",
		"auth_service": authStatus,
	})
}
