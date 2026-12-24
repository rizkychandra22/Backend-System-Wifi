package attendanceDtoModules

import "app-netverse/database/gen/models"

type Attendance struct {
	models.Attendance
	User *models.User `json:"user,omitempty"`
}
