package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"task-management-system/internal/dto"
	"task-management-system/internal/repository"
	"task-management-system/internal/service"
)

type TaskHandler struct {
	taskService *service.TaskService
}

func NewTaskHandler(taskService *service.TaskService) *TaskHandler {
	return &TaskHandler{
		taskService: taskService,
	}
}

func parseTaskID(c *gin.Context) (int64, bool) {
	rawID := strings.TrimSpace(c.Param("id"))
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID task tidak valid"})
		return 0, false
	}
	return id, true
}

func extractTaskUserID(c *gin.Context) (int64, bool) {
	keys := []string{"user_id", "userId", "uid"}
	for _, k := range keys {
		val, exists := c.Get(k)
		if !exists || val == nil {
			continue
		}
		switch v := val.(type) {
		case int64:
			if v > 0 {
				return v, true
			}
		case int:
			if v > 0 {
				return int64(v), true
			}
		case uint64:
			if v > 0 {
				return int64(v), true
			}
		case float64:
			if v > 0 {
				return int64(v), true
			}
		case string:
			parsed, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			if err == nil && parsed > 0 {
				return parsed, true
			}
		}
	}
	c.JSON(http.StatusUnauthorized, gin.H{"error": "tidak terautentikasi"})
	return 0, false
}

func handleTaskServiceError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrTaskNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrForbiddenOwner), errors.Is(err, service.ErrForbiddenCategory):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, service.ErrInvalidCategoryRef),
		errors.Is(err, service.ErrInvalidDueDate),
		errors.Is(err, service.ErrTaskStatus),
		errors.Is(err, service.ErrTaskPriority):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
}

func (h *TaskHandler) Create(c *gin.Context) {
	userID, ok := extractTaskUserID(c)
	if !ok {
		return
	}

	var req dto.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := h.taskService.Create(c.Request.Context(), userID, req)
	if err != nil {
		handleTaskServiceError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": task})
}

func (h *TaskHandler) GetAll(c *gin.Context) {
	userID, ok := extractTaskUserID(c)
	if !ok {
		return
	}

	filter := repository.TaskFilter{
		UserID:    userID,
		Status:    strings.TrimSpace(c.Query("status")),
		Priority:  strings.TrimSpace(c.Query("priority")),
		Search:    strings.TrimSpace(c.Query("search")),
		Sort:      strings.TrimSpace(c.Query("sort")),
		SortBy:    strings.TrimSpace(c.Query("sort_by")),
		SortOrder: strings.TrimSpace(c.Query("sort_order")),
	}

	if rawCat := strings.TrimSpace(c.Query("category_id")); rawCat != "" {
		if catID, err := strconv.ParseInt(rawCat, 10, 64); err == nil && catID > 0 {
			filter.CategoryID = &catID
		}
	}

	if rawPage := strings.TrimSpace(c.Query("page")); rawPage != "" {
		if p, err := strconv.Atoi(rawPage); err == nil && p > 0 {
			filter.Page = p
		}
	}

	if rawLimit := strings.TrimSpace(c.Query("limit")); rawLimit != "" {
		if l, err := strconv.Atoi(rawLimit); err == nil && l > 0 {
			filter.Limit = l
		}
	}

	tasks, err := h.taskService.GetAll(c.Request.Context(), filter)
	if err != nil {
		handleTaskServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": tasks})
}

func (h *TaskHandler) GetByID(c *gin.Context) {
	userID, ok := extractTaskUserID(c)
	if !ok {
		return
	}

	taskID, ok := parseTaskID(c)
	if !ok {
		return
	}

	task, err := h.taskService.GetByID(c.Request.Context(), userID, taskID)
	if err != nil {
		handleTaskServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": task})
}

func (h *TaskHandler) Update(c *gin.Context) {
	userID, ok := extractTaskUserID(c)
	if !ok {
		return
	}

	taskID, ok := parseTaskID(c)
	if !ok {
		return
	}

	var req dto.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := h.taskService.Update(c.Request.Context(), userID, taskID, req)
	if err != nil {
		handleTaskServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": task})
}

func (h *TaskHandler) UpdateStatus(c *gin.Context) {
	userID, ok := extractTaskUserID(c)
	if !ok {
		return
	}

	taskID, ok := parseTaskID(c)
	if !ok {
		return
	}

	var req dto.UpdateTaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := h.taskService.UpdateStatus(c.Request.Context(), userID, taskID, req.Status)
	if err != nil {
		handleTaskServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": task})
}

func (h *TaskHandler) Delete(c *gin.Context) {
	userID, ok := extractTaskUserID(c)
	if !ok {
		return
	}

	taskID, ok := parseTaskID(c)
	if !ok {
		return
	}

	if err := h.taskService.Delete(c.Request.Context(), userID, taskID); err != nil {
		handleTaskServiceError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "task berhasil dihapus"})
}