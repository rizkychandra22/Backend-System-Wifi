package services

import (
	"app-netverse/dto/modules"
	"app-netverse/utils"
)

func GetCustomerSubscription(customerID string) (*modules.Subscription, *utils.AppError) {
	return GetSubscriptionByCustomerID(customerID)
}
