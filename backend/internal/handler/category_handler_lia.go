package handler

import (
	"errors"
	"net/http"
	"strconv"

	"task-management-system/internal/dto"
	"task-management-system/internal/service"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
	catService *service.CategoryService
}

func NewCategoryHandler(catService *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{catService: catService}
}

func getUserIDFromContext(c *gin.Context) (int64, bool) {
	rawID, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}
	userID, ok := rawID.(int64)
	return userID, ok
}

func parsePositiveID(param string) (int64, bool) {
	id, err := strconv.ParseInt(param, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func (h *CategoryHandler) Create(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid"})
		return
	}

	var req dto.CategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama kategori wajib diisi (2-80 karakter)"})
		return
	}

	created, err := h.catService.Create(c.Request.Context(), userID, req)
	if err != nil {
		if errors.Is(err, service.ErrDuplicateCategory) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat kategori"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Kategori berhasil dibuat",
		"data":    created,
	})
}

func (h *CategoryHandler) GetAll(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid"})
		return
	}

	list, err := h.catService.GetAll(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil daftar kategori"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": list,
	})
}

func (h *CategoryHandler) Update(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid"})
		return
	}

	catID, ok := parsePositiveID(c.Param("id"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID kategori tidak valid"})
		return
	}

	var req dto.CategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Nama kategori wajib diisi (2-80 karakter)"})
		return
	}

	updated, err := h.catService.Update(c.Request.Context(), userID, catID, req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrCategoryNotFound), errors.Is(err, service.ErrForbiddenOwner):
			c.JSON(http.StatusNotFound, gin.H{"error": "Kategori tidak ditemukan"})
		case errors.Is(err, service.ErrDuplicateCategory):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui kategori"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Kategori berhasil diperbarui",
		"data":    updated,
	})
}

func (h *CategoryHandler) Delete(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid"})
		return
	}

	catID, ok := parsePositiveID(c.Param("id"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID kategori tidak valid"})
		return
	}

	if err := h.catService.Delete(c.Request.Context(), userID, catID); err != nil {
		switch {
		case errors.Is(err, service.ErrCategoryNotFound), errors.Is(err, service.ErrForbiddenOwner):
			c.JSON(http.StatusNotFound, gin.H{"error": "Kategori tidak ditemukan"})
		case errors.Is(err, service.ErrCategoryInUse):
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus kategori"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Kategori berhasil dihapus",
	})
}