package userHandlersModules

import (
	"app-netverse/constants"
	"app-netverse/dto"
	"app-netverse/services"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

var UserHandler = &userHandlers{}

type userHandlers struct{}

// Create User (Admin only)
func (h *userHandlers) CreateUser(c *gin.Context) {
	var input dto.UserCreateRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userIDClaim, _ := c.Get("userID")
	userID := uint(userIDClaim.(float64))

	userRoleClaim, _ := c.Get("userRole")
	userRole := userRoleClaim.(string)

	if userRole == string(constants.RoleEmployee) {
		input.Role = constants.RoleCustomer // Employee hanya bisa membuat customer
	}

	user, appErr := services.CreateUser(input.Name, input.Phone, input.Role, input.Address, &userID)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Pengguna berhasil dibuat", "data": user})
}

// Get all users
func (h *userHandlers) GetUsers(c *gin.Context) {
	userRoleClaim, _ := c.Get("userRole")
	userRole := userRoleClaim.(string)

	var employeeID *uint
	if userRole == string(constants.RoleEmployee) {
		userIDClaim, _ := c.Get("userID")
		id := uint(userIDClaim.(float64))
		employeeID = &id
	}

	users, appErr := services.GetUsers(employeeID)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": users})
}

// Get admin contact
func (h *userHandlers) GetAdminContact(c *gin.Context) {
	admin, appErr := services.GetAdminContact()
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	// Hanya return nama dan phone number untuk privasi
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"name": admin.Name, "phone": admin.Phone}})
}

// Get user by ID
func (h *userHandlers) GetUserByID(c *gin.Context) {
	userRoleClaim, _ := c.Get("userRole")
	userRole := userRoleClaim.(string)

	var employeeID *uint
	if userRole == string(constants.RoleEmployee) {
		userIDClaim, _ := c.Get("userID")
		id := uint(userIDClaim.(float64))
		employeeID = &id
	}

	user, appErr := services.GetUserByID(c.Param("id"), employeeID)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": user})
}

// Update User
func (h *userHandlers) UpdateUser(c *gin.Context) {
	var input dto.UserUpdateRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userRoleClaim, _ := c.Get("userRole")
	userRole := userRoleClaim.(string)

	var employeeID *uint
	if userRole == string(constants.RoleEmployee) {
		userIDClaim, _ := c.Get("userID")
		id := uint(userIDClaim.(float64))
		employeeID = &id

		// Karyawan tidak bisa mengubah role
		custRole := constants.RoleCustomer
		input.Role = &custRole
	}

	user, appErr := services.UpdateUser(c.Param("id"), input.Name, input.Phone, input.Role, input.Address, employeeID)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Pengguna berhasil diperbarui", "data": user})
}

// Delete User
func (h *userHandlers) DeleteUser(c *gin.Context) {
	appErr := services.DeleteUser(c.Param("id"))
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Pengguna berhasil dihapus"})
}

// Reset User IP (Admin only) - Digunakan jika device pengguna hilang/rusak
func (h *userHandlers) ResetUserIP(c *gin.Context) {
	appErr := services.ResetUserIP(c.Param("id"))
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "IP Pengguna berhasil di-reset. Pengguna sekarang dapat login dari perangkat baru."})
}

func (h *userHandlers) GetCustomerSubscription(c *gin.Context) {
	customerID := c.Param("id")

	userRoleClaim, exists := c.Get("userRole")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}
	userRole := userRoleClaim.(string)

	if userRole == string(constants.RoleCustomer) {
		userIDClaim, _ := c.Get("userID")
		userID := uint(userIDClaim.(float64))
		if fmt.Sprintf("%d", userID) != customerID {
			c.JSON(http.StatusForbidden, gin.H{"error": "You can only view your own subscription"})
			return
		}
	}

	subscription, appErr := services.GetSubscriptionByCustomerID(customerID)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": subscription})
}

func (h *userHandlers) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var input dto.ProfileUpdateRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, appErr := services.UpdateProfile(userID.(float64), input.Name, input.Phone, input.Address)
	if appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Profil berhasil diperbarui", "data": user})
}

func (h *userHandlers) UpdatePassword(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var input dto.PasswordUpdateRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if appErr := services.UpdatePassword(userID.(float64), input.OldPassword, input.NewPassword); appErr != nil {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Password berhasil diubah"})
}
