package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawRole, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Role tidak ditemukan pada konteks",
			})
			c.Abort()
			return
		}

		role, ok := rawRole.(string)
		if !ok || role == "" {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Format role tidak valid",
			})
			c.Abort()
			return
		}

		for _, allowed := range allowedRoles {
			if role == allowed {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{
			"error": "Akses ditolak: Anda tidak memiliki izin untuk resource ini",
		})
		c.Abort()
	}
}