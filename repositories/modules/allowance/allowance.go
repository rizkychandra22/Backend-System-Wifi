package allowanceRepositoriesModules

import (
	"context"

	"app-netverse/config"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/dto"
)

type allowanceRepository struct{}

var AllowanceRepository = &allowanceRepository{}

func (r *allowanceRepository) WithRelations(allowances []*models.Allowance) []dto.Allowance {
	ids := make([]int64, 0, len(allowances)*2)
	for _, allowance := range allowances {
		if allowance == nil {
			continue
		}
		if allowance.UserID != nil {
			ids = append(ids, *allowance.UserID)
		}
		ids = append(ids, allowance.CreatedByID)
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

	result := make([]dto.Allowance, 0, len(allowances))
	for _, allowance := range allowances {
		if allowance == nil {
			continue
		}
		item := dto.Allowance{Allowance: *allowance, CreatedBy: usersByID[allowance.CreatedByID]}
		if allowance.UserID != nil {
			item.User = usersByID[*allowance.UserID]
		}
		result = append(result, item)
	}
	return result
}
