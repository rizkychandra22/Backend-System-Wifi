package routes

import (
	"system-wifi/handlers"
	"system-wifi/middlewares"
	"github.com/gin-gonic/gin"
)

func SetupPaymentRoutes(r *gin.Engine) {
	paymentRoutes := r.Group("/api/payments")
	paymentRoutes.Use(middlewares.RequireAuth)
	{
		// Admin & Employee CRUD (Delete is Admin only)
		paymentRoutes.GET("/invoice", middlewares.RequireRole("admin", "employee"), handlers.GetAllPayments)
		paymentRoutes.POST("/invoice", middlewares.RequireRole("admin", "employee"), handlers.CreatePayment)
		paymentRoutes.PUT("/invoice/:id", middlewares.RequireRole("admin", "employee"), handlers.UpdatePayment)
		paymentRoutes.DELETE("/invoice/:id", middlewares.RequireRole("admin"), handlers.DeletePayment)
		
		// History & PDF (Admin & Employee? Actually Customer & Admin)
		paymentRoutes.GET("/history/:customer_id", handlers.GetCustomerPayments)
	}
}
