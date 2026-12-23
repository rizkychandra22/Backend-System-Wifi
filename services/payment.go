package services

import (
	"errors"
	"net/http"
	"system-wifi/config"
	"system-wifi/database/models"
	"system-wifi/utils"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func CreatePayment(customerID, _ uint, createdByID uint, paymentMethod string) (*models.Payment, *utils.AppError) {
	var payment models.Payment
	var appErr *utils.AppError
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var customer models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&customer, customerID).Error; err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Pelanggan tidak ditemukan")
			return err
		}
		if customer.Role != models.RoleCustomer {
			appErr = utils.NewAppError(http.StatusBadRequest, "Pengguna bukan pelanggan")
			return errors.New(appErr.Message)
		}

		var subscription models.Subscription
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("WifiPackage").Where("customer_id = ? AND status = ?", customerID, "active").First(&subscription).Error; err != nil {
			appErr = utils.NewAppError(http.StatusForbidden, "Pelanggan tidak memiliki langganan aktif atau langganan telah dinonaktifkan")
			return err
		}
		period := billingDate(subscription.NextDueDate)

		var pending models.PaymentSubmission
		if err := tx.Where("customer_id = ? AND billing_period = ? AND status = ?", customerID, period, models.PaymentSubmissionPending).First(&pending).Error; err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Bukti pembayaran bulan ini masih menunggu pemeriksaan")
			return errors.New(appErr.Message)
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa data pembayaran")
			return err
		}

		var existingPayment models.Payment
		if err := tx.Where("customer_id = ? AND billing_period = ?", customerID, period).First(&existingPayment).Error; err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Pembayaran bulan ini sudah tercatat")
			return errors.New(appErr.Message)
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pembayaran bulan ini")
			return err
		}

		paymentMethod, valid := normalizeStaffPaymentMethod(paymentMethod)
		if !valid {
			appErr = utils.NewAppError(http.StatusBadRequest, "Metode pembayaran tidak valid")
			return errors.New(appErr.Message)
		}
		packagePrice, ppn, totalAmount := calculateBillAmounts(subscription.WifiPackage.Price)
		invoiceNumber, err := newInvoiceNumber()
		if err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal membuat nomor invoice")
			return err
		}
		payment = models.Payment{
			CustomerID:    customerID,
			WifiPackageID: subscription.WifiPackageID,
			PackagePrice:  packagePrice,
			PPN:           ppn,
			TotalAmount:   totalAmount,
			Status:        "paid",
			PaymentMethod: paymentMethod,
			InvoiceNumber: invoiceNumber,
			BillingPeriod: &period,
			CreatedByID:   &createdByID,
		}
		if err := tx.Create(&payment).Error; err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal mencatat pembayaran")
			return err
		}

		subscription.NextDueDate = nextBillingDate(subscription.NextDueDate, subscription.BillingDay)
		if err := tx.Save(&subscription).Error; err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui jatuh tempo langganan")
			return err
		}
		return nil
	})
	if err != nil {
		if appErr != nil {
			return nil, appErr
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mencatat pembayaran")
	}
	return &payment, nil
}

func GetCustomerPayments(customerID string) ([]models.Payment, *utils.AppError) {
	var payments []models.Payment
	if err := config.DB.Preload("Customer").Preload("WifiPackage").Preload("CreatedBy").Where("customer_id = ?", customerID).Order("created_at desc").Find(&payments).Error; err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil data pembayaran")
	}
	return payments, nil
}

func GetPaymentByID(id string) (*models.Payment, *utils.AppError) {
	var payment models.Payment
	if err := config.DB.Preload("Customer").Preload("WifiPackage").Preload("CreatedBy").First(&payment, id).Error; err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pembayaran tidak ditemukan")
	}
	return &payment, nil
}

func GetAllPayments() ([]models.Payment, *utils.AppError) {
	var payments []models.Payment
	if err := config.DB.Preload("Customer").Preload("WifiPackage").Preload("CreatedBy").Order("created_at desc").Find(&payments).Error; err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil seluruh data pembayaran")
	}
	return payments, nil
}

