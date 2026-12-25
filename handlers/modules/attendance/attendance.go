package attendanceHandlersModules

import (
	"app-netverse/dto"
	"app-netverse/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

var AttendanceHandler = &attendanceHandler{}

type attendanceHandler struct{}

// ClockIn handler
func (h *attendanceHandler) ClockIn(ctx *gin.Context) {
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var input dto.AttendanceCoordinatesRequest
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Lat and Lng are required"})
		return
	}

	attendance, appErr := services.ClockIn(userID.(float64), *input.Lat, *input.Lng)
	if appErr != nil {
		ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Absen masuk berhasil",
		"data":    attendance,
	})
}

// ClockOut handler
func (h *attendanceHandler) ClockOut(ctx *gin.Context) {
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var input dto.AttendanceCoordinatesRequest
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Lat and Lng are required"})
		return
	}

	attendance, appErr := services.ClockOut(userID.(float64), *input.Lat, *input.Lng)
	if appErr != nil {
		ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Absen keluar berhasil",
		"data":    attendance,
	})
}

// RequestIzin handler
func (h *attendanceHandler) RequestIzin(ctx *gin.Context) {
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var input dto.AttendanceLeaveRequest
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Notes is required for izin"})
		return
	}

	attendance, appErr := services.RequestIzin(userID.(float64), input.Notes)
	if appErr != nil {
		ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Izin berhasil dicatat",
		"data":    attendance,
	})
}

// GetTodayAttendance handler for employee
func (h *attendanceHandler) GetTodayAttendance(ctx *gin.Context) {
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	attendance, appErr := services.GetTodayAttendance(userID.(float64))
	if appErr != nil {
		ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": attendance})
}

// GetAttendanceHistory handler for employee
func (h *attendanceHandler) GetAttendanceHistory(ctx *gin.Context) {
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	history, appErr := services.GetAttendanceHistory(userID.(float64))
	if appErr != nil {
		ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": history})
}

// GetAllAttendance handler for admin
func (h *attendanceHandler) GetAllAttendance(ctx *gin.Context) {
	records, appErr := services.GetAllAttendance()
	if appErr != nil {
		ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": records})
}

// CreateManualAttendance handler for admin
func (h *attendanceHandler) CreateManualAttendance(ctx *gin.Context) {
	var input dto.ManualAttendanceRequest
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	attendance, appErr := services.CreateManualAttendance(input)
	if appErr != nil {
		ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Absensi manual berhasil dicatat",
		"data":    attendance,
	})
}

// UpdateAttendance handler for admin
func (h *attendanceHandler) UpdateAttendance(ctx *gin.Context) {
	id := ctx.Param("id")

	var input dto.AttendanceUpdateRequest
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Format data tidak valid"})
		return
	}

	attendance, appErr := services.UpdateAttendance(id, input)
	if appErr != nil {
		ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Data absensi berhasil diperbarui",
		"data":    attendance,
	})
}
