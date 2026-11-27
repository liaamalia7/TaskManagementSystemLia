package handler

import (
	"log"
	"net/http"

	"task-management-system/internal/service"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	dashService *service.DashboardService
}

func NewDashboardHandler(dashService *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{dashService: dashService}
}

func extractUserID(c *gin.Context) (int64, bool) {
	if userID, ok := getUserIDFromContext(c); ok && userID > 0 {
		return userID, true
	}

	val, exists := c.Get("user_id")
	if !exists || val == nil {
		return 0, false
	}

	switch v := val.(type) {
	case int:
		return int64(v), v > 0
	case float64:
		id := int64(v)
		return id, id > 0
	default:
		return 0, false
	}
}

func (h *DashboardHandler) GetUserDashboard(c *gin.Context) {
	userID, ok := extractUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid"})
		return
	}

	data, err := h.dashService.GetUserDashboard(c.Request.Context(), userID)
	if err != nil {
		log.Printf("[DashboardHandler.GetUserDashboard] error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat dashboard user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": data})
}

func (h *DashboardHandler) GetAdminDashboard(c *gin.Context) {
	data, err := h.dashService.GetAdminDashboard(c.Request.Context())
	if err != nil {
		log.Printf("[DashboardHandler.GetAdminDashboard] error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memuat dashboard admin"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": data})
}