package paymentDtoModules

import "app-netverse/database/gen/models"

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
