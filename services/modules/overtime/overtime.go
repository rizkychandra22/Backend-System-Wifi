package overtimeServicesModules

import (
	"app-netverse/database"
	"context"
	"math"
	"net/http"
	"time"

	"app-netverse/config"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/dto"
	"app-netverse/utils"
)

func CreateOvertime(userID uint, title, description, date string, startTime, endTime time.Time) (*dto.Overtime, *utils.AppError) {
	durationMinutes := endTime.Sub(startTime).Minutes()
	if durationMinutes < 0 {
		return nil, utils.NewAppError(http.StatusBadRequest, "Waktu selesai harus lebih besar dari waktu mulai")
	}
	price := math.Round((durationMinutes / 60.0) * 5000.0)
	descriptionValue := description
	startTimeValue := startTime
	endTimeValue := endTime

	overtime := &models.Overtime{
		UserID:      database.IDFromUint(userID),
		Title:       title,
		Description: &descriptionValue,
		Date:        date,
		StartTime:   &startTimeValue,
		EndTime:     &endTimeValue,
		Price:       price,
	}
	q := query.Use(config.DB)
	if err := q.Overtime.WithContext(context.Background()).Create(overtime); err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mencatat lembur")
	}
	return attachOvertimeUser(q, overtime), nil
}

func GetAllOvertimes() ([]dto.Overtime, *utils.AppError) {
	q := query.Use(config.DB)
	overtimes, err := q.Overtime.WithContext(context.Background()).
		Order(q.Overtime.Date.Desc(), q.Overtime.StartTime.Desc()).Find()
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil data lembur")
	}
	return attachOvertimeUsers(q, overtimes), nil
}

func GetUserOvertimes(userID uint) ([]dto.Overtime, *utils.AppError) {
	q := query.Use(config.DB)
	overtimes, err := q.Overtime.WithContext(context.Background()).
		Where(q.Overtime.UserID.Eq(database.IDFromUint(userID))).
		Order(q.Overtime.Date.Desc(), q.Overtime.StartTime.Desc()).Find()
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil data lembur")
	}
	return attachOvertimeUsers(q, overtimes), nil
}

func GetOvertimeByID(id string) (*dto.Overtime, *utils.AppError) {
	overtimeID, err := database.ParseID(id)
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Data lembur tidak ditemukan")
	}
	q := query.Use(config.DB)
	overtime, err := q.Overtime.WithContext(context.Background()).Where(q.Overtime.ID.Eq(overtimeID)).First()
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Data lembur tidak ditemukan")
	}
	return attachOvertimeUser(q, overtime), nil
}

func UpdateOvertime(id string, title, description, date string, startTime, endTime time.Time, userID uint) (*dto.Overtime, *utils.AppError) {
	overtimeID, err := database.ParseID(id)
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Data lembur tidak ditemukan")
	}
	q := query.Use(config.DB)
	overtime, err := q.Overtime.WithContext(context.Background()).Where(q.Overtime.ID.Eq(overtimeID)).First()
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Data lembur tidak ditemukan")
	}

	durationMinutes := endTime.Sub(startTime).Minutes()
	if durationMinutes < 0 {
		return nil, utils.NewAppError(http.StatusBadRequest, "Waktu selesai harus lebih besar dari waktu mulai")
	}
	startTimeValue := startTime
	endTimeValue := endTime
	overtime.Title = title
	overtime.Description = &description
	overtime.Date = date
	overtime.StartTime = &startTimeValue
	overtime.EndTime = &endTimeValue
	overtime.Price = math.Round((durationMinutes / 60.0) * 5000.0)
	overtime.UserID = database.IDFromUint(userID)

	if err := q.Overtime.WithContext(context.Background()).Save(overtime); err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui data lembur")
	}
	return attachOvertimeUser(q, overtime), nil
}

func DeleteOvertime(id string) *utils.AppError {
	overtimeID, err := database.ParseID(id)
	if err != nil {
		return utils.NewAppError(http.StatusNotFound, "Data lembur tidak ditemukan")
	}
	q := query.Use(config.DB)
	overtime, err := q.Overtime.WithContext(context.Background()).Where(q.Overtime.ID.Eq(overtimeID)).First()
	if err != nil {
		return utils.NewAppError(http.StatusNotFound, "Data lembur tidak ditemukan")
	}
	if _, err := q.Overtime.WithContext(context.Background()).Delete(overtime); err != nil {
		return utils.NewAppError(http.StatusInternalServerError, "Gagal menghapus data lembur")
	}
	return nil
}

func attachOvertimeUsers(q *query.Query, overtimes []*models.Overtime) []dto.Overtime {
	userIDs := make([]int64, 0, len(overtimes))
	for _, overtime := range overtimes {
		userIDs = append(userIDs, overtime.UserID)
	}
	usersByID := make(map[int64]*models.User, len(userIDs))
	if len(userIDs) > 0 {
		users, err := q.User.WithContext(context.Background()).Where(q.User.ID.In(userIDs...)).Find()
		if err == nil {
			for _, user := range users {
				usersByID[user.ID] = user
			}
		}
	}

	result := make([]dto.Overtime, 0, len(overtimes))
	for _, overtime := range overtimes {
		result = append(result, dto.Overtime{Overtime: *overtime, User: usersByID[overtime.UserID]})
	}
	return result
}

func attachOvertimeUser(q *query.Query, overtime *models.Overtime) *dto.Overtime {
	users := attachOvertimeUsers(q, []*models.Overtime{overtime})
	return &users[0]
}
