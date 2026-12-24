package dto

import (
	allowanceDtoModules "app-netverse/dto/modules/allowance"
	attendanceDtoModules "app-netverse/dto/modules/attendance"
	authDtoModules "app-netverse/dto/modules/auth"
	overtimeDtoModules "app-netverse/dto/modules/overtime"
	paymentDtoModules "app-netverse/dto/modules/payment"
	profileDtoModules "app-netverse/dto/modules/profile"
	subscriptionDtoModules "app-netverse/dto/modules/subscription"
	userDtoModules "app-netverse/dto/modules/user"
	packageWifiDtoModules "app-netverse/dto/modules/wifi/package"
)

type LoginRequest = authDtoModules.LoginRequest
type User = userDtoModules.User
type UserCreateRequest = userDtoModules.UserCreateRequest
type UserUpdateRequest = userDtoModules.UserUpdateRequest
type Attendance = attendanceDtoModules.Attendance
type AttendanceCoordinatesRequest = attendanceDtoModules.AttendanceCoordinatesRequest
type AttendanceLeaveRequest = attendanceDtoModules.AttendanceLeaveRequest
type ManualAttendanceRequest = attendanceDtoModules.ManualAttendanceRequest
type AttendanceUpdateRequest = attendanceDtoModules.AttendanceUpdateRequest
type PaymentSubmission = paymentDtoModules.PaymentSubmission
type Payment = paymentDtoModules.Payment
type PaymentCreateRequest = paymentDtoModules.PaymentCreateRequest
type PaymentReviewRequest = paymentDtoModules.PaymentReviewRequest
type PaymentUpdateRequest = paymentDtoModules.PaymentUpdateRequest
type Subscription = subscriptionDtoModules.Subscription
type SubscriptionUpsertRequest = subscriptionDtoModules.SubscriptionUpsertRequest
type SubscriptionStartRequest = subscriptionDtoModules.SubscriptionStartRequest
type Allowance = allowanceDtoModules.Allowance
type AllowanceRequest = allowanceDtoModules.AllowanceRequest
type Overtime = overtimeDtoModules.Overtime
type OvertimeRequest = overtimeDtoModules.OvertimeRequest
type ProfileUpdateRequest = profileDtoModules.ProfileUpdateRequest
type PasswordUpdateRequest = profileDtoModules.PasswordUpdateRequest
type WifiPackageCreateRequest = packageWifiDtoModules.WifiPackageCreateRequest
type WifiPackageUpdateRequest = packageWifiDtoModules.WifiPackageUpdateRequest
