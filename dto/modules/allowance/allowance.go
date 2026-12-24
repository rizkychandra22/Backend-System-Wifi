package allowanceDtoModules

import "app-netverse/database/gen/models"

type Allowance struct {
	models.Allowance
	User      *models.User `json:"user,omitempty"`
	CreatedBy *models.User `json:"created_by,omitempty"`
}
