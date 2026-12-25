package attendanceRepositoriesModules

import (
	"context"

	"app-netverse/config"
	"app-netverse/constants"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/dto"
)

type attendanceRepository struct{}

var AttendanceRepository = &attendanceRepository{}

func (r *attendanceRepository) WithUsers(attendances []*models.Attendance) []dto.Attendance {
	ids := make([]int64, 0, len(attendances))
	for _, attendance := range attendances {
		if attendance != nil && attendance.UserID != nil {
			ids = append(ids, *attendance.UserID)
		}
	}
	usersByID := make(map[int64]*models.User, len(ids))
	if len(ids) > 0 {
		q := query.Use(config.DB)
		users, err := q.User.WithContext(context.Background()).Where(q.User.ID.In(ids...)).Find()
		if err == nil {
			for _, user := range users {
				usersByID[user.ID] = user
			}
		}
	}

	result := make([]dto.Attendance, 0, len(attendances))
	for _, attendance := range attendances {
		if attendance == nil {
			continue
		}
		item := dto.Attendance{Attendance: *attendance}
		if attendance.UserID != nil {
			item.User = usersByID[*attendance.UserID]
		}
		result = append(result, item)
	}
	return result
}

func (r *attendanceRepository) GetAll() ([]dto.Attendance, error) {
	q := query.Use(config.DB)
	users, err := q.User.WithContext(context.Background()).Where(q.User.Role.Eq(string(constants.RoleEmployee))).Find()
	if err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(users))
	for _, user := range users {
		ids = append(ids, user.ID)
	}
	if len(ids) == 0 {
		return []dto.Attendance{}, nil
	}
	attendances, err := q.Attendance.WithContext(context.Background()).Where(q.Attendance.UserID.In(ids...)).Order(q.Attendance.Date.Desc()).Find()
	if err != nil {
		return nil, err
	}
	return r.WithUsers(attendances), nil
}

func (r *attendanceRepository) WithUser(attendance *models.Attendance, user *models.User) *dto.Attendance {
	if attendance == nil {
		return nil
	}
	return &dto.Attendance{Attendance: *attendance, User: user}
}
