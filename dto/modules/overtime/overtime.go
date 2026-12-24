package overtimeDtoModules

import "app-netverse/database/gen/models"

type Overtime struct {
	models.Overtime
	User *models.User `json:"user,omitempty"`
}
