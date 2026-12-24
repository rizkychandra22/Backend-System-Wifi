package authRoutersModules

import (
	"app-netverse/handlers"

	"github.com/gin-gonic/gin"
)

func SetupAuthRoutes(r *gin.Engine) {
	authRoutes := r.Group("/api/auth")
	{
		authRoutes.POST("/login", handlers.AuthHandler.Login)
		authRoutes.GET("/admin-contact", handlers.UserHandler.GetAdminContact)
	}
}
