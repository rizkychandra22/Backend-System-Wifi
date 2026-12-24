package profileRoutersModules

import (
	"app-netverse/handlers"
	"app-netverse/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupProfileRoutes(r *gin.Engine) {
	profileRoutes := r.Group("/api/profile")
	profileRoutes.Use(middlewares.RequireAuth)
	{
		profileRoutes.PUT("", handlers.ProfileHandler.UpdateProfile)
		profileRoutes.PUT("/password", handlers.ProfileHandler.UpdatePassword)
	}
}