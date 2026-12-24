package handlers

import (
	authHandlersModules "app-netverse/handlers/modules/auth"
	allowanceHandlersModules "app-netverse/handlers/modules/allowance"
	attendanceHandlersModules "app-netverse/handlers/modules/attendance"
	customerHandlersModules "app-netverse/handlers/modules/customer"
	overtimeHandlersModules "app-netverse/handlers/modules/overtime"
	profileHandlersModules "app-netverse/handlers/modules/profile"
	userHandlersModules "app-netverse/handlers/modules/user"
	packageWifiHandlersModules "app-netverse/handlers/modules/wifi/package"
	paymentWifiHandlersModules "app-netverse/handlers/modules/wifi/payment"
	subscriptionWifiHandlersModules "app-netverse/handlers/modules/wifi/subscription"
)

var AuthHandler = authHandlersModules.AuthHandlers
var AllowanceHandler = allowanceHandlersModules.AllowanceHandler
var AttendanceHandler = attendanceHandlersModules.AttendanceHandler
var CustomerHandler = customerHandlersModules.CustomerHandlers
var OvertimeHandler = overtimeHandlersModules.OvertimeHandlers
var ProfileHandler = profileHandlersModules.ProfileHandlers
var UserHandler = userHandlersModules.UserHandler
var PackageWifiHandler = packageWifiHandlersModules.PackageWifiHandler
var PaymentWifiHandler = paymentWifiHandlersModules.PaymentWifiHandler
var SubscriptionWifiHandler = subscriptionWifiHandlersModules.SubscriptionWifiHandler
