package services

import (
	"app-netverse/dto"
	"app-netverse/utils"
)

func GetCustomerSubscription(customerID string) (*dto.Subscription, *utils.AppError) {
	return GetSubscriptionByCustomerID(customerID)
}
