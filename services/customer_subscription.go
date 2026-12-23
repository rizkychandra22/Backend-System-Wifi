package services

import (
	"errors"
	"net/http"
	"strconv"
	"system-wifi/config"
	"system-wifi/database/models"
	"system-wifi/utils"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func GetMySubscription(customerID uint) (*models.Subscription, *utils.AppError) {
	return GetSubscriptionByCustomerID(strconv.FormatUint(uint64(customerID), 10))
}

func StartCustomerSubscription(customerID, wifiPackageID uint) (*models.Subscription, *utils.AppError) {
	var subscription models.Subscription
	var appErr *utils.AppError

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var customer models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&customer, customerID).Error; err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Pelanggan tidak ditemukan")
			return err
		}
		if customer.Role != models.RoleCustomer {
			appErr = utils.NewAppError(http.StatusForbidden, "Hanya customer yang dapat memulai langganan sendiri")
			return errors.New(appErr.Message)
		}

		var wifiPackage models.WifiPackage
		if err := tx.First(&wifiPackage, wifiPackageID).Error; err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Paket WiFi tidak ditemukan")
			return err
		}

		var existingSubmission models.PaymentSubmission
		if err := tx.Where("customer_id = ? AND status = ?", customerID, models.PaymentSubmissionPending).First(&existingSubmission).Error; err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Selesaikan pemeriksaan pembayaran yang masih menunggu sebelum memulai langganan")
			return errors.New(appErr.Message)
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pengajuan pembayaran")
			return err
		}

		var existingSubscription models.Subscription
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("customer_id = ?", customerID).First(&existingSubscription).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa langganan customer")
			return err
		}
		if err == nil && existingSubscription.Status == "active" {
			appErr = utils.NewAppError(http.StatusConflict, "Anda sudah memiliki langganan aktif")
			return errors.New(appErr.Message)
		}

		startedAt := billingNow()
		billingDay := startedAt.Day()
		subscription = models.Subscription{
			CustomerID:    customerID,
			WifiPackageID: wifiPackage.ID,
			BillingDay:    billingDay,
			NextDueDate:   nextBillingDate(startedAt, billingDay),
			StartedAt:     &startedAt,
			Status:        "active",
			CreatedByID:   &customerID,
		}

		if err == nil {
			subscription.ID = existingSubscription.ID
			subscription.CreatedAt = existingSubscription.CreatedAt
			if saveErr := tx.Model(&existingSubscription).Updates(map[string]interface{}{
				"wifi_package_id": wifiPackage.ID,
				"billing_day":     billingDay,
				"next_due_date":   subscription.NextDueDate,
				"started_at":      startedAt,
				"cancelled_at":    nil,
				"status":          "active",
				"created_by_id":   customerID,
			}).Error; saveErr != nil {
				appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memulai langganan")
				return saveErr
			}
		} else if createErr := tx.Create(&subscription).Error; createErr != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal mencatat langganan")
			return createErr
		}

		return tx.Preload("WifiPackage").Preload("Customer").Preload("CreatedBy").First(&subscription, subscription.ID).Error
	})
	if err != nil {
		if appErr != nil {
			return nil, appErr
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memulai langganan")
	}

	return &subscription, nil
}

func CancelCustomerSubscription(customerID uint) (*models.Subscription, *utils.AppError) {
	var subscription models.Subscription
	var appErr *utils.AppError

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var customer models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&customer, customerID).Error; err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Pelanggan tidak ditemukan")
			return err
		}
		if customer.Role != models.RoleCustomer {
			appErr = utils.NewAppError(http.StatusForbidden, "Hanya customer yang dapat membatalkan langganan sendiri")
			return errors.New(appErr.Message)
		}

		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("customer_id = ?", customerID).First(&subscription).Error; err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Langganan aktif tidak ditemukan")
			return err
		}
		if subscription.Status != "active" {
			appErr = utils.NewAppError(http.StatusConflict, "Langganan tidak sedang aktif")
			return errors.New(appErr.Message)
		}

		var pendingSubmission models.PaymentSubmission
		if err := tx.Where("customer_id = ? AND status = ?", customerID, models.PaymentSubmissionPending).First(&pendingSubmission).Error; err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Langganan belum dapat dibatalkan karena bukti pembayaran masih menunggu pemeriksaan")
			return errors.New(appErr.Message)
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pengajuan pembayaran")
			return err
		}

		cancelledAt := billingNow()
		subscription.Status = "cancelled"
		subscription.CancelledAt = &cancelledAt
		if err := tx.Save(&subscription).Error; err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal membatalkan langganan")
			return err
		}

		return tx.Preload("WifiPackage").First(&subscription, subscription.ID).Error
	})
	if err != nil {
		if appErr != nil {
			return nil, appErr
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal membatalkan langganan")
	}

	return &subscription, nil
}
