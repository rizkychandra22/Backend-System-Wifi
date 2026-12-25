package userRoutersModules

import (
	"app-netverse/handlers"
	"app-netverse/middlewares"
	"github.com/gin-gonic/gin"
)

func SetupUserRoutes(r *gin.Engine) {
	userRoutes := r.Group("/api/users")
	userRoutes.Use(middlewares.RequireAuth)
	{
		userRoutes.POST("", middlewares.RequireRole("admin", "employee"), handlers.UserHandler.CreateUser)
		userRoutes.GET("", middlewares.RequireRole("admin", "employee"), handlers.UserHandler.GetUsers)
		userRoutes.GET("/:id", middlewares.RequireRole("admin", "employee"), handlers.UserHandler.GetUserByID)
		userRoutes.PUT("/:id", middlewares.RequireRole("admin", "employee"), handlers.UserHandler.UpdateUser)
		userRoutes.DELETE("/:id", middlewares.RequireRole("admin"), handlers.UserHandler.DeleteUser)
		userRoutes.PUT("/:id/reset-ip", middlewares.RequireRole("admin"), handlers.UserHandler.ResetUserIP)
		userRoutes.GET("/:id/subscription", middlewares.RequireRole("customer"), handlers.UserHandler.GetCustomerSubscription)
		userRoutes.PUT("/profile", middlewares.RequireRole("admin", "employee", "customer"), handlers.UserHandler.UpdateProfile)
		userRoutes.PUT("/password", middlewares.RequireRole("admin", "employee", "customer"), handlers.UserHandler.UpdatePassword)
	}
}
