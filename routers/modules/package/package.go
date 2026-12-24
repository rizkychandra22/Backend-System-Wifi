package packageRoutersModules

import (
	"app-netverse/handlers"
	"app-netverse/middlewares"
	"github.com/gin-gonic/gin"
)

func SetupPackageRoutes(r *gin.Engine) {
	// Public GET route
	r.GET("/api/admin/wifi-packages", handlers.PackageHandler.GetWifiPackages)

	// Protected write routes
	wsRoutes := r.Group("/api/admin/wifi-packages")
	wsRoutes.Use(middlewares.RequireAuth)
	{
		adminRoutes := wsRoutes.Group("")
		adminRoutes.Use(middlewares.RequireRole("admin"))
		{
			adminRoutes.POST("", handlers.PackageHandler.CreateWifiPackage)
			adminRoutes.PUT("/:id", handlers.PackageHandler.UpdateWifiPackage)
			adminRoutes.DELETE("/:id", handlers.PackageHandler.DeleteWifiPackage)
		}
	}
}
