package customerRoutersModules

import (
	"app-netverse/handlers"
	"app-netverse/middlewares"
	"github.com/gin-gonic/gin"
)

func SetupCustomerRoutes(r *gin.Engine) {
	customerRoutes := r.Group("/api/customers")
	customerRoutes.Use(middlewares.RequireAuth)
	{
		customerRoutes.GET("/:id/subscription", handlers.CustomerHandler.GetCustomerSubscription)
	}
}
