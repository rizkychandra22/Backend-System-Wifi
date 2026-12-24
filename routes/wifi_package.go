package routes

import (
	"app-netverse/handlers"
	"app-netverse/middlewares"
	"github.com/gin-gonic/gin"
)

func SetupWifiPackageRoutes(r *gin.Engine) {
	// Public GET route
	r.GET("/api/admin/wifi-packages", handlers.GetWifiPackages)

	// Protected write routes
	wsRoutes := r.Group("/api/admin/wifi-packages")
	wsRoutes.Use(middlewares.RequireAuth)
	{
		adminRoutes := wsRoutes.Group("")
		adminRoutes.Use(middlewares.RequireRole("admin"))
		{
			adminRoutes.POST("", handlers.CreateWifiPackage)
			adminRoutes.PUT("/:id", handlers.UpdateWifiPackage)
			adminRoutes.DELETE("/:id", handlers.DeleteWifiPackage)
		}
	}
}
