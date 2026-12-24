package routes

import (
	"app-netverse/middlewares"
	"app-netverse/handlers"
	"github.com/gin-gonic/gin"
)

func SetupUserRoutes(r *gin.Engine) {
	userRoutes := r.Group("/api/users")
	userRoutes.Use(middlewares.RequireAuth)
	{
		userRoutes.POST("", middlewares.RequireRole("admin", "employee"), handlers.CreateUser)
		userRoutes.GET("", middlewares.RequireRole("admin", "employee"), handlers.GetUsers)
		userRoutes.GET("/:id", middlewares.RequireRole("admin", "employee"), handlers.GetUserByID)
		userRoutes.PUT("/:id", middlewares.RequireRole("admin", "employee"), handlers.UpdateUser)
		userRoutes.DELETE("/:id", middlewares.RequireRole("admin"), handlers.DeleteUser)
		userRoutes.PUT("/:id/reset-ip", middlewares.RequireRole("admin"), handlers.ResetUserIP)
	}
}
