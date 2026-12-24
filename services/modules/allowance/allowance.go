package allowanceServicesModules

import (
	"app-netverse/database"
	"context"
	"net/http"
	"regexp"

	"app-netverse/config"
	"app-netverse/constants"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/dto"
	"app-netverse/repositories"
	"app-netverse/utils"
	"gorm.io/gen/field"
)

var monthRegex = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

func CreateAllowance(title, description string, amount float64, month, targetType string, userID *uint, createdByID uint) (*dto.Allowance, *utils.AppError) {
	if title == "" {
		return nil, utils.NewAppError(http.StatusBadRequest, "Nama tunjangan/bonus tidak boleh kosong")
	}
	if amount <= 0 {
		return nil, utils.NewAppError(http.StatusBadRequest, "Nominal tunjangan/bonus harus lebih besar dari 0")
	}
	if !monthRegex.MatchString(month) {
		return nil, utils.NewAppError(http.StatusBadRequest, "Format bulan tidak valid, gunakan format YYYY-MM (cth: 2026-09)")
	}
	if targetType != "personal" && targetType != "global" {
		return nil, utils.NewAppError(http.StatusBadRequest, "Target penerima harus berupa 'personal' atau 'global'")
	}

	q := query.Use(config.DB)
	var targetUserID *int64
	if targetType == "personal" {
		if userID == nil || *userID == 0 {
			return nil, utils.NewAppError(http.StatusBadRequest, "Karyawan harus dipilih jika target adalah personal")
		}
		employee, err := q.User.WithContext(context.Background()).
			Where(q.User.ID.Eq(database.IDFromUint(*userID))).First()
		if err != nil {
			return nil, utils.NewAppError(http.StatusNotFound, "Karyawan yang dipilih tidak ditemukan")
		}
		if employee.Role != string(constants.RoleEmployee) {
			return nil, utils.NewAppError(http.StatusBadRequest, "Tunjangan hanya dapat diberikan kepada pengguna dengan role karyawan")
		}
		targetUserID = database.IDPointerFromUint(userID)
	}

	allowance := &models.Allowance{
		Title:       title,
		Description: &description,
		Amount:      amount,
		Month:       month,
		TargetType:  targetType,
		UserID:      targetUserID,
		CreatedByID: database.IDFromUint(createdByID),
	}
	if err := q.Allowance.WithContext(context.Background()).Create(allowance); err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal menyimpan data tunjangan/bonus")
	}
	responses := repositories.AllowanceRepository.WithRelations([]*models.Allowance{allowance})
	return &responses[0], nil
}

func GetAllAllowances(monthFilter string) ([]dto.Allowance, *utils.AppError) {
	q := query.Use(config.DB)
	allowancesQuery := q.Allowance.WithContext(context.Background())
	if monthFilter != "" && monthFilter != "all" {
		allowancesQuery = allowancesQuery.Where(q.Allowance.Month.Eq(monthFilter))
	}
	allowances, err := allowancesQuery.Order(q.Allowance.Month.Desc(), q.Allowance.ID.Desc()).Find()
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil data tunjangan/bonus")
	}
	return repositories.AllowanceRepository.WithRelations(allowances), nil
}

func GetEmployeeAllowances(employeeID uint, monthFilter string) ([]dto.Allowance, *utils.AppError) {
	q := query.Use(config.DB)
	allowancesQuery := q.Allowance.WithContext(context.Background()).Where(field.Or(
		q.Allowance.UserID.Eq(database.IDFromUint(employeeID)),
		q.Allowance.TargetType.Eq("global"),
	))
	if monthFilter != "" && monthFilter != "all" {
		allowancesQuery = allowancesQuery.Where(q.Allowance.Month.Eq(monthFilter))
	}
	allowances, err := allowancesQuery.Order(q.Allowance.Month.Desc(), q.Allowance.ID.Desc()).Find()
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil data tunjangan/bonus karyawan")
	}
	return repositories.AllowanceRepository.WithRelations(allowances), nil
}

func GetAllowanceByID(id string) (*dto.Allowance, *utils.AppError) {
	allowanceID, err := database.ParseID(id)
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Data tunjangan/bonus tidak ditemukan")
	}
	q := query.Use(config.DB)
	allowance, err := q.Allowance.WithContext(context.Background()).Where(q.Allowance.ID.Eq(allowanceID)).First()
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Data tunjangan/bonus tidak ditemukan")
	}
	responses := repositories.AllowanceRepository.WithRelations([]*models.Allowance{allowance})
	return &responses[0], nil
}

func UpdateAllowance(id string, title, description string, amount float64, month, targetType string, userID *uint) (*dto.Allowance, *utils.AppError) {
	allowanceID, err := database.ParseID(id)
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Data tunjangan/bonus tidak ditemukan")
	}

	q := query.Use(config.DB)
	allowance, err := q.Allowance.WithContext(context.Background()).Where(q.Allowance.ID.Eq(allowanceID)).First()
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Data tunjangan/bonus tidak ditemukan")
	}
	if targetType != "personal" && targetType != "global" {
		return nil, utils.NewAppError(http.StatusBadRequest, "Target penerima harus berupa 'personal' atau 'global'")
	}

	var targetUserID *int64
	if targetType == "personal" {
		if userID == nil || *userID == 0 {
			return nil, utils.NewAppError(http.StatusBadRequest, "Karyawan harus dipilih jika target adalah personal")
		}
		employee, err := q.User.WithContext(context.Background()).
			Where(q.User.ID.Eq(database.IDFromUint(*userID))).First()
		if err != nil {
			return nil, utils.NewAppError(http.StatusNotFound, "Karyawan yang dipilih tidak ditemukan")
		}
		if employee.Role != string(constants.RoleEmployee) {
			return nil, utils.NewAppError(http.StatusBadRequest, "Tunjangan hanya dapat diberikan kepada pengguna dengan role karyawan")
		}
		targetUserID = database.IDPointerFromUint(userID)
	}

	allowance.Title = title
	allowance.Description = &description
	allowance.Amount = amount
	allowance.Month = month
	allowance.TargetType = targetType
	allowance.UserID = targetUserID
	if err := q.Allowance.WithContext(context.Background()).Save(allowance); err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui data tunjangan/bonus")
	}
	responses := repositories.AllowanceRepository.WithRelations([]*models.Allowance{allowance})
	return &responses[0], nil
}

func DeleteAllowance(id string) *utils.AppError {
	allowanceID, err := database.ParseID(id)
	if err != nil {
		return utils.NewAppError(http.StatusNotFound, "Data tunjangan/bonus tidak ditemukan")
	}
	q := query.Use(config.DB)
	allowance, err := q.Allowance.WithContext(context.Background()).Where(q.Allowance.ID.Eq(allowanceID)).First()
	if err != nil {
		return utils.NewAppError(http.StatusNotFound, "Data tunjangan/bonus tidak ditemukan")
	}
	if _, err := q.Allowance.WithContext(context.Background()).Delete(allowance); err != nil {
		return utils.NewAppError(http.StatusInternalServerError, "Gagal menghapus data tunjangan/bonus")
	}
	return nil
}
