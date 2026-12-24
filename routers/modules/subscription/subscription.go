package subscriptionRoutersModules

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
			customerRoutes.GET("", handlers.SubscriptionHandler.GetMySubscription)
			customerRoutes.POST("", handlers.SubscriptionHandler.StartMySubscription)
			customerRoutes.POST("/cancel", handlers.SubscriptionHandler.CancelMySubscription)
		}

		// Admin & Employee can manage subscriptions
		subRoutes.GET("", middlewares.RequireRole("admin", "employee"), handlers.SubscriptionHandler.GetAllSubscriptions)
		subRoutes.POST("", middlewares.RequireRole("admin", "employee"), handlers.SubscriptionHandler.CreateOrUpdateSubscription)
		subRoutes.DELETE("/:id", middlewares.RequireRole("admin"), handlers.SubscriptionHandler.DeleteSubscription)

		// Customers can get their own, Admin & Employee can get any
		subRoutes.GET("/customer/:id", handlers.SubscriptionHandler.GetSubscriptionByCustomerID)
	}
}
