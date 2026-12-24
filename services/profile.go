package services

import (
	"app-netverse/config"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/utils"
	"context"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func UpdateProfile(userID float64, name, phone, address *string) (*models.User, *utils.AppError) {
	q := query.Use(config.DB)
	user, err := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(int64(userID))).First()
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pengguna tidak ditemukan")
	}

	if name != nil {
		user.Name = *name
	}
	if phone != nil {
		user.Phone = *phone
	}
	if address != nil {
		user.Address = address
	}

	if err := q.User.WithContext(context.Background()).Save(user); err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui profil")
	}

	return user, nil
}

func UpdatePassword(userID float64, oldPassword, newPassword string) *utils.AppError {
	q := query.Use(config.DB)
	user, err := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(int64(userID))).First()
	if err != nil {
		return utils.NewAppError(http.StatusNotFound, "Pengguna tidak ditemukan")
	}

	if user.Role != "admin" {
		return utils.NewAppError(http.StatusForbidden, "Fitur ganti password hanya untuk admin")
	}

	if user.Password == nil || bcrypt.CompareHashAndPassword([]byte(*user.Password), []byte(oldPassword)) != nil {
		return utils.NewAppError(http.StatusUnauthorized, "Password lama salah")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return utils.NewAppError(http.StatusInternalServerError, "Gagal mengenkripsi password")
	}

	passwordStr := string(hashedPassword)
	user.Password = &passwordStr

	if err := q.User.WithContext(context.Background()).Save(user); err != nil {
		return utils.NewAppError(http.StatusInternalServerError, "Gagal menyimpan password baru")
	}

	return nil
}
