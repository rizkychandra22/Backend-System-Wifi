package paymentServicesModules

import paymentDomain "app-netverse/services/modules/payment/domain"

var CreatePayment = paymentDomain.PaymentInvoice.CreatePayment
var GetCustomerPayments = paymentDomain.PaymentInvoice.GetCustomerPayments
var GetPaymentByID = paymentDomain.PaymentInvoice.GetPaymentByID
var GetAllPayments = paymentDomain.PaymentInvoice.GetAllPayments
var UpdatePayment = paymentDomain.PaymentInvoice.UpdatePayment
var DeletePayment = paymentDomain.PaymentInvoice.DeletePayment

var GetCurrentBill = paymentDomain.PaymentSubmission.GetCurrentBill
var CreatePaymentSubmission = paymentDomain.PaymentSubmission.CreatePaymentSubmission
var GetPaymentSubmissions = paymentDomain.PaymentSubmission.GetPaymentSubmissions
var GetPaymentSubmissionProofPath = paymentDomain.PaymentSubmission.GetPaymentSubmissionProofPath
var ReviewPaymentSubmission = paymentDomain.PaymentSubmission.ReviewPaymentSubmission