func UpdatePayment(id string, customerID, wifiPackageID uint, paymentMethod string) (*models.Payment, *utils.AppError) {
	var payment models.Payment
	if err := config.DB.First(&payment, id).Error; err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pembayaran tidak ditemukan")
	}
	if payment.SubmissionID != nil {
		return nil, utils.NewAppError(http.StatusConflict, "Pembayaran hasil verifikasi bukti tidak dapat diubah")
	}

	var customer models.User
	if err := config.DB.First(&customer, customerID).Error; err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pelanggan tidak ditemukan")
	}
	if customer.Role != models.RoleCustomer {
		return nil, utils.NewAppError(http.StatusBadRequest, "Pengguna bukan pelanggan")
	}
	if payment.BillingPeriod != nil && (payment.CustomerID != customerID || payment.WifiPackageID != wifiPackageID) {
		return nil, utils.NewAppError(http.StatusConflict, "Customer dan paket pada pembayaran periode tidak dapat diubah")
	}

	var ws models.WifiPackage
	if err := config.DB.First(&ws, wifiPackageID).Error; err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Layanan WiFi tidak ditemukan")
	}

	if payment.BillingPeriod == nil {
		packagePrice, ppn, totalAmount := calculateBillAmounts(ws.Price)
		payment.CustomerID = customerID
		payment.WifiPackageID = wifiPackageID
		payment.PackagePrice = packagePrice
		payment.PPN = ppn
		payment.TotalAmount = totalAmount
	}
	method, valid := normalizeStaffPaymentMethod(paymentMethod)
	if !valid {
		return nil, utils.NewAppError(http.StatusBadRequest, "Metode pembayaran tidak valid")
	}
	payment.PaymentMethod = method

	if err := config.DB.Save(&payment).Error; err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui pembayaran")
	}

	return &payment, nil
}

func DeletePayment(id string) *utils.AppError {
	var payment models.Payment
	if err := config.DB.First(&payment, id).Error; err != nil {
		return utils.NewAppError(http.StatusNotFound, "Pembayaran tidak ditemukan")
	}
	if payment.SubmissionID != nil {
		return utils.NewAppError(http.StatusConflict, "Pembayaran yang berasal dari bukti customer tidak dapat dihapus")
	}
	if payment.BillingPeriod == nil {
		if err := config.DB.Delete(&payment).Error; err != nil {
			return utils.NewAppError(http.StatusInternalServerError, "Gagal menghapus pembayaran")
		}
		return nil
	}

	var appErr *utils.AppError
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var lockedPayment models.Payment
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&lockedPayment, id).Error; err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Pembayaran tidak ditemukan")
			return err
		}
		if lockedPayment.SubmissionID != nil || lockedPayment.BillingPeriod == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Pembayaran ini tidak dapat dihapus secara langsung")
			return errors.New(appErr.Message)
		}

		var subscription models.Subscription
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("customer_id = ?", lockedPayment.CustomerID).First(&subscription).Error; err != nil {
			appErr = utils.NewAppError(http.StatusConflict, "Langganan pembayaran tidak ditemukan")
			return err
		}
		period := billingDate(*lockedPayment.BillingPeriod)
		expectedNextDueDate := nextBillingDate(period, subscription.BillingDay)
		if billingDate(subscription.NextDueDate) != billingDate(expectedNextDueDate) {
			appErr = utils.NewAppError(http.StatusConflict, "Pembayaran tidak dapat dihapus karena langganan sudah melewati periode ini")
			return errors.New(appErr.Message)
		}

		var laterPayment models.Payment
		if err := tx.Where("customer_id = ? AND billing_period > ?", lockedPayment.CustomerID, period).First(&laterPayment).Error; err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Pembayaran periode lama tidak dapat dihapus setelah ada pembayaran periode berikutnya")
			return errors.New(appErr.Message)
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pembayaran periode berikutnya")
			return err
		}

		subscription.NextDueDate = period
		if err := tx.Save(&subscription).Error; err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal mengembalikan jatuh tempo langganan")
			return err
		}
		if err := tx.Delete(&lockedPayment).Error; err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal menghapus pembayaran")
			return err
		}
		return nil
	})
	if err != nil {
		if appErr != nil {
			return appErr
		}
		return utils.NewAppError(http.StatusInternalServerError, "Gagal menghapus pembayaran")
	}
	return nil
}
