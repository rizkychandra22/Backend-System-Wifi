package services

import (
	"errors"
	"net/http"
	"system-wifi/config"
	"system-wifi/database/models"
	"system-wifi/utils"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func CreateOrUpdateSubscription(customerID uint, wifiPackageID uint, billingDay int, nextDueDate time.Time, status string, createdByID uint) (*models.Subscription, *utils.AppError) {
	if billingDay < 1 || billingDay > 31 {
		return nil, utils.NewAppError(http.StatusBadRequest, "Tanggal penagihan harus antara 1 sampai 31")
	}
	validStatus := map[string]bool{"active": true, "suspended": true, "cancelled": true}
	if !validStatus[status] {
		status = "active"
	}

	var subscription models.Subscription
	var appErr *utils.AppError
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var customer models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&customer, customerID).Error; err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Pelanggan tidak ditemukan")
			return err
		}
		if customer.Role != models.RoleCustomer {
			appErr = utils.NewAppError(http.StatusBadRequest, "Pengguna terpilih bukan merupakan pelanggan")
			return errors.New(appErr.Message)
		}

		var wifiPackage models.WifiPackage
		if err := tx.First(&wifiPackage, wifiPackageID).Error; err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Paket WiFi tidak ditemukan")
			return err
		}

		var existing models.Subscription
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("customer_id = ?", customerID).First(&existing).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa data langganan")
			return err
		}
		if err == nil {
			var pending models.PaymentSubmission
			if pendingErr := tx.Where("customer_id = ? AND status = ?", customerID, models.PaymentSubmissionPending).First(&pending).Error; pendingErr == nil {
				appErr = utils.NewAppError(http.StatusConflict, "Selesaikan pemeriksaan pembayaran yang masih menunggu sebelum mengubah langganan")
				return errors.New(appErr.Message)
			} else if !errors.Is(pendingErr, gorm.ErrRecordNotFound) {
				appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pengajuan pembayaran")
				return pendingErr
			}
		}

		startedAt := billingNow()
		if err == nil {
			subscription = existing
			subscription.WifiPackageID = wifiPackageID
			subscription.BillingDay = billingDay
			subscription.NextDueDate = nextDueDate
			subscription.Status = status
			if status == "active" && existing.Status != "active" {
				subscription.StartedAt = &startedAt
				subscription.CancelledAt = nil
			} else if status == "cancelled" && existing.Status != "cancelled" {
				subscription.CancelledAt = &startedAt
			}
			if err := tx.Save(&subscription).Error; err != nil {
				appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui langganan")
				return err
			}
		} else {
			subscription = models.Subscription{
				CustomerID:    customerID,
				WifiPackageID: wifiPackageID,
				BillingDay:    billingDay,
				NextDueDate:   nextDueDate,
				StartedAt:     &startedAt,
				Status:        status,
				CreatedByID:   &createdByID,
			}
			if status == "cancelled" {
				subscription.CancelledAt = &startedAt
			}
			if err := tx.Create(&subscription).Error; err != nil {
				appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal membuat langganan baru")
				return err
			}
		}
		return tx.Preload("WifiPackage").Preload("Customer").Preload("CreatedBy").First(&subscription, subscription.ID).Error
	})
	if err != nil {
		if appErr != nil {
			return nil, appErr
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal menyimpan langganan")
	}
	return &subscription, nil
}

func GetSubscriptionByCustomerID(customerID string) (*models.Subscription, *utils.AppError) {
	var sub models.Subscription
	err := config.DB.Preload("WifiPackage").Preload("Customer").Preload("CreatedBy").Where("customer_id = ?", customerID).First(&sub).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil data langganan")
	}
	return &sub, nil
}

func GetAllSubscriptions() ([]models.Subscription, *utils.AppError) {
	var subs []models.Subscription
	err := config.DB.Preload("WifiPackage").Preload("Customer").Preload("CreatedBy").Order("created_at DESC").Find(&subs).Error
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil semua data langganan")
	}
	return subs, nil
}

func DeleteSubscription(id string) *utils.AppError {
	var appErr *utils.AppError
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var initial models.Subscription
		if err := tx.Select("id", "customer_id").First(&initial, id).Error; err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Data langganan tidak ditemukan")
			return err
		}
		var customer models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&customer, initial.CustomerID).Error; err != nil {
			appErr = utils.NewAppError(http.StatusConflict, "Customer langganan tidak ditemukan")
			return err
		}
		var sub models.Subscription
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&sub, id).Error; err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Data langganan tidak ditemukan")
			return err
		}
		var pending models.PaymentSubmission
		if err := tx.Where("customer_id = ? AND status = ?", sub.CustomerID, models.PaymentSubmissionPending).First(&pending).Error; err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Selesaikan pemeriksaan pembayaran yang masih menunggu sebelum menghapus langganan")
			return errors.New(appErr.Message)
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pengajuan pembayaran")
			return err
		}
		if err := tx.Delete(&sub).Error; err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal menghapus data langganan")
			return err
		}
		return nil
	})
	if err != nil {
		if appErr != nil {
			return appErr
		}
		return utils.NewAppError(http.StatusInternalServerError, "Gagal menghapus data langganan")
	}
	return nil
}
