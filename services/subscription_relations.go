package services

import (
	"context"

	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/dto/modules"
)

func attachSubscriptionRelations(q *query.Query, subscription *models.Subscription) *modules.Subscription {
	response := &modules.Subscription{Subscription: *subscription}
	users := make([]int64, 0, 2)
	users = append(users, subscription.CustomerID)
	if subscription.CreatedByID != nil {
		users = append(users, *subscription.CreatedByID)
	}
	loadedUsers, err := q.User.WithContext(context.Background()).Where(q.User.ID.In(users...)).Find()
	if err == nil {
		for _, user := range loadedUsers {
			if user.ID == subscription.CustomerID {
				response.Customer = user
			}
			if subscription.CreatedByID != nil && user.ID == *subscription.CreatedByID {
				response.CreatedBy = user
			}
		}
	}

	packageModel, err := q.WifiPackage.WithContext(context.Background()).
		Where(q.WifiPackage.ID.Eq(subscription.WifiPackageID)).First()
	if err == nil {
		response.WifiPackage = packageModel
	}
	return response
}
