package allowanceDtoModules

import "app-netverse/database/gen/models"

type Allowance struct {
	models.Allowance
	User      *models.User `json:"user,omitempty"`
	CreatedBy *models.User `json:"created_by,omitempty"`
}

type AllowanceRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description"`
	Amount      float64 `json:"amount" binding:"required"`
	Month       string  `json:"month" binding:"required"`
	TargetType  string  `json:"target_type" binding:"required"`
	UserID      *uint   `json:"user_id"`
}
