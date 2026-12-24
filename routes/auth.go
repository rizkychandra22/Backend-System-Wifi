package routes

import (
	"app-netverse/handlers"
	"app-netverse/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupAuthRoutes(r *gin.Engine) {
	authRoutes := r.Group("/api/auth")
	{
		authRoutes.POST("/login", handlers.Login)
		authRoutes.GET("/admin-contact", handlers.GetAdminContact)

		// Protected routes for authenticated users
		protectedAuth := authRoutes.Group("/")
		protectedAuth.Use(middlewares.RequireAuth)
		{
			protectedAuth.PUT("/profile", handlers.UpdateProfile)
			protectedAuth.PUT("/profile/password", handlers.UpdatePassword)
		}
	}
}
