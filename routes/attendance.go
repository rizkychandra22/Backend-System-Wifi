package routes

import (
	"app-netverse/handlers"
	"app-netverse/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupAttendanceRoutes(r *gin.Engine) {
	// Employee Routes
	employeeRoutes := r.Group("/api/employee/attendance")
	employeeRoutes.Use(middlewares.RequireAuth)
	employeeRoutes.Use(middlewares.RequireRole("employee"))
	{
		employeeRoutes.POST("/clock-in", handlers.ClockIn)
		employeeRoutes.POST("/clock-out", handlers.ClockOut)
		employeeRoutes.POST("/izin", handlers.RequestIzin)
		employeeRoutes.GET("/today", handlers.GetTodayAttendance)
		employeeRoutes.GET("/history", handlers.GetAttendanceHistory)
	}

	// Admin Routes
	adminRoutes := r.Group("/api/admin/attendance")
	adminRoutes.Use(middlewares.RequireAuth)
	adminRoutes.Use(middlewares.RequireRole("admin"))
	{
		adminRoutes.GET("/", handlers.GetAllAttendance)
		adminRoutes.POST("/manual", handlers.CreateManualAttendance)
		adminRoutes.PUT("/:id", handlers.UpdateAttendance)
	}
}
