package paymentRepositoriesModules

import (
	"context"

	"app-netverse/config"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/dto"
)

type paymentRepository struct{}

var PaymentRepository = &paymentRepository{}

func (r *paymentRepository) WithRelation(payment *models.Payment) *dto.Payment {
	items := r.WithRelations([]*models.Payment{payment})
	if len(items) == 0 {
		return nil
	}
	return &items[0]
}

func (r *paymentRepository) WithRelations(payments []*models.Payment) []dto.Payment {
	q := query.Use(config.DB)
	result := make([]dto.Payment, 0, len(payments))
	for _, payment := range payments {
		if payment == nil {
			continue
		}
		item := dto.Payment{Payment: *payment}
		if customer, err := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(payment.CustomerID)).First(); err == nil {
			item.Customer = customer
		}
		if wifiPackage, err := q.WifiPackage.WithContext(context.Background()).Where(q.WifiPackage.ID.Eq(payment.WifiPackageID)).First(); err == nil {
			item.WifiPackage = wifiPackage
		}
		if payment.CreatedByID != nil {
			if creator, err := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(*payment.CreatedByID)).First(); err == nil {
				item.CreatedBy = creator
			}
		}
		result = append(result, item)
	}
	return result
}

func (r *paymentRepository) WithSubmissionRelations(submissions []*models.PaymentSubmission) []dto.PaymentSubmission {
	q := query.Use(config.DB)
	result := make([]dto.PaymentSubmission, 0, len(submissions))
	for _, submission := range submissions {
		if submission == nil {
			continue
		}
		item := dto.PaymentSubmission{PaymentSubmission: *submission}
		if customer, err := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(submission.CustomerID)).First(); err == nil {
			item.Customer = customer
		}
		if wifiPackage, err := q.WifiPackage.WithContext(context.Background()).Where(q.WifiPackage.ID.Eq(submission.WifiPackageID)).First(); err == nil {
			item.WifiPackage = wifiPackage
		}
		if submission.ReviewedByID != nil {
			if reviewer, err := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(*submission.ReviewedByID)).First(); err == nil {
				item.ReviewedBy = reviewer
			}
		}
		result = append(result, item)
	}
	return result
}

func (r *paymentRepository) WithSubmissionRelation(submission *models.PaymentSubmission) *dto.PaymentSubmission {
	items := r.WithSubmissionRelations([]*models.PaymentSubmission{submission})
	if len(items) == 0 {
		return nil
	}
	return &items[0]
}
