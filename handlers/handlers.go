package handlers

import (
	allowanceHandlersModules "app-netverse/handlers/modules/allowance"
	attendanceHandlersModules "app-netverse/handlers/modules/attendance"
	authHandlersModules "app-netverse/handlers/modules/auth"
	overtimeHandlersModules "app-netverse/handlers/modules/overtime"
	packageHandlersModules "app-netverse/handlers/modules/package"
	paymentHandlersModules "app-netverse/handlers/modules/payment"
	subscriptionHandlersModules "app-netverse/handlers/modules/subscription"
	userHandlersModules "app-netverse/handlers/modules/user"
)

var AuthHandler = authHandlersModules.AuthHandlers
var AllowanceHandler = allowanceHandlersModules.AllowanceHandler
var AttendanceHandler = attendanceHandlersModules.AttendanceHandler
var OvertimeHandler = overtimeHandlersModules.OvertimeHandlers
var UserHandler = userHandlersModules.UserHandler
var PackageHandler = packageHandlersModules.PackageHandler
var PaymentHandler = paymentHandlersModules.PaymentHandler
var SubscriptionHandler = subscriptionHandlersModules.SubscriptionHandler
