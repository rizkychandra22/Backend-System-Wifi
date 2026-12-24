package subscriptionDtoModules

import "app-netverse/database/gen/models"

type Subscription struct {
	models.Subscription
	Customer    *models.User        `json:"customer,omitempty"`
	WifiPackage *models.WifiPackage `json:"wifi_package,omitempty"`
	CreatedBy   *models.User        `json:"created_by,omitempty"`
}
