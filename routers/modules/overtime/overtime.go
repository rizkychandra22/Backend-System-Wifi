package overtimeRoutersModules

import (
	"app-netverse/handlers"
	"app-netverse/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupOvertimeRoutes(r *gin.Engine) {
	overtimeGroup := r.Group("/api/overtimes")
	overtimeGroup.Use(middlewares.RequireAuth)
	{
		overtimeGroup.POST("", handlers.OvertimeHandler.CreateOvertime)
		overtimeGroup.GET("", handlers.OvertimeHandler.GetOvertimes)
		overtimeGroup.GET("/:id", handlers.OvertimeHandler.GetOvertime)
		overtimeGroup.PUT("/:id", handlers.OvertimeHandler.UpdateOvertime)
		overtimeGroup.DELETE("/:id", handlers.OvertimeHandler.DeleteOvertime)
	}
}
