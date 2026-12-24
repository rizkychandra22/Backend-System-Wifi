package services

import (
	allowanceServicesModules "app-netverse/services/modules/allowance"
	attendanceServicesModules "app-netverse/services/modules/attendance"
	authServicesModules "app-netverse/services/modules/auth"
	overtimeServicesModules "app-netverse/services/modules/overtime"
	packageServicesModules "app-netverse/services/modules/package"
	paymentServicesModules "app-netverse/services/modules/payment"
	subscriptionServicesModules "app-netverse/services/modules/subscription"
	userServicesModules "app-netverse/services/modules/user"
)

var CreateAllowance = allowanceServicesModules.CreateAllowance
var GetAllAllowances = allowanceServicesModules.GetAllAllowances
var GetEmployeeAllowances = allowanceServicesModules.GetEmployeeAllowances
var GetAllowanceByID = allowanceServicesModules.GetAllowanceByID
var UpdateAllowance = allowanceServicesModules.UpdateAllowance
var DeleteAllowance = allowanceServicesModules.DeleteAllowance

var ClockIn = attendanceServicesModules.ClockIn
var ClockOut = attendanceServicesModules.ClockOut
var RequestIzin = attendanceServicesModules.RequestIzin
var GetTodayAttendance = attendanceServicesModules.GetTodayAttendance
var GetAttendanceHistory = attendanceServicesModules.GetAttendanceHistory
var GetAllAttendance = attendanceServicesModules.GetAllAttendance
var CreateManualAttendance = attendanceServicesModules.CreateManualAttendance
var UpdateAttendance = attendanceServicesModules.UpdateAttendance

var Login = authServicesModules.Login

var CreateOvertime = overtimeServicesModules.CreateOvertime
var GetAllOvertimes = overtimeServicesModules.GetAllOvertimes
var GetUserOvertimes = overtimeServicesModules.GetUserOvertimes
var GetOvertimeByID = overtimeServicesModules.GetOvertimeByID
var UpdateOvertime = overtimeServicesModules.UpdateOvertime
var DeleteOvertime = overtimeServicesModules.DeleteOvertime

var CreateWifiPackage = packageServicesModules.CreateWifiPackage
var GetWifiPackages = packageServicesModules.GetWifiPackages
var UpdateWifiPackage = packageServicesModules.UpdateWifiPackage
var DeleteWifiPackage = packageServicesModules.DeleteWifiPackage

var CreatePayment = paymentServicesModules.CreatePayment
var GetCurrentBill = paymentServicesModules.GetCurrentBill
var CreatePaymentSubmission = paymentServicesModules.CreatePaymentSubmission
var GetPaymentSubmissions = paymentServicesModules.GetPaymentSubmissions
var GetPaymentSubmissionProofPath = paymentServicesModules.GetPaymentSubmissionProofPath
var ReviewPaymentSubmission = paymentServicesModules.ReviewPaymentSubmission
var GetCustomerPayments = paymentServicesModules.GetCustomerPayments
var GetAllPayments = paymentServicesModules.GetAllPayments
var GetPaymentByID = paymentServicesModules.GetPaymentByID
var UpdatePayment = paymentServicesModules.UpdatePayment
var DeletePayment = paymentServicesModules.DeletePayment

var CreateOrUpdateSubscription = subscriptionServicesModules.CreateOrUpdateSubscription
var GetSubscriptionByCustomerID = subscriptionServicesModules.GetSubscriptionByCustomerID
var GetAllSubscriptions = subscriptionServicesModules.GetAllSubscriptions
var DeleteSubscription = subscriptionServicesModules.DeleteSubscription
var GetMySubscription = subscriptionServicesModules.GetMySubscription
var StartCustomerSubscription = subscriptionServicesModules.StartCustomerSubscription
var CancelCustomerSubscription = subscriptionServicesModules.CancelCustomerSubscription

var CreateUser = userServicesModules.CreateUser
var GetUsers = userServicesModules.GetUsers
var GetAdminContact = userServicesModules.GetAdminContact
var GetUserByID = userServicesModules.GetUserByID
var UpdateUser = userServicesModules.UpdateUser
var DeleteUser = userServicesModules.DeleteUser
var ResetUserIP = userServicesModules.ResetUserIP
var UpdateProfile = userServicesModules.UpdateProfile
var UpdatePassword = userServicesModules.UpdatePassword
