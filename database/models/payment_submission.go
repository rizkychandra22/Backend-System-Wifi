package models

import (
	"time"

	"gorm.io/gorm"
)

const (
	PaymentSubmissionPending  = "pending"
	PaymentSubmissionApproved = "approved"
	PaymentSubmissionRejected = "rejected"
)

type PaymentSubmission struct {
	ID              uint           `json:"id" gorm:"primaryKey"`
	CustomerID      uint           `json:"customer_id" gorm:"not null;index"`
	Customer        *User          `json:"customer,omitempty" gorm:"foreignKey:CustomerID"`
	SubscriptionID  uint           `json:"subscription_id" gorm:"not null;index"`
	BillingPeriod   time.Time      `json:"billing_period" gorm:"type:date;not null;index"`
	WifiPackageID   uint           `json:"wifi_package_id" gorm:"not null"`
	WifiPackage     *WifiPackage   `json:"wifi_package,omitempty" gorm:"foreignKey:WifiPackageID"`
	PackagePrice    float64        `json:"package_price" gorm:"not null"`
	PPN             float64        `json:"ppn" gorm:"not null"`
	TotalAmount     float64        `json:"total_amount" gorm:"not null"`
	PaymentMethod   string         `json:"payment_method" gorm:"type:varchar(40);not null"`
	ProofPath       string         `json:"-" gorm:"type:text;not null"`
	Status          string         `json:"status" gorm:"type:varchar(20);not null;index"`
	RejectionReason *string        `json:"rejection_reason,omitempty" gorm:"type:text"`
	ReviewedByID    *uint          `json:"reviewed_by_id,omitempty"`
	ReviewedBy      *User          `json:"reviewed_by,omitempty" gorm:"foreignKey:ReviewedByID"`
	ReviewedAt      *time.Time     `json:"reviewed_at,omitempty"`
	PaymentID       *uint          `json:"payment_id,omitempty" gorm:"uniqueIndex"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"-" gorm:"index"`
}
