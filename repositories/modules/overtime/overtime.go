package overtimeRepositoriesModules

import (
	"context"

	"app-netverse/config"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/dto"
)

type overtimeRepository struct{}

var OvertimeRepository = &overtimeRepository{}

func (r *overtimeRepository) WithUser(overtimes []*models.Overtime) []dto.Overtime {
	ids := make([]int64, 0, len(overtimes))
	for _, overtime := range overtimes {
		if overtime != nil {
			ids = append(ids, overtime.UserID)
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

	result := make([]dto.Overtime, 0, len(overtimes))
	for _, overtime := range overtimes {
		if overtime != nil {
			result = append(result, dto.Overtime{Overtime: *overtime, User: usersByID[overtime.UserID]})
		}
	}
	return result
}
