package allowanceHandlersModules

import (
	"app-netverse/constants"
	"app-netverse/dto"
	"app-netverse/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

var AllowanceHandler = &allowanceHandler{}

type allowanceHandler struct{}

func (h *allowanceHandler) CreateAllowance(ctx *gin.Context) {
	userRole, _ := ctx.Get("userRole")
	if userRole != string(constants.RoleAdmin) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Hanya admin yang dapat menambahkan tunjangan/bonus"})
		return
	}

	var input dto.AllowanceRequest
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data input tidak valid"})
		return
	}

	userIDVal, _ := ctx.Get("userID")
	adminID := uint(userIDVal.(float64))

	allowance, appErr := services.CreateAllowance(
		input.Title,
		input.Description,
		input.Amount,
		input.Month,
		input.TargetType,
		input.UserID,
		adminID,
	)

	if appErr != nil {
		ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Berhasil menambahkan tunjangan/bonus karyawan",
		"data":    allowance,
	})
}

func (h *allowanceHandler) GetAllowances(ctx *gin.Context) {
	userRole, _ := ctx.Get("userRole")
	userIDVal, _ := ctx.Get("userID")
	userID := uint(userIDVal.(float64))
	monthFilter := ctx.Query("month")

	if userRole == string(constants.RoleAdmin) {
		allowances, appErr := services.GetAllAllowances(monthFilter)
		if appErr != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data tunjangan/bonus"})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"data": allowances})
		return
	}

	if userRole == string(constants.RoleEmployee) {
		allowances, appErr := services.GetEmployeeAllowances(userID, monthFilter)
		if appErr != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil data tunjangan/bonus"})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"data": allowances})
		return
	}

	ctx.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak"})
}

func (h *allowanceHandler) GetAllowance(ctx *gin.Context) {
	id := ctx.Param("id")
	allowance, appErr := services.GetAllowanceByID(id)
	if appErr != nil {
		ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	userRole, _ := ctx.Get("userRole")
	userIDVal, _ := ctx.Get("userID")
	userID := uint(userIDVal.(float64))

	// Jika employee, hanya boleh lihat jika global atau milik sendiri
	if userRole == string(constants.RoleEmployee) {
		if allowance.TargetType == "personal" && (allowance.UserID == nil || *allowance.UserID != int64(userID)) {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "Akses ditolak"})
			return
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"data": allowance,
	})
}

func (h *allowanceHandler) UpdateAllowance(ctx *gin.Context) {
	userRole, _ := ctx.Get("userRole")
	if userRole != string(constants.RoleAdmin) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Hanya admin yang dapat mengubah tunjangan/bonus"})
		return
	}

	var input dto.AllowanceRequest
	if err := ctx.ShouldBindJSON(&input); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Data input tidak valid"})
		return
	}

	id := ctx.Param("id")
	allowance, appErr := services.UpdateAllowance(
		id,
		input.Title,
		input.Description,
		input.Amount,
		input.Month,
		input.TargetType,
		input.UserID,
	)

	if appErr != nil {
		ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Berhasil memperbarui data tunjangan/bonus",
		"data":    allowance,
	})
}

func (h *allowanceHandler) DeleteAllowance(ctx *gin.Context) {
	userRole, _ := ctx.Get("userRole")
	if userRole != string(constants.RoleAdmin) {
		ctx.JSON(http.StatusForbidden, gin.H{"error": "Hanya admin yang dapat menghapus tunjangan/bonus"})
		return
	}

	id := ctx.Param("id")
	if appErr := services.DeleteAllowance(id); appErr != nil {
		ctx.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Berhasil menghapus data tunjangan/bonus",
	})
}
