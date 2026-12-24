package routes

import (
	"github.com/gin-gonic/gin"
	"app-netverse/handlers"
	"app-netverse/middlewares"
)

func SetupPaymentRoutes(r *gin.Engine) {
	paymentRoutes := r.Group("/api/payments")
	paymentRoutes.Use(middlewares.RequireAuth)
	{
		customerRoutes := paymentRoutes.Group("")
		customerRoutes.Use(middlewares.RequireRole("customer"))
		{
			customerRoutes.GET("/current-bill", handlers.GetCurrentBill)
			customerRoutes.POST("/current-bill/submissions", handlers.CreatePaymentSubmission)
		}

		staffRoutes := paymentRoutes.Group("")
		staffRoutes.Use(middlewares.RequireRole("admin", "employee"))
		{
			staffRoutes.GET("/submissions", handlers.GetPaymentSubmissions)
			staffRoutes.PATCH("/submissions/:id/review", handlers.ReviewPaymentSubmission)
		}

		paymentRoutes.GET("/submissions/:id/proof", middlewares.RequireRole("admin", "employee", "customer"), handlers.GetPaymentSubmissionProof)

		// Admin & Employee CRUD (Delete is Admin only)
		paymentRoutes.GET("/invoice", middlewares.RequireRole("admin", "employee"), handlers.GetAllPayments)
		paymentRoutes.POST("/invoice", middlewares.RequireRole("admin", "employee"), handlers.CreatePayment)
		paymentRoutes.PUT("/invoice/:id", middlewares.RequireRole("admin", "employee"), handlers.UpdatePayment)
		paymentRoutes.DELETE("/invoice/:id", middlewares.RequireRole("admin"), handlers.DeletePayment)

		// History & PDF (Admin & Employee? Actually Customer & Admin)
		paymentRoutes.GET("/history/:customer_id", handlers.GetCustomerPayments)
	}
}
