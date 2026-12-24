package routes

import (
	"app-netverse/handlers"
	"app-netverse/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupOvertimeRoutes(r *gin.Engine) {
	overtimeGroup := r.Group("/api/overtimes")
	overtimeGroup.Use(middlewares.RequireAuth)
	{
		overtimeGroup.POST("", handlers.CreateOvertime)
		overtimeGroup.GET("", handlers.GetOvertimes)
		overtimeGroup.GET("/:id", handlers.GetOvertime)
		overtimeGroup.PUT("/:id", handlers.UpdateOvertime)
		overtimeGroup.DELETE("/:id", handlers.DeleteOvertime)
	}
}
