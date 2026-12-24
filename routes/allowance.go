package routes

import (
	"app-netverse/handlers"
	"app-netverse/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupAllowanceRoutes(r *gin.Engine) {
	allowanceGroup := r.Group("/api/allowances")
	allowanceGroup.Use(middlewares.RequireAuth)
	{
		allowanceGroup.POST("", handlers.CreateAllowance)
		allowanceGroup.GET("", handlers.GetAllowances)
		allowanceGroup.GET("/:id", handlers.GetAllowance)
		allowanceGroup.PUT("/:id", handlers.UpdateAllowance)
		allowanceGroup.DELETE("/:id", handlers.DeleteAllowance)
	}
}
