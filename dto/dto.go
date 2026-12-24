package dto

import (
	userDtoModules "app-netverse/dto/modules/user"
	attendanceDtoModules "app-netverse/dto/modules/attendance"
	paymentDtoModules "app-netverse/dto/modules/payment"
	subscriptionDtoModules "app-netverse/dto/modules/subscription"
	allowanceDtoModules "app-netverse/dto/modules/allowance"
	overtimeDtoModules "app-netverse/dto/modules/overtime"
)

type User = userDtoModules.User
type Attendance = attendanceDtoModules.Attendance
type PaymentSubmission = paymentDtoModules.PaymentSubmission
type Payment = paymentDtoModules.Payment
type Subscription = subscriptionDtoModules.Subscription
type Allowance = allowanceDtoModules.Allowance
type Overtime = overtimeDtoModules.Overtime
