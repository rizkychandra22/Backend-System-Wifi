package attendanceDtoModules

import "app-netverse/database/gen/models"

type Attendance struct {
	models.Attendance
	User *models.User `json:"user,omitempty"`
}

type AttendanceCoordinatesRequest struct {
	Lat *float64 `json:"lat" binding:"required"`
	Lng *float64 `json:"lng" binding:"required"`
}

type AttendanceLeaveRequest struct {
	Notes string `json:"notes" binding:"required"`
}

type ManualAttendanceRequest struct {
	UserID   uint    `json:"user_id" binding:"required"`
	Date     string  `json:"date" binding:"required"`
	ClockIn  *string `json:"clock_in"`
	ClockOut *string `json:"clock_out"`
	Grade    *string `json:"grade"`
	Status   *string `json:"status"`
	Notes    *string `json:"notes"`
}

type AttendanceUpdateRequest struct {
	ClockIn  *string `json:"clock_in"`
	ClockOut *string `json:"clock_out"`
	Grade    *string `json:"grade"`
	Status   *string `json:"status"`
	Notes    *string `json:"notes"`
}
