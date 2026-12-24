package subscriptionRepositoriesModules

import (
	"context"

	"app-netverse/config"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/dto"
)

type subscriptionRepository struct{}

var SubscriptionRepository = &subscriptionRepository{}

func (r *subscriptionRepository) WithRelations(subscription *models.Subscription) *dto.Subscription {
	if subscription == nil {
		return nil
	}
	response := &dto.Subscription{Subscription: *subscription}
	q := query.Use(config.DB)
	ids := []int64{subscription.CustomerID}
	if subscription.CreatedByID != nil {
		ids = append(ids, *subscription.CreatedByID)
	}
	users, err := q.User.WithContext(context.Background()).Where(q.User.ID.In(ids...)).Find()
	if err == nil {
		for _, user := range users {
			if user.ID == subscription.CustomerID {
				response.Customer = user
			}
			if subscription.CreatedByID != nil && user.ID == *subscription.CreatedByID {
				response.CreatedBy = user
			}
		}
	}
	if wifiPackage, err := q.WifiPackage.WithContext(context.Background()).Where(q.WifiPackage.ID.Eq(subscription.WifiPackageID)).First(); err == nil {
		response.WifiPackage = wifiPackage
	}
	return response
}

func (r *subscriptionRepository) WithRelationsMany(subscriptions []*models.Subscription) []dto.Subscription {
	result := make([]dto.Subscription, 0, len(subscriptions))
	for _, subscription := range subscriptions {
		if item := r.WithRelations(subscription); item != nil {
			result = append(result, *item)
		}
	}
	return result
}
