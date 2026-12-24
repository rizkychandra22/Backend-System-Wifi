package overtimeDtoModules

import "app-netverse/database/gen/models"

type Overtime struct {
	models.Overtime
	User *models.User `json:"user,omitempty"`
}

type OvertimeRequest struct {
	UserID      uint   `json:"user_id"`
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
	Date        string `json:"date" binding:"required"`
	StartTime   string `json:"start_time" binding:"required"`
	EndTime     string `json:"end_time" binding:"required"`
}
