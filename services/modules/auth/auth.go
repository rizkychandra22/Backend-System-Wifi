package authServicesModules

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"app-netverse/config"
	"app-netverse/constants"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/utils"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gen/field"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func Login(phone string, password *string, deviceID string) (map[string]interface{}, *utils.AppError) {
	phone = strings.TrimSpace(phone)
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return nil, utils.NewAppError(http.StatusBadRequest, "ID perangkat diperlukan untuk login")
	}

	q := query.Use(config.DB)
	ctx := context.Background()
	deviceLockout, err := q.DeviceLockout.WithContext(ctx).Where(q.DeviceLockout.DeviceID.Eq(deviceID)).First()
	if err == nil && deviceLockout.LockedUntil != nil && deviceLockout.LockedUntil.After(time.Now()) {
		return nil, utils.NewAppError(http.StatusForbidden, "Perangkat ini diblokir selama 24 jam karena percobaan login admin dari perangkat karyawan atau pelanggan.")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa status perangkat login")
	}

	user, err := q.User.WithContext(ctx).Where(q.User.Phone.Eq(phone)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, utils.NewAppError(http.StatusUnauthorized, "Nomor telepon tidak terdaftar")
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa data login")
	}

	switch user.Role {
	case string(constants.RoleAdmin):
		_, deviceOwnerErr := q.User.WithContext(ctx).
			Where(q.User.DeviceID.Eq(deviceID), q.User.Role.In(string(constants.RoleEmployee), string(constants.RoleCustomer))).
			First()
		if deviceOwnerErr == nil {
			now := time.Now().Add(24 * time.Hour)
			lockout := &models.DeviceLockout{DeviceID: deviceID, LockedUntil: &now}
			if err := q.DeviceLockout.WithContext(ctx).
				Clauses(clause.OnConflict{
					Columns:   []clause.Column{{Name: "device_id"}},
					DoUpdates: clause.AssignmentColumns([]string{"locked_until", "updated_at"}),
				}).Create(lockout); err != nil {
				return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memblokir perangkat login")
			}
			return nil, utils.NewAppError(http.StatusForbidden, "Perangkat ini diblokir selama 24 jam karena mencoba login ke akun admin.")
		}
		if !errors.Is(deviceOwnerErr, gorm.ErrRecordNotFound) {
			return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa kepemilikan perangkat")
		}

		if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
			return nil, utils.NewAppError(http.StatusForbidden, "Akun terkunci karena terlalu banyak percobaan salah. Coba lagi dalam 30 menit.")
		}
		if password == nil || *password == "" {
			return nil, utils.NewAppErrorWithData(http.StatusPreconditionRequired, "Password diperlukan untuk akun Admin", map[string]interface{}{"requires_password": true})
		}

		passwordInvalid := user.Password == nil || bcrypt.CompareHashAndPassword([]byte(*user.Password), []byte(*password)) != nil
		if passwordInvalid {
			attempts := int64(0)
			if user.FailedLoginAttempts != nil {
				attempts = *user.FailedLoginAttempts
			}
			attempts++
			if attempts >= 5 {
				lockedTime := time.Now().Add(30 * time.Minute)
				user.LockedUntil = &lockedTime
				attempts = 0
			}
			user.FailedLoginAttempts = &attempts
			if err := q.User.WithContext(ctx).Save(user); err != nil {
				return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui status login admin")
			}
			if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
				return nil, utils.NewAppError(http.StatusForbidden, "Terlalu banyak percobaan salah. Akun terkunci selama 30 menit.")
			}
			return nil, utils.NewAppError(http.StatusUnauthorized, "Password salah")
		}

		attempts := int64(0)
		user.FailedLoginAttempts = &attempts
		user.LockedUntil = nil
		if err := q.User.WithContext(ctx).Save(user); err != nil {
			return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui status login admin")
		}

	case string(constants.RoleEmployee):
		if user.DeviceID == nil || strings.TrimSpace(*user.DeviceID) == "" {
			result, err := q.User.WithContext(ctx).
				Where(q.User.ID.Eq(user.ID), field.Or(q.User.DeviceID.IsNull(), q.User.DeviceID.Eq(""))).
				UpdateSimple(q.User.DeviceID.Value(deviceID))
			if err != nil {
				return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengunci perangkat karyawan")
			}
			if result.RowsAffected == 0 {
				user, err = q.User.WithContext(ctx).Where(q.User.ID.Eq(user.ID)).First()
				if err != nil {
					return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa perangkat karyawan")
				}
				if user.DeviceID == nil || strings.TrimSpace(*user.DeviceID) != deviceID {
					return nil, utils.NewAppError(http.StatusForbidden, "Akun karyawan ini sudah terdaftar di device lain. Silakan hubungi Admin.")
				}
			}
			user.DeviceID = &deviceID
		} else if strings.TrimSpace(*user.DeviceID) != deviceID {
			return nil, utils.NewAppError(http.StatusForbidden, "Akun karyawan ini sudah terdaftar di device lain. Silakan hubungi Admin.")
		}

	case string(constants.RoleCustomer):
		if user.DeviceID == nil || strings.TrimSpace(*user.DeviceID) != deviceID {
			user.DeviceID = &deviceID
			if err := q.User.WithContext(ctx).Save(user); err != nil {
				return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui perangkat pelanggan")
			}
		}

	default:
		return nil, utils.NewAppError(http.StatusUnauthorized, "Kredensial login tidak valid")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    user.ID,
		"name":  user.Name,
		"role":  user.Role,
		"phone": user.Phone,
		"exp":   time.Now().Add(time.Hour * 3).Unix(),
	})
	jwtSecret, err := config.JWTSecret()
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Konfigurasi JWT tidak valid")
	}
	tokenString, err := token.SignedString(jwtSecret)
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
