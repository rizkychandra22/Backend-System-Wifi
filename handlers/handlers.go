package handlers

import (
	authHandlersModules "app-netverse/handlers/modules/auth"
	allowanceHandlersModules "app-netverse/handlers/modules/allowance"
	attendanceHandlersModules "app-netverse/handlers/modules/attendance"
	customerHandlersModules "app-netverse/handlers/modules/customer"
	overtimeHandlersModules "app-netverse/handlers/modules/overtime"
	profileHandlersModules "app-netverse/handlers/modules/profile"
	userHandlersModules "app-netverse/handlers/modules/user"
	packageHandlersModules "app-netverse/handlers/modules/package"
	paymentHandlersModules "app-netverse/handlers/modules/payment"
	subscriptionHandlersModules "app-netverse/handlers/modules/subscription"
)

var AuthHandler = authHandlersModules.AuthHandlers
var AllowanceHandler = allowanceHandlersModules.AllowanceHandler
var AttendanceHandler = attendanceHandlersModules.AttendanceHandler
var CustomerHandler = customerHandlersModules.CustomerHandlers
var OvertimeHandler = overtimeHandlersModules.OvertimeHandlers
var ProfileHandler = profileHandlersModules.ProfileHandlers
var UserHandler = userHandlersModules.UserHandler
var PackageHandler = packageHandlersModules.PackageHandler
var PaymentHandler = paymentHandlersModules.PaymentHandler
var SubscriptionHandler = subscriptionHandlersModules.SubscriptionHandler
