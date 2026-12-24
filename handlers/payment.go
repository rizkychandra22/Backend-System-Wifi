package handlers

import (
	"app-netverse/constants"
	"app-netverse/services"
	"app-netverse/utils"
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func CreatePayment(c *gin.Context) {
	var input struct {
		CustomerID    uint   `json:"customer_id" binding:"required"`
		WifiPackageID uint   `json:"wifi_package_id" binding:"required"`
		PaymentMethod string `json:"payment_method" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userIDClaim, _ := c.Get("userID")
	userID := uint(userIDClaim.(float64))

	payment, appErr := services.CreatePayment(input.CustomerID, input.WifiPackageID, userID, input.PaymentMethod)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Pembayaran berhasil dicatat", "data": payment})
}

func GetCurrentBill(c *gin.Context) {
	userIDClaim, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	bill, appErr := services.GetCurrentBill(uint(userIDClaim.(float64)))
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": bill})
}

func CreatePaymentSubmission(c *gin.Context) {
	userIDClaim, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	maxRequestSize := utils.MaxPaymentProofSize + (64 << 10)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestSize)
	if err := c.Request.ParseMultipartForm(maxRequestSize); err != nil {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "Upload bukti maksimal 5 MB"})
		return
	}
	defer func() {
		if c.Request.MultipartForm != nil {
			_ = c.Request.MultipartForm.RemoveAll()
		}
	}()

	proofHeader, err := c.FormFile("proof")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File bukti pembayaran wajib diunggah"})
		return
	}
	proofPath, err := utils.SavePaymentProof(proofHeader)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	submission, appErr := services.CreatePaymentSubmission(uint(userIDClaim.(float64)), c.PostForm("payment_method"), proofPath)
	if appErr != nil {
		_ = utils.RemovePaymentProof(proofPath)
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Bukti pembayaran berhasil dikirim untuk diperiksa", "data": submission})
}

func GetPaymentSubmissions(c *gin.Context) {
	userIDClaim, userExists := c.Get("userID")
	userRoleClaim, roleExists := c.Get("userRole")
	if !userExists || !roleExists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	submissions, appErr := services.GetPaymentSubmissions(c.Query("status"), uint(userIDClaim.(float64)), userRoleClaim.(string))
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": submissions})
}

func GetPaymentSubmissionProof(c *gin.Context) {
	userIDClaim, userExists := c.Get("userID")
	userRoleClaim, roleExists := c.Get("userRole")
	if !userExists || !roleExists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	proofPath, appErr := services.GetPaymentSubmissionProofPath(c.Param("id"), uint(userIDClaim.(float64)), userRoleClaim.(string))
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}
	absolutePath, err := utils.PaymentProofAbsolutePath(proofPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Path bukti pembayaran tidak valid"})
		return
	}
	if _, err := os.Stat(absolutePath); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "File bukti pembayaran tidak ditemukan"})
		return
	}
	c.Header("Content-Type", utils.PaymentProofContentType(proofPath))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Disposition", "inline")
	c.File(absolutePath)
}

func ReviewPaymentSubmission(c *gin.Context) {
	var input struct {
		Status          string `json:"status" binding:"required"`
		RejectionReason string `json:"rejection_reason"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status review wajib diisi"})
		return
	}

	userIDClaim, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	userRoleClaim, roleExists := c.Get("userRole")
	if !roleExists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	submission, appErr := services.ReviewPaymentSubmission(c.Param("id"), uint(userIDClaim.(float64)), userRoleClaim.(string), input.Status, input.RejectionReason)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Pengajuan pembayaran berhasil diproses", "data": submission})
}

func GetCustomerPayments(c *gin.Context) {
	userRoleClaim, exists := c.Get("userRole")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	userRole := userRoleClaim.(string)

	if userRole == string(constants.RoleCustomer) {
		userIDClaim, _ := c.Get("userID")
		userID := uint(userIDClaim.(float64))

		if fmt.Sprintf("%d", userID) != c.Param("customer_id") {
			c.JSON(http.StatusForbidden, gin.H{"error": "You can only view your own payments"})
			return
		}
	}

	payments, appErr := services.GetCustomerPayments(c.Param("customer_id"))
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": payments})
}

func GetAllPayments(c *gin.Context) {
	payments, appErr := services.GetAllPayments()
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": payments})
}

func UpdatePayment(c *gin.Context) {
	var input struct {
		CustomerID    uint   `json:"customer_id" binding:"required"`
		WifiPackageID uint   `json:"wifi_package_id" binding:"required"`
		PaymentMethod string `json:"payment_method" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	paymentID := c.Param("id")
	payment, appErr := services.UpdatePayment(paymentID, input.CustomerID, input.WifiPackageID, input.PaymentMethod)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Pembayaran berhasil diperbarui", "data": payment})
}

func DeletePayment(c *gin.Context) {
	paymentID := c.Param("id")
	appErr := services.DeletePayment(paymentID)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Pembayaran berhasil dihapus"})
}
