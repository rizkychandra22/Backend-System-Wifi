package authDtoModules

type LoginRequest struct {
	Phone    string  `json:"phone" binding:"required"`
	Password *string `json:"password"`
	DeviceID string  `json:"device_id" binding:"required"`
}
