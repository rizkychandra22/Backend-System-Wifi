package services

import (
	"net/http"
	"system-wifi/config"
	"system-wifi/database/models"
	"system-wifi/utils"
)

func CreateUser(name, phone string, role models.Role, address *string, registeredByID *uint) (*models.User, *utils.AppError) {
	user := models.User{
		Name:           name,
		Phone:          phone,
		Role:           role,
		Address:        address,
		RegisteredByID: registeredByID,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal membuat pengguna")
	}

	return &user, nil
}

func GetUsers(employeeID *uint) ([]models.User, *utils.AppError) {
	var users []models.User
	query := config.DB.Preload("RegisteredBy")

	if employeeID != nil {
		query = query.Where("role = ? AND registered_by_id = ?", models.RoleCustomer, *employeeID)
	}

	if err := query.Find(&users).Error; err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil data pengguna")
	}
	return users, nil
}

func GetAdminContact() (*models.User, *utils.AppError) {
	var admin models.User
	if err := config.DB.Where("role = ?", models.RoleAdmin).First(&admin).Error; err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Admin tidak ditemukan")
	}
	return &admin, nil
}

func GetUserByID(id string, employeeID *uint) (*models.User, *utils.AppError) {
	var user models.User
	query := config.DB.Preload("RegisteredBy")
	if employeeID != nil {
		query = query.Where("role = ? AND registered_by_id = ?", models.RoleCustomer, *employeeID)
	}
	if err := query.First(&user, id).Error; err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pengguna tidak ditemukan")
	}
	return &user, nil
}

func UpdateUser(id string, name, phone *string, role *models.Role, address *string, employeeID *uint) (*models.User, *utils.AppError) {
	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pengguna tidak ditemukan")
	}

	if employeeID != nil {
		if user.RegisteredByID == nil || *user.RegisteredByID != *employeeID {
			return nil, utils.NewAppError(http.StatusForbidden, "Anda tidak memiliki akses untuk mengubah pelanggan ini")
		}
	}

	if name != nil {
		user.Name = *name
	}
	if phone != nil {
		user.Phone = *phone
	}
	if role != nil {
		user.Role = *role
	}
	if address != nil {
		user.Address = address
	}
	if err := config.DB.Save(&user).Error; err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui pengguna")
	}

	return &user, nil
}

func DeleteUser(id string) *utils.AppError {
	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		return utils.NewAppError(http.StatusNotFound, "Pengguna tidak ditemukan")
	}

	if err := config.DB.Delete(&user).Error; err != nil {
		return utils.NewAppError(http.StatusInternalServerError, "Gagal menghapus pengguna")
	}

	return nil
}

func ResetUserIP(id string) *utils.AppError {
	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		return utils.NewAppError(http.StatusNotFound, "Pengguna tidak ditemukan")
	}

	user.DeviceID = nil
	if err := config.DB.Save(&user).Error; err != nil {
		return utils.NewAppError(http.StatusInternalServerError, "Gagal me-reset IP pengguna")
	}

	return nil
}
