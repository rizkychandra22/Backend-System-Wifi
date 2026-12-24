package userDtoModules

import (
	"app-netverse/constants"
	"app-netverse/database/gen/models"
)

// User preserves the registered_by relation in HTTP responses while keeping
// the generated database model free of hand-written associations.
type User struct {
	models.User
	RegisteredBy *models.User `json:"registered_by,omitempty"`
}

type UserCreateRequest struct {
	Name    string         `json:"name" binding:"required"`
	Phone   string         `json:"phone" binding:"required"`
	Role    constants.Role `json:"role" binding:"required"`
	Address *string        `json:"address"`
}

type UserUpdateRequest struct {
	Name    *string         `json:"name"`
	Phone   *string         `json:"phone"`
	Role    *constants.Role `json:"role"`
	Address *string         `json:"address"`
}

type ProfileUpdateRequest struct {
	Name    *string `json:"name"`
	Phone   *string `json:"phone"`
	Address *string `json:"address"`
}

type PasswordUpdateRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required"`
}
