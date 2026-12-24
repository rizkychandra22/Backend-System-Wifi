package subscriptionDtoModules

import (
	"app-netverse/database/gen/models"
	"time"
)

type Subscription struct {
	models.Subscription
	Customer    *models.User        `json:"customer,omitempty"`
	WifiPackage *models.WifiPackage `json:"wifi_package,omitempty"`
	CreatedBy   *models.User        `json:"created_by,omitempty"`
}

type SubscriptionUpsertRequest struct {
	CustomerID    uint      `json:"customer_id" binding:"required"`
	WifiPackageID uint      `json:"wifi_package_id" binding:"required"`
	BillingDay    int       `json:"billing_day" binding:"required,min=1,max=31"`
	NextDueDate   time.Time `json:"next_due_date" binding:"required"`
	Status        string    `json:"status"`
}

type SubscriptionStartRequest struct {
	WifiPackageID uint `json:"wifi_package_id" binding:"required"`
}
