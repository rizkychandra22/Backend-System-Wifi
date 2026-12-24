package routes

import (
	"app-netverse/handlers"
	"app-netverse/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupSubscriptionRoutes(r *gin.Engine) {
	subRoutes := r.Group("/api/subscriptions")
	subRoutes.Use(middlewares.RequireAuth)
	{
		customerRoutes := subRoutes.Group("/me")
		customerRoutes.Use(middlewares.RequireRole("customer"))
		{
			customerRoutes.GET("", handlers.GetMySubscription)
			customerRoutes.POST("", handlers.StartMySubscription)
			customerRoutes.POST("/cancel", handlers.CancelMySubscription)
		}

		// Admin & Employee can manage subscriptions
		subRoutes.GET("", middlewares.RequireRole("admin", "employee"), handlers.GetAllSubscriptions)
		subRoutes.POST("", middlewares.RequireRole("admin", "employee"), handlers.CreateOrUpdateSubscription)
		subRoutes.DELETE("/:id", middlewares.RequireRole("admin"), handlers.DeleteSubscription)

		// Customers can get their own, Admin & Employee can get any
		subRoutes.GET("/customer/:id", handlers.GetSubscriptionByCustomerID)
	}
}
