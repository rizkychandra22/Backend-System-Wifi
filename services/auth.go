package services

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"system-wifi/config"
	"system-wifi/database/models"
	"system-wifi/utils"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func Login(phone string, password *string, deviceID string) (map[string]interface{}, *utils.AppError) {
	phone = strings.TrimSpace(phone)
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return nil, utils.NewAppError(http.StatusBadRequest, "ID perangkat diperlukan untuk login")
	}

	var deviceLockout models.DeviceLockout
	if err := config.DB.Where("device_id = ?", deviceID).First(&deviceLockout).Error; err == nil {
		if deviceLockout.LockedUntil.After(time.Now()) {
			return nil, utils.NewAppError(http.StatusForbidden, "Perangkat ini diblokir selama 24 jam karena percobaan login admin dari perangkat karyawan atau pelanggan.")
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa status perangkat login")
	}

	var user models.User
	if err := config.DB.Where("phone = ?", phone).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, utils.NewAppError(http.StatusUnauthorized, "Nomor telepon tidak terdaftar")
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa data login")
	}

	switch user.Role {
	case models.RoleAdmin:
		// Perangkat yang sudah tercatat sebagai perangkat karyawan/pelanggan tidak boleh mencoba login admin.
		var registeredUser models.User
		deviceOwnerErr := config.DB.
			Select("id").
			Where("device_id = ? AND role IN ?", deviceID, []models.Role{models.RoleEmployee, models.RoleCustomer}).
			First(&registeredUser).Error
		if deviceOwnerErr == nil {
			now := time.Now()
			lockout := models.DeviceLockout{
				DeviceID:    deviceID,
				LockedUntil: now.Add(24 * time.Hour),
			}
			if err := config.DB.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "device_id"}},
				DoUpdates: clause.AssignmentColumns([]string{"locked_until", "updated_at"}),
			}).Create(&lockout).Error; err != nil {
				return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memblokir perangkat login")
			}
			return nil, utils.NewAppError(http.StatusForbidden, "Perangkat ini diblokir selama 24 jam karena mencoba login ke akun admin.")
		}
		if !errors.Is(deviceOwnerErr, gorm.ErrRecordNotFound) {
			return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa kepemilikan perangkat")
		}

		// Cek status terkunci akun admin
		if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
			return nil, utils.NewAppError(http.StatusForbidden, "Akun terkunci karena terlalu banyak percobaan salah. Coba lagi dalam 30 menit.")
		}

		// Cek Password kosong
		if password == nil || *password == "" {
			return nil, utils.NewAppErrorWithData(http.StatusPreconditionRequired, "Password diperlukan untuk akun Admin", map[string]interface{}{"requires_password": true})
		}

		// Validasi Password
		if user.Password == nil || bcrypt.CompareHashAndPassword([]byte(*user.Password), []byte(*password)) != nil {
			user.FailedLoginAttempts++
			if user.FailedLoginAttempts >= 5 {
				lockedTime := time.Now().Add(30 * time.Minute)
				user.LockedUntil = &lockedTime
				user.FailedLoginAttempts = 0
				if err := config.DB.Save(&user).Error; err != nil {
					return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui status login admin")
				}
				return nil, utils.NewAppError(http.StatusForbidden, "Terlalu banyak percobaan salah. Akun terkunci selama 30 menit.")
			}
			if err := config.DB.Save(&user).Error; err != nil {
				return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui status login admin")
			}
			return nil, utils.NewAppError(http.StatusUnauthorized, "Password salah")
		}

		// Benar password
		user.FailedLoginAttempts = 0
		user.LockedUntil = nil
		if err := config.DB.Save(&user).Error; err != nil {
			return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui status login admin")
		}

	case models.RoleEmployee:
		// Device Lock Logic: Hanya untuk Karyawan (employee) guna menghindari kecurangan absen
		deviceID = strings.TrimSpace(deviceID)
		if deviceID == "" {
			return nil, utils.NewAppError(http.StatusBadRequest, "ID perangkat diperlukan untuk login karyawan")
		}
		if user.DeviceID == nil || strings.TrimSpace(*user.DeviceID) == "" {
			// Bind only if still unbound so simultaneous first logins cannot replace each other's device.
			result := config.DB.Model(&models.User{}).
				Where("id = ? AND (device_id IS NULL OR device_id = '')", user.ID).
				Update("device_id", deviceID)
			if result.Error != nil {
				return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengunci perangkat karyawan")
			}
			if result.RowsAffected == 0 {
				if err := config.DB.First(&user, user.ID).Error; err != nil {
					return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa perangkat karyawan")
				}
				if user.DeviceID == nil || strings.TrimSpace(*user.DeviceID) != deviceID {
					return nil, utils.NewAppError(http.StatusForbidden, "Akun karyawan ini sudah terdaftar di device lain. Silakan hubungi Admin.")
				}
			}
			user.DeviceID = &deviceID
		} else if strings.TrimSpace(*user.DeviceID) != deviceID {
			// Device mismatch, block login
			return nil, utils.NewAppError(http.StatusForbidden, "Akun karyawan ini sudah terdaftar di device lain. Silakan hubungi Admin.")
		}

	case models.RoleCustomer:
		// Catat perangkat terakhir pelanggan, tetapi selalu izinkan pergantian perangkat.
		deviceID = strings.TrimSpace(deviceID)
		if deviceID == "" {
			return nil, utils.NewAppError(http.StatusBadRequest, "ID perangkat diperlukan untuk login pelanggan")
		}
		if user.DeviceID == nil || strings.TrimSpace(*user.DeviceID) != deviceID {
			user.DeviceID = &deviceID
			if err := config.DB.Model(&user).Update("device_id", deviceID).Error; err != nil {
				return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui perangkat pelanggan")
			}
		}

	default:
		return nil, utils.NewAppError(http.StatusUnauthorized, "Kredensial login tidak valid")
	}

	// Generate JWT Token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    user.ID,
		"name":  user.Name,
		"role":  user.Role,
		"phone": user.Phone,
		"exp":   time.Now().Add(time.Hour * 3).Unix(), // 3 hours expiration
	})

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, utils.NewAppError(http.StatusInternalServerError, "JWT_SECRET belum dikonfigurasi")
	}

	tokenString, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal membuat token")
	}

	return map[string]interface{}{
		"message": "Login berhasil",
		"token":   tokenString,
		"user": map[string]interface{}{
			"id":      user.ID,
			"name":    user.Name,
			"phone":   user.Phone,
			"role":    user.Role,
			"address": user.Address,
		},
	}, nil
}
