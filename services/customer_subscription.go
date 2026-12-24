package services

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"app-netverse/config"
	"app-netverse/constants"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/dto/modules"
	"app-netverse/utils"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func GetMySubscription(customerID uint) (*modules.Subscription, *utils.AppError) {
	subscription, appErr := GetSubscriptionByCustomerID(strconv.FormatUint(uint64(customerID), 10))
	if appErr != nil || subscription == nil {
		return nil, appErr
	}
	return subscription, nil
}

func StartCustomerSubscription(customerID, wifiPackageID uint) (*modules.Subscription, *utils.AppError) {
	var subscription *models.Subscription
	var appErr *utils.AppError
	q := query.Use(config.DB)
	err := q.Transaction(func(tx *query.Query) error {
		ctx := context.Background()
		customerID64 := databaseIDFromUint(customerID)
		customer, err := tx.User.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(tx.User.ID.Eq(customerID64)).First()
		if err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Pelanggan tidak ditemukan")
			return err
		}
		if customer.Role != string(constants.RoleCustomer) {
			appErr = utils.NewAppError(http.StatusForbidden, "Hanya customer yang dapat memulai langganan sendiri")
			return errors.New(appErr.Message)
		}

		wifiPackage, err := tx.WifiPackage.WithContext(ctx).
			Where(tx.WifiPackage.ID.Eq(databaseIDFromUint(wifiPackageID))).First()
		if err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Paket WiFi tidak ditemukan")
			return err
		}

		_, err = tx.PaymentSubmission.WithContext(ctx).
			Where(tx.PaymentSubmission.CustomerID.Eq(customerID64), tx.PaymentSubmission.Status.Eq(constants.PaymentSubmissionPending)).First()
		if err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Selesaikan pemeriksaan pembayaran yang masih menunggu sebelum memulai langganan")
			return errors.New(appErr.Message)
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pengajuan pembayaran")
			return err
		}

		existingSubscription, err := tx.Subscription.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(tx.Subscription.CustomerID.Eq(customerID64)).First()
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa langganan customer")
			return err
		}
		if err == nil && existingSubscription.Status != nil && *existingSubscription.Status == "active" {
			appErr = utils.NewAppError(http.StatusConflict, "Anda sudah memiliki langganan aktif")
			return errors.New(appErr.Message)
		}

		startedAt := billingNow()
		billingDay := startedAt.Day()
		status := "active"
		createdByID := customerID64
		subscription = &models.Subscription{
			CustomerID:    customerID64,
			WifiPackageID: wifiPackage.ID,
			BillingDay:    int64(billingDay),
			NextDueDate:   nextBillingDate(startedAt, billingDay),
			StartedAt:     &startedAt,
			Status:        &status,
			CreatedByID:   &createdByID,
		}

		if err == nil {
			subscription.ID = existingSubscription.ID
			subscription.CreatedAt = existingSubscription.CreatedAt
			if err := tx.Subscription.WithContext(ctx).Save(subscription); err != nil {
				appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memulai langganan")
				return err
			}
		} else if err := tx.Subscription.WithContext(ctx).Create(subscription); err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal mencatat langganan")
			return err
		}
		return nil
	})
	if err != nil {
		if appErr != nil {
			return nil, appErr
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memulai langganan")
	}
	return attachSubscriptionRelations(q, subscription), nil
}

func CancelCustomerSubscription(customerID uint) (*modules.Subscription, *utils.AppError) {
	var subscription *models.Subscription
	var appErr *utils.AppError
	q := query.Use(config.DB)
	err := q.Transaction(func(tx *query.Query) error {
		ctx := context.Background()
		customerID64 := databaseIDFromUint(customerID)
		customer, err := tx.User.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(tx.User.ID.Eq(customerID64)).First()
		if err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Pelanggan tidak ditemukan")
			return err
		}
		if customer.Role != string(constants.RoleCustomer) {
			appErr = utils.NewAppError(http.StatusForbidden, "Hanya customer yang dapat membatalkan langganan sendiri")
			return errors.New(appErr.Message)
		}

		subscription, err = tx.Subscription.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(tx.Subscription.CustomerID.Eq(customerID64)).First()
		if err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Langganan aktif tidak ditemukan")
			return err
		}
		if subscription.Status == nil || *subscription.Status != "active" {
			appErr = utils.NewAppError(http.StatusConflict, "Langganan tidak sedang aktif")
			return errors.New(appErr.Message)
		}

		_, err = tx.PaymentSubmission.WithContext(ctx).
			Where(tx.PaymentSubmission.CustomerID.Eq(customerID64), tx.PaymentSubmission.Status.Eq(constants.PaymentSubmissionPending)).First()
		if err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Langganan belum dapat dibatalkan karena bukti pembayaran masih menunggu pemeriksaan")
			return errors.New(appErr.Message)
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pengajuan pembayaran")
			return err
		}

		cancelledAt := billingNow()
		status := "cancelled"
		subscription.Status = &status
		subscription.CancelledAt = &cancelledAt
		if err := tx.Subscription.WithContext(ctx).Save(subscription); err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal membatalkan langganan")
			return err
		}
		return nil
	})
	if err != nil {
		if appErr != nil {
			return nil, appErr
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal membatalkan langganan")
	}
	return attachSubscriptionRelations(q, subscription), nil
}
