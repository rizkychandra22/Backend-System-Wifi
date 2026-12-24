package modules

import "app-netverse/database/gen/models"

type Payment struct {
	models.Payment
	Customer    *models.User        `json:"customer,omitempty"`
	WifiPackage *models.WifiPackage `json:"wifi_package,omitempty"`
	CreatedBy   *models.User        `json:"created_by,omitempty"`
}
