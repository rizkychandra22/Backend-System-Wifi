package modules

import "app-netverse/database/gen/models"

type PaymentSubmission struct {
	models.PaymentSubmission
	Customer    *models.User        `json:"customer,omitempty"`
	WifiPackage *models.WifiPackage `json:"wifi_package,omitempty"`
	ReviewedBy  *models.User        `json:"reviewed_by,omitempty"`
}
