package userRepositoriesModules

import (
	"context"

	"app-netverse/config"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/dto"
)

type userRepository struct{}

var UserRepository = &userRepository{}

// WithRegisteredBy builds user DTOs with the employee who registered each user.
func (r *userRepository) WithRegisteredBy(users []*models.User) []dto.User {
	ids := make([]int64, 0, len(users))
	for _, user := range users {
		if user != nil && user.RegisteredByID != nil {
			ids = append(ids, *user.RegisteredByID)
		}
	}

	registeredBy := make(map[int64]*models.User, len(ids))
	if len(ids) > 0 {
		q := query.Use(config.DB)
		employees, err := q.User.WithContext(context.Background()).Where(q.User.ID.In(ids...)).Find()
		if err == nil {
			for _, employee := range employees {
				registeredBy[employee.ID] = employee
			}
		}
	}

	result := make([]dto.User, 0, len(users))
	for _, user := range users {
		if user == nil {
			continue
		}
		item := dto.User{User: *user}
		if user.RegisteredByID != nil {
			item.RegisteredBy = registeredBy[*user.RegisteredByID]
		}
		result = append(result, item)
	}
	return result
}
