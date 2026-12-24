package attendanceRoutersModules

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
		employeeRoutes.POST("/clock-in", handlers.AttendanceHandler.ClockIn)
		employeeRoutes.POST("/clock-out", handlers.AttendanceHandler.ClockOut)
		employeeRoutes.POST("/izin", handlers.AttendanceHandler.RequestIzin)
		employeeRoutes.GET("/today", handlers.AttendanceHandler.GetTodayAttendance)
		employeeRoutes.GET("/history", handlers.AttendanceHandler.GetAttendanceHistory)
	}

	// Admin Routes
	adminRoutes := r.Group("/api/admin/attendance")
	adminRoutes.Use(middlewares.RequireAuth)
	adminRoutes.Use(middlewares.RequireRole("admin"))
	{
		adminRoutes.GET("/", handlers.AttendanceHandler.GetAllAttendance)
		adminRoutes.POST("/manual", handlers.AttendanceHandler.CreateManualAttendance)
		adminRoutes.PUT("/:id", handlers.AttendanceHandler.UpdateAttendance)
	}
}
