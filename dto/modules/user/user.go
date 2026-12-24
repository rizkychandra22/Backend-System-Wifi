package userDtoModules

import "app-netverse/database/gen/models"

// User preserves the registered_by relation in HTTP responses while keeping
// the generated database model free of hand-written associations.
type User struct {
	models.User
	RegisteredBy *models.User `json:"registered_by,omitempty"`
}
