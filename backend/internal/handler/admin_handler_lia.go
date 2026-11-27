package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"task-management-system/internal/dto"
	"task-management-system/internal/repository"
	"task-management-system/internal/service"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	adminService *service.AdminService
}

func NewAdminHandler(adminService *service.AdminService) *AdminHandler {
	return &AdminHandler{adminService: adminService}
}

func parsePaginationQuery(c *gin.Context) (int, int, bool) {
	page := 1
	limit := 20

	if rawPage := strings.TrimSpace(c.Query("page")); rawPage != "" {
		p, err := strconv.Atoi(rawPage)
		if err != nil || p <= 0 {
			return 0, 0, false
		}
		page = p
	}

	if rawLimit := strings.TrimSpace(c.Query("limit")); rawLimit != "" {
		l, err := strconv.Atoi(rawLimit)
		if err != nil || l <= 0 {
			return 0, 0, false
		}
		limit = l
	}

	return page, limit, true
}

func (h *AdminHandler) GetAllUsers(c *gin.Context) {
	users, err := h.adminService.GetAllUsers(c.Request.Context())
	if err != nil {
		log.Printf("[AdminHandler.GetAllUsers] error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil daftar user: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": users,
	})
}

func (h *AdminHandler) GetUserByID(c *gin.Context) {
	targetID, ok := parsePositiveID(c.Param("id"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID user tidak valid"})
		return
	}

	userDetail, err := h.adminService.GetUserByID(c.Request.Context(), targetID)
	if err != nil {
		if errors.Is(err, service.ErrAdminUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		log.Printf("[AdminHandler.GetUserByID] error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil detail user: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": userDetail,
	})
}

func (h *AdminHandler) UpdateUserRole(c *gin.Context) {
	adminID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid"})
		return
	}

	targetID, ok := parsePositiveID(c.Param("id"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID user tidak valid"})
		return
	}

	var req dto.UpdateUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Body tidak valid (gunakan {\"role\": \"USER\" atau \"ADMIN\"})"})
		return
	}

	updatedUser, err := h.adminService.UpdateUserRole(c.Request.Context(), adminID, targetID, req.Role)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrAdminUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrCannotChangeOwnRole), errors.Is(err, service.ErrLastActiveAdmin):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			log.Printf("[AdminHandler.UpdateUserRole] error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui role user: " + err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Role user berhasil diperbarui",
		"data":    updatedUser,
	})
}

func (h *AdminHandler) UpdateUserStatus(c *gin.Context) {
	adminID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid"})
		return
	}

	targetID, ok := parsePositiveID(c.Param("id"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID user tidak valid"})
		return
	}

	var req dto.UpdateUserStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Body tidak valid (gunakan {\"is_active\": true/false})"})
		return
	}

	updatedUser, err := h.adminService.UpdateUserStatus(c.Request.Context(), adminID, targetID, req.IsActive)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrAdminUserNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		case errors.Is(err, service.ErrCannotDeactivateSelf):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			log.Printf("[AdminHandler.UpdateUserStatus] error: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui status user: " + err.Error()})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Status user berhasil diperbarui",
		"data":    updatedUser,
	})
}

func (h *AdminHandler) GetAllTasks(c *gin.Context) {
	page, limit, ok := parsePaginationQuery(c)
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter page atau limit tidak valid"})
		return
	}

	filter := repository.TaskFilter{
		Status:   strings.ToUpper(strings.TrimSpace(c.Query("status"))),
		Priority: strings.ToUpper(strings.TrimSpace(c.Query("priority"))),
		Search:   c.Query("search"),
		Sort:     strings.TrimSpace(c.Query("sort")),
		Page:     page,
		Limit:    limit,
	}

	if userRaw := strings.TrimSpace(c.Query("user_id")); userRaw != "" {
		uid, valid := parsePositiveID(userRaw)
		if !valid {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter user_id tidak valid"})
			return
		}
		filter.UserID = uid
	}

	if catRaw := strings.TrimSpace(c.Query("category_id")); catRaw != "" {
		catID, err := strconv.ParseInt(catRaw, 10, 64)
		if err != nil || catID <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Parameter category_id tidak valid"})
			return
		}
		filter.CategoryID = &catID
	}

	tasks, err := h.adminService.GetAllTasks(c.Request.Context(), filter)
	if err != nil {
		log.Printf("[AdminHandler.GetAllTasks] error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil semua task: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": tasks,
	})
}

func (h *AdminHandler) GetTaskByID(c *gin.Context) {
	taskID, ok := parsePositiveID(c.Param("id"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID task tidak valid"})
		return
	}

	taskDetail, err := h.adminService.GetTaskByID(c.Request.Context(), taskID)
	if err != nil {
		if errors.Is(err, service.ErrTaskNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		log.Printf("[AdminHandler.GetTaskByID] error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil detail task: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": taskDetail,
	})
}