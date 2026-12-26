package authRoutersModules

import (
	"app-netverse/handlers"
	"app-netverse/middlewares"
	"time"

	"github.com/gin-gonic/gin"
)

func SetupAuthRoutes(r *gin.Engine) {
	authRoutes := r.Group("/api/auth")
	{
		authRoutes.POST("/login", middlewares.RateLimit(10, time.Minute), handlers.AuthHandler.Login)
		authRoutes.GET("/admin-contact", handlers.UserHandler.GetAdminContact)
	}
}
