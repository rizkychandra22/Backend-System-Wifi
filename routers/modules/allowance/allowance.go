package AllowanceRoutersModules

import (
	"app-netverse/handlers"
	"app-netverse/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupAllowanceRoutes(r *gin.Engine) {
	allowanceGroup := r.Group("/api/allowances")
	allowanceGroup.Use(middlewares.RequireAuth)
	{
		allowanceGroup.POST("", handlers.AllowanceHandler.CreateAllowance)
		allowanceGroup.GET("", handlers.AllowanceHandler.GetAllowances)
		allowanceGroup.GET("/:id", handlers.AllowanceHandler.GetAllowance)
		allowanceGroup.PUT("/:id", handlers.AllowanceHandler.UpdateAllowance)
		allowanceGroup.DELETE("/:id", handlers.AllowanceHandler.DeleteAllowance)
	}
}
