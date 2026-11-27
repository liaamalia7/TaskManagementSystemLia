package routes

import (
	"database/sql"
	"net/http"

	"task-management-system/internal/handler"
	"task-management-system/internal/middleware"
	"task-management-system/internal/repository"
	"task-management-system/internal/service"

	"github.com/gin-gonic/gin"
)

func SetupRouter(db *sql.DB) *gin.Engine {
	r := gin.Default()
	r.Use(corsMiddleware())

	r.Static("/frontend", "../frontend")
	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/frontend/index.html")
	})

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo)
	authHandler := handler.NewAuthHandler(authService)

	catRepo := repository.NewCategoryRepository(db)
	catService := service.NewCategoryService(catRepo)
	catHandler := handler.NewCategoryHandler(catService)

	taskRepo := repository.NewTaskRepository(db)
	taskService := service.NewTaskService(taskRepo, catRepo)
	taskHandler := handler.NewTaskHandler(taskService)

	dashRepo := repository.NewDashboardRepository(db)
	dashService := service.NewDashboardService(dashRepo)
	dashHandler := handler.NewDashboardHandler(dashService)

	adminService := service.NewAdminService(userRepo, taskRepo)
	adminHandler := handler.NewAdminHandler(adminService)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":  "ok",
				"message": "Server Task Management System berjalan",
			})
		})

		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.GET("/me", middleware.AuthMiddleware(userRepo), authHandler.Me)
		}

		dashboard := v1.Group("/dashboard")
		dashboard.Use(middleware.AuthMiddleware(userRepo), middleware.RequireRole("USER"))
		{
			dashboard.GET("", dashHandler.GetUserDashboard)
		}

		categories := v1.Group("/categories")
		categories.Use(middleware.AuthMiddleware(userRepo), middleware.RequireRole("USER"))
		{
			categories.GET("", catHandler.GetAll)
			categories.POST("", catHandler.Create)
			categories.PUT("/:id", catHandler.Update)
			categories.DELETE("/:id", catHandler.Delete)
		}

		tasks := v1.Group("/tasks")
		tasks.Use(middleware.AuthMiddleware(userRepo), middleware.RequireRole("USER"))
		{
			tasks.GET("", taskHandler.GetAll)
			tasks.POST("", taskHandler.Create)
			tasks.GET("/:id", taskHandler.GetByID)
			tasks.PUT("/:id", taskHandler.Update)
			tasks.PATCH("/:id/status", taskHandler.UpdateStatus)
			tasks.DELETE("/:id", taskHandler.Delete)
		}

		admin := v1.Group("/admin")
		admin.Use(middleware.AuthMiddleware(userRepo), middleware.RequireRole("ADMIN"))
		{
			admin.GET("/dashboard", dashHandler.GetAdminDashboard)
			admin.GET("/users", adminHandler.GetAllUsers)
			admin.GET("/users/:id", adminHandler.GetUserByID)
			admin.PATCH("/users/:id/role", adminHandler.UpdateUserRole)
			admin.PATCH("/users/:id/status", adminHandler.UpdateUserStatus)
			admin.GET("/tasks", adminHandler.GetAllTasks)
			admin.GET("/tasks/:id", adminHandler.GetTaskByID)
		}
	}

	return r
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}