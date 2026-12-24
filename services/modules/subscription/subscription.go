package subscriptionServicesModules

import (
	"app-netverse/database"
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"app-netverse/config"
	"app-netverse/constants"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/dto"
	"app-netverse/utils"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func CreateOrUpdateSubscription(customerID, wifiPackageID uint, billingDay int, nextDueDate time.Time, status string, createdByID uint) (*dto.Subscription, *utils.AppError) {
	if billingDay < 1 || billingDay > 31 {
		return nil, utils.NewAppError(http.StatusBadRequest, "Tanggal penagihan harus antara 1 sampai 31")
	}
	validStatus := map[string]bool{"active": true, "suspended": true, "cancelled": true}
	if !validStatus[status] {
		status = "active"
	}

	q := query.Use(config.DB)
	var subscription *models.Subscription
	var appErr *utils.AppError
	err := q.Transaction(func(tx *query.Query) error {
		ctx := context.Background()
		customerID64 := database.IDFromUint(customerID)
		customer, err := tx.User.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(tx.User.ID.Eq(customerID64)).First()
		if err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Pelanggan tidak ditemukan")
			return err
		}
		if customer.Role != string(constants.RoleCustomer) {
			appErr = utils.NewAppError(http.StatusBadRequest, "Pengguna terpilih bukan merupakan pelanggan")
			return errors.New(appErr.Message)
		}

		wifiPackage, err := tx.WifiPackage.WithContext(ctx).Where(tx.WifiPackage.ID.Eq(database.IDFromUint(wifiPackageID))).First()
		if err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Paket WiFi tidak ditemukan")
			return err
		}

		existing, err := tx.Subscription.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(tx.Subscription.CustomerID.Eq(customerID64)).First()
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa data langganan")
			return err
		}
		if err == nil {
			_, pendingErr := tx.PaymentSubmission.WithContext(ctx).
				Where(tx.PaymentSubmission.CustomerID.Eq(customerID64), tx.PaymentSubmission.Status.Eq(constants.PaymentSubmissionPending)).First()
			if pendingErr == nil {
				appErr = utils.NewAppError(http.StatusConflict, "Selesaikan pemeriksaan pembayaran yang masih menunggu sebelum mengubah langganan")
				return errors.New(appErr.Message)
			}
			if !errors.Is(pendingErr, gorm.ErrRecordNotFound) {
				appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pengajuan pembayaran")
				return pendingErr
			}
		}

		startedAt := utils.BillingNow()
		statusValue := status
		createdByID64 := database.IDFromUint(createdByID)
		if err == nil {
			subscription = existing
			previousStatus := ""
			if existing.Status != nil {
				previousStatus = *existing.Status
			}
			subscription.WifiPackageID = wifiPackage.ID
			subscription.BillingDay = int64(billingDay)
			subscription.NextDueDate = nextDueDate
			subscription.Status = &statusValue
			subscription.CreatedByID = &createdByID64
			if status == "active" && previousStatus != "active" {
				subscription.StartedAt = &startedAt
				subscription.CancelledAt = nil
			} else if status == "cancelled" && previousStatus != "cancelled" {
				subscription.CancelledAt = &startedAt
			}
			if err := tx.Subscription.WithContext(ctx).Save(subscription); err != nil {
				appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui langganan")
				return err
			}
		} else {
			subscription = &models.Subscription{
				CustomerID:    customerID64,
				WifiPackageID: wifiPackage.ID,
				BillingDay:    int64(billingDay),
				NextDueDate:   nextDueDate,
				StartedAt:     &startedAt,
				Status:        &statusValue,
				CreatedByID:   &createdByID64,
			}
			if status == "cancelled" {
				subscription.CancelledAt = &startedAt
			}
			if err := tx.Subscription.WithContext(ctx).Create(subscription); err != nil {
				appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal membuat langganan baru")
				return err
			}
		}
		return nil
	})
	if err != nil {
		if appErr != nil {
			return nil, appErr
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal menyimpan langganan")
	}
	return attachSubscriptionRelations(q, subscription), nil
}

func GetSubscriptionByCustomerID(customerID string) (*dto.Subscription, *utils.AppError) {
	customerID64, err := database.ParseID(customerID)
	if err != nil {
		return nil, utils.NewAppError(http.StatusBadRequest, "ID pelanggan tidak valid")
	}
	q := query.Use(config.DB)
	subscription, err := q.Subscription.WithContext(context.Background()).
		Where(q.Subscription.CustomerID.Eq(customerID64)).First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil data langganan")
	}
	return attachSubscriptionRelations(q, subscription), nil
}

func GetAllSubscriptions() ([]dto.Subscription, *utils.AppError) {
	q := query.Use(config.DB)
	subscriptions, err := q.Subscription.WithContext(context.Background()).Order(q.Subscription.CreatedAt.Desc()).Find()
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil semua data langganan")
	}
	result := make([]dto.Subscription, 0, len(subscriptions))
	for _, subscription := range subscriptions {
		result = append(result, *attachSubscriptionRelations(q, subscription))
	}
	return result, nil
}

func DeleteSubscription(id string) *utils.AppError {
	subscriptionID, err := database.ParseID(id)
	if err != nil {
		return utils.NewAppError(http.StatusNotFound, "Data langganan tidak ditemukan")
	}
	q := query.Use(config.DB)
	var appErr *utils.AppError
	err = q.Transaction(func(tx *query.Query) error {
		ctx := context.Background()
		subscription, err := tx.Subscription.WithContext(ctx).Where(tx.Subscription.ID.Eq(subscriptionID)).First()
		if err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Data langganan tidak ditemukan")
			return err
		}
		if _, err := tx.User.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(tx.User.ID.Eq(subscription.CustomerID)).First(); err != nil {
			appErr = utils.NewAppError(http.StatusConflict, "Customer langganan tidak ditemukan")
			return err
		}
		_, err = tx.PaymentSubmission.WithContext(ctx).
			Where(tx.PaymentSubmission.CustomerID.Eq(subscription.CustomerID), tx.PaymentSubmission.Status.Eq(constants.PaymentSubmissionPending)).First()
		if err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Selesaikan pemeriksaan pembayaran yang masih menunggu sebelum menghapus langganan")
			return errors.New(appErr.Message)
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pengajuan pembayaran")
			return err
		}
		if _, err := tx.Subscription.WithContext(ctx).Delete(subscription); err != nil {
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

func GetMySubscription(customerID uint) (*dto.Subscription, *utils.AppError) {
	subscription, appErr := GetSubscriptionByCustomerID(strconv.FormatUint(uint64(customerID), 10))
	if appErr != nil || subscription == nil {
		return nil, appErr
	}
	return subscription, nil
}

func StartCustomerSubscription(customerID, wifiPackageID uint) (*dto.Subscription, *utils.AppError) {
	var subscription *models.Subscription
	var appErr *utils.AppError
	q := query.Use(config.DB)
	err := q.Transaction(func(tx *query.Query) error {
		ctx := context.Background()
		customerID64 := database.IDFromUint(customerID)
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
			Where(tx.WifiPackage.ID.Eq(database.IDFromUint(wifiPackageID))).First()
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

		startedAt := utils.BillingNow()
		billingDay := startedAt.Day()
		status := "active"
		createdByID := customerID64
		subscription = &models.Subscription{
			CustomerID:    customerID64,
			WifiPackageID: wifiPackage.ID,
			BillingDay:    int64(billingDay),
			NextDueDate:   utils.NextBillingDate(startedAt, billingDay),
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

func CancelCustomerSubscription(customerID uint) (*dto.Subscription, *utils.AppError) {
	var subscription *models.Subscription
	var appErr *utils.AppError
	q := query.Use(config.DB)
	err := q.Transaction(func(tx *query.Query) error {
		ctx := context.Background()
		customerID64 := database.IDFromUint(customerID)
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

		cancelledAt := utils.BillingNow()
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

func attachSubscriptionRelations(q *query.Query, subscription *models.Subscription) *dto.Subscription {
	response := &dto.Subscription{Subscription: *subscription}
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
