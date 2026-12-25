package paymentDtoModules

import (
	"app-netverse/database/gen/models"
	"time"
)

type CurrentBill struct {
	CustomerID         uint               `json:"customer_id"`
	SubscriptionID     uint               `json:"subscription_id"`
	WifiPackage        models.WifiPackage `json:"wifi_package"`
	BillingPeriod      time.Time          `json:"billing_period"`
	BillingDay         int                `json:"billing_day"`
	PaymentWindowStart time.Time          `json:"payment_window_start"`
	PaymentWindowEnd   time.Time          `json:"payment_window_end"`
	PackagePrice       float64            `json:"package_price"`
	PPN                float64            `json:"ppn"`
	TotalAmount        float64            `json:"total_amount"`
	Status             string             `json:"status"`
	CanSubmit          bool               `json:"can_submit"`
	SubmissionID       *uint              `json:"submission_id,omitempty"`
	RejectionReason    *string            `json:"rejection_reason,omitempty"`
}

type Payment struct {
	models.Payment
	Customer    *models.User        `json:"customer,omitempty"`
	WifiPackage *models.WifiPackage `json:"wifi_package,omitempty"`
	CreatedBy   *models.User        `json:"created_by,omitempty"`
}

type PaymentSubmission struct {
	models.PaymentSubmission
	Customer    *models.User        `json:"customer,omitempty"`
	WifiPackage *models.WifiPackage `json:"wifi_package,omitempty"`
	ReviewedBy  *models.User        `json:"reviewed_by,omitempty"`
}

type PaymentCreateRequest struct {
	CustomerID    uint   `json:"customer_id" binding:"required"`
	WifiPackageID uint   `json:"wifi_package_id" binding:"required"`
	PaymentMethod string `json:"payment_method" binding:"required"`
}

type PaymentReviewRequest struct {
	Status          string `json:"status" binding:"required"`
	RejectionReason string `json:"rejection_reason"`
}

type PaymentUpdateRequest struct {
	CustomerID    uint   `json:"customer_id" binding:"required"`
	WifiPackageID uint   `json:"wifi_package_id" binding:"required"`
	PaymentMethod string `json:"payment_method" binding:"required"`
}
