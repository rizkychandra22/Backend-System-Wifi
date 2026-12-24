package services

import (
	"context"
	"net/http"

	"app-netverse/config"
	"app-netverse/constants"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/dto/modules"
	"app-netverse/utils"
)

func CreateUser(name, phone string, role constants.Role, address *string, registeredByID *uint) (*models.User, *utils.AppError) {
	user := &models.User{
		Name:           name,
		Phone:          phone,
		Role:           string(role),
		Address:        address,
		RegisteredByID: databaseIDPointerFromUint(registeredByID),
	}

	if err := query.Use(config.DB).User.WithContext(context.Background()).Create(user); err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal membuat pengguna")
	}
	return user, nil
}

func GetUsers(employeeID *uint) ([]modules.User, *utils.AppError) {
	q := query.Use(config.DB)
	usersQuery := q.User.WithContext(context.Background())
	if employeeID != nil {
		usersQuery = usersQuery.Where(
			q.User.Role.Eq(string(constants.RoleCustomer)),
			q.User.RegisteredByID.Eq(databaseIDFromUint(*employeeID)),
		)
	}

	users, err := usersQuery.Find()
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil data pengguna")
	}
	return attachRegisteredBy(q, users), nil
}

func GetAdminContact() (*models.User, *utils.AppError) {
	q := query.Use(config.DB)
	admin, err := q.User.WithContext(context.Background()).
		Where(q.User.Role.Eq(string(constants.RoleAdmin))).First()
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Admin tidak ditemukan")
	}
	return admin, nil
}

func GetUserByID(id string, employeeID *uint) (*modules.User, *utils.AppError) {
	userID, err := parseDatabaseID(id)
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pengguna tidak ditemukan")
	}

	q := query.Use(config.DB)
	usersQuery := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(userID))
	if employeeID != nil {
		usersQuery = usersQuery.Where(
			q.User.Role.Eq(string(constants.RoleCustomer)),
			q.User.RegisteredByID.Eq(databaseIDFromUint(*employeeID)),
		)
	}
	user, err := usersQuery.First()
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pengguna tidak ditemukan")
	}
	users := attachRegisteredBy(q, []*models.User{user})
	return &users[0], nil
}

func UpdateUser(id string, name, phone *string, role *constants.Role, address *string, employeeID *uint) (*models.User, *utils.AppError) {
	userID, err := parseDatabaseID(id)
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pengguna tidak ditemukan")
	}

	q := query.Use(config.DB)
	user, err := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(userID)).First()
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pengguna tidak ditemukan")
	}

	if employeeID != nil && (user.RegisteredByID == nil || *user.RegisteredByID != databaseIDFromUint(*employeeID)) {
		return nil, utils.NewAppError(http.StatusForbidden, "Anda tidak memiliki akses untuk mengubah pelanggan ini")
	}

	if name != nil {
		user.Name = *name
	}
	if phone != nil {
		user.Phone = *phone
	}
	if role != nil {
		user.Role = string(*role)
	}
	if address != nil {
		user.Address = address
	}
	if err := q.User.WithContext(context.Background()).Save(user); err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui pengguna")
	}
	return user, nil
}

func DeleteUser(id string) *utils.AppError {
	userID, err := parseDatabaseID(id)
	if err != nil {
		return utils.NewAppError(http.StatusNotFound, "Pengguna tidak ditemukan")
	}

	q := query.Use(config.DB)
	result, err := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(userID)).Delete()
	if err != nil {
		return utils.NewAppError(http.StatusInternalServerError, "Gagal menghapus pengguna")
	}
	if result.RowsAffected == 0 {
		return utils.NewAppError(http.StatusNotFound, "Pengguna tidak ditemukan")
	}
	return nil
}

func ResetUserIP(id string) *utils.AppError {
	userID, err := parseDatabaseID(id)
	if err != nil {
		return utils.NewAppError(http.StatusNotFound, "Pengguna tidak ditemukan")
	}

	q := query.Use(config.DB)
	user, err := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(userID)).First()
	if err != nil {
		return utils.NewAppError(http.StatusNotFound, "Pengguna tidak ditemukan")
	}
	user.DeviceID = nil
	if err := q.User.WithContext(context.Background()).Save(user); err != nil {
		return utils.NewAppError(http.StatusInternalServerError, "Gagal me-reset IP pengguna")
	}
	return nil
}

func attachRegisteredBy(q *query.Query, users []*models.User) []modules.User {
	registeredByIDs := make([]int64, 0, len(users))
	for _, user := range users {
		if user.RegisteredByID != nil {
			registeredByIDs = append(registeredByIDs, *user.RegisteredByID)
		}
	}

	registeredBy := make(map[int64]*models.User, len(registeredByIDs))
	if len(registeredByIDs) > 0 {
		employees, err := q.User.WithContext(context.Background()).Where(q.User.ID.In(registeredByIDs...)).Find()
		if err == nil {
			for _, employee := range employees {
				registeredBy[employee.ID] = employee
			}
		}
	}

	result := make([]modules.User, 0, len(users))
	for _, user := range users {
		response := modules.User{User: *user}
		if user.RegisteredByID != nil {
			response.RegisteredBy = registeredBy[*user.RegisteredByID]
		}
		result = append(result, response)
	}
	return result
}
