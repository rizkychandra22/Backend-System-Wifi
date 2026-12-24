package repositories

import (
	allowanceRepositoriesModules "app-netverse/repositories/modules/allowance"
	attendanceRepositoriesModules "app-netverse/repositories/modules/attendance"
	overtimeRepositoriesModules "app-netverse/repositories/modules/overtime"
	paymentRepositoriesModules "app-netverse/repositories/modules/payment"
	subscriptionRepositoriesModules "app-netverse/repositories/modules/subscription"
	userRepositoriesModules "app-netverse/repositories/modules/user"
)

var (
	AllowanceRepository    = allowanceRepositoriesModules.AllowanceRepository
	AttendanceRepository   = attendanceRepositoriesModules.AttendanceRepository
	OvertimeRepository     = overtimeRepositoriesModules.OvertimeRepository
	PaymentRepository      = paymentRepositoriesModules.PaymentRepository
	SubscriptionRepository = subscriptionRepositoriesModules.SubscriptionRepository
	UserRepository         = userRepositoriesModules.UserRepository
)
