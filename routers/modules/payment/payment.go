package paymentRoutersModules

import (
	"app-netverse/handlers"
	"app-netverse/middlewares"
	"github.com/gin-gonic/gin"
)

func SetupPaymentRoutes(r *gin.Engine) {
	paymentRoutes := r.Group("/api/payments")
	paymentRoutes.Use(middlewares.RequireAuth)
	{
		customerRoutes := paymentRoutes.Group("")
		customerRoutes.Use(middlewares.RequireRole("customer"))
		{
			customerRoutes.GET("/current-bill", handlers.PaymentHandler.GetCurrentBill)
			customerRoutes.POST("/current-bill/submissions", handlers.PaymentHandler.CreatePaymentSubmission)
		}

		staffRoutes := paymentRoutes.Group("")
		staffRoutes.Use(middlewares.RequireRole("admin", "employee"))
		{
			staffRoutes.GET("/submissions", handlers.PaymentHandler.GetPaymentSubmissions)
			staffRoutes.PATCH("/submissions/:id/review", handlers.PaymentHandler.ReviewPaymentSubmission)
		}

		paymentRoutes.GET("/submissions/:id/proof", middlewares.RequireRole("admin", "employee", "customer"), handlers.PaymentHandler.GetPaymentSubmissionProof)

		// Admin & Employee CRUD (Delete is Admin only)
		paymentRoutes.GET("/invoice", middlewares.RequireRole("admin", "employee"), handlers.PaymentHandler.GetAllPayments)
		paymentRoutes.POST("/invoice", middlewares.RequireRole("admin", "employee"), handlers.PaymentHandler.CreatePayment)
		paymentRoutes.PUT("/invoice/:id", middlewares.RequireRole("admin", "employee"), handlers.PaymentHandler.UpdatePayment)
		paymentRoutes.DELETE("/invoice/:id", middlewares.RequireRole("admin"), handlers.PaymentHandler.DeletePayment)

		// History & PDF (Admin & Employee? Actually Customer & Admin)
		paymentRoutes.GET("/history/:customer_id", handlers.PaymentHandler.GetCustomerPayments)
	}
}
