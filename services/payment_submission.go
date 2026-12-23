package services

import (
	"errors"
	"net/http"
	"strings"
	"system-wifi/config"
	"system-wifi/database/models"
	"system-wifi/utils"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CurrentBill struct {
	CustomerID      uint               `json:"customer_id"`
	SubscriptionID  uint               `json:"subscription_id"`
	WifiPackage     models.WifiPackage `json:"wifi_package"`
	BillingPeriod   time.Time          `json:"billing_period"`
	BillingDay      int                `json:"billing_day"`
	PackagePrice    float64            `json:"package_price"`
	PPN             float64            `json:"ppn"`
	TotalAmount     float64            `json:"total_amount"`
	Status          string             `json:"status"`
	CanSubmit       bool               `json:"can_submit"`
	SubmissionID    *uint              `json:"submission_id,omitempty"`
	RejectionReason *string            `json:"rejection_reason,omitempty"`
}

func normalizeCustomerPaymentMethod(method string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(method)) {
	case "bca":
		return "BCA", true
	case "dana":
		return "Dana", true
	case "qris":
		return "Qris", true
	default:
		return "", false
	}
}

func GetCurrentBill(customerID uint) (*CurrentBill, *utils.AppError) {
	var subscription models.Subscription
	if err := config.DB.Preload("WifiPackage").Where("customer_id = ? AND status = ?", customerID, "active").First(&subscription).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil tagihan berjalan")
	}

	period := billingDate(subscription.NextDueDate)
	packagePrice, ppn, totalAmount := calculateBillAmounts(subscription.WifiPackage.Price)
	bill := &CurrentBill{
		CustomerID:     customerID,
		SubscriptionID: subscription.ID,
		WifiPackage:    *subscription.WifiPackage,
		BillingPeriod:  period,
		BillingDay:     subscription.BillingDay,
		PackagePrice:   packagePrice,
		PPN:            ppn,
		TotalAmount:    totalAmount,
		Status:         "unpaid",
		CanSubmit:      true,
	}

	var payment models.Payment
	if err := config.DB.Where("customer_id = ? AND billing_period = ?", customerID, period).First(&payment).Error; err == nil {
		bill.Status = "paid"
		bill.CanSubmit = false
		bill.SubmissionID = payment.SubmissionID
		return bill, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pembayaran bulan ini")
	}

	var pending models.PaymentSubmission
	if err := config.DB.Where("customer_id = ? AND billing_period = ? AND status = ?", customerID, period, models.PaymentSubmissionPending).First(&pending).Error; err == nil {
		bill.Status = models.PaymentSubmissionPending
		bill.CanSubmit = false
		bill.SubmissionID = &pending.ID
		return bill, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pembayaran")
	}

	var latestRejected models.PaymentSubmission
	if err := config.DB.Where("customer_id = ? AND billing_period = ? AND status = ?", customerID, period, models.PaymentSubmissionRejected).Order("created_at DESC").First(&latestRejected).Error; err == nil {
		bill.Status = models.PaymentSubmissionRejected
		bill.SubmissionID = &latestRejected.ID
		bill.RejectionReason = latestRejected.RejectionReason
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa riwayat pembayaran")
	}

	return bill, nil
}

func CreatePaymentSubmission(customerID uint, method, proofPath string) (*models.PaymentSubmission, *utils.AppError) {
	method, valid := normalizeCustomerPaymentMethod(method)
	if !valid {
		return nil, utils.NewAppError(http.StatusBadRequest, "Metode pembayaran harus BCA, Dana, atau Qris")
	}

	var submission models.PaymentSubmission
	var appErr *utils.AppError
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var customer models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&customer, customerID).Error; err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Customer tidak ditemukan")
			return err
		}
		if customer.Role != models.RoleCustomer {
			appErr = utils.NewAppError(http.StatusForbidden, "Hanya customer yang dapat mengirim bukti pembayaran")
			return errors.New(appErr.Message)
		}

		var subscription models.Subscription
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("WifiPackage").Where("customer_id = ? AND status = ?", customerID, "active").First(&subscription).Error; err != nil {
			appErr = utils.NewAppError(http.StatusConflict, "Langganan aktif tidak ditemukan")
			return err
		}

		period := billingDate(subscription.NextDueDate)
		var payment models.Payment
		if err := tx.Where("customer_id = ? AND billing_period = ?", customerID, period).First(&payment).Error; err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Tagihan untuk bulan ini sudah lunas")
			return errors.New(appErr.Message)
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pembayaran bulan ini")
			return err
		}

		var pending models.PaymentSubmission
		if err := tx.Where("customer_id = ? AND billing_period = ? AND status = ?", customerID, period, models.PaymentSubmissionPending).First(&pending).Error; err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Bukti pembayaran bulan ini masih menunggu pemeriksaan")
			return errors.New(appErr.Message)
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pembayaran")
			return err
		}

		packagePrice, ppn, totalAmount := calculateBillAmounts(subscription.WifiPackage.Price)
		submission = models.PaymentSubmission{
			CustomerID:     customerID,
			SubscriptionID: subscription.ID,
			BillingPeriod:  period,
			WifiPackageID:  subscription.WifiPackageID,
			PackagePrice:   packagePrice,
			PPN:            ppn,
			TotalAmount:    totalAmount,
			PaymentMethod:  method,
			ProofPath:      proofPath,
			Status:         models.PaymentSubmissionPending,
		}
		if err := tx.Create(&submission).Error; err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal menyimpan pembayaran")
			return err
		}
		return tx.Preload("Customer").Preload("WifiPackage").First(&submission, submission.ID).Error
	})
	if err != nil {
		if appErr != nil {
			return nil, appErr
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal menyimpan pembayaran")
	}
	return &submission, nil
}

func GetPaymentSubmissions(status string, requesterID uint, requesterRole string) ([]models.PaymentSubmission, *utils.AppError) {
	query := config.DB.Preload("Customer").Preload("WifiPackage").Preload("ReviewedBy").Order("payment_submissions.created_at DESC")
	if requesterRole == string(models.RoleEmployee) {
		query = query.Joins("JOIN users ON users.id = payment_submissions.customer_id").Where("users.registered_by_id = ?", requesterID)
	}
	if status != "" {
		switch status {
		case models.PaymentSubmissionPending, models.PaymentSubmissionApproved, models.PaymentSubmissionRejected:
			query = query.Where("status = ?", status)
		default:
			return nil, utils.NewAppError(http.StatusBadRequest, "Filter status tidak valid")
		}
	}

	var submissions []models.PaymentSubmission
	if err := query.Find(&submissions).Error; err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil pembayaran")
	}
	return submissions, nil
}

func GetPaymentSubmissionProofPath(id string, requesterID uint, requesterRole string) (string, *utils.AppError) {
	var submission models.PaymentSubmission
	if err := config.DB.Select("id", "customer_id", "proof_path").First(&submission, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", utils.NewAppError(http.StatusNotFound, "Bukti pembayaran tidak ditemukan")
		}
		return "", utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil bukti pembayaran")
	}
	if requesterRole == string(models.RoleCustomer) && submission.CustomerID != requesterID {
		return "", utils.NewAppError(http.StatusForbidden, "Anda tidak memiliki akses ke bukti pembayaran ini")
	}
	if requesterRole != string(models.RoleCustomer) && requesterRole != string(models.RoleAdmin) && requesterRole != string(models.RoleEmployee) {
		return "", utils.NewAppError(http.StatusForbidden, "Anda tidak memiliki akses ke bukti pembayaran ini")
	}
	if requesterRole == string(models.RoleEmployee) {
		var customer models.User
		if err := config.DB.Select("id", "registered_by_id").First(&customer, submission.CustomerID).Error; err != nil {
			return "", utils.NewAppError(http.StatusNotFound, "Customer pengajuan tidak ditemukan")
		}
		if customer.RegisteredByID == nil || *customer.RegisteredByID != requesterID {
			return "", utils.NewAppError(http.StatusForbidden, "Anda tidak memiliki akses ke bukti pembayaran ini")
		}
	}
	return submission.ProofPath, nil
}

func ReviewPaymentSubmission(id string, reviewerID uint, reviewerRole, status, rejectionReason string) (*models.PaymentSubmission, *utils.AppError) {
	status = strings.ToLower(strings.TrimSpace(status))
	rejectionReason = strings.TrimSpace(rejectionReason)
	if status != models.PaymentSubmissionApproved && status != models.PaymentSubmissionRejected {
		return nil, utils.NewAppError(http.StatusBadRequest, "Status review harus approved atau rejected")
	}
	if status == models.PaymentSubmissionRejected && rejectionReason == "" {
		return nil, utils.NewAppError(http.StatusBadRequest, "Alasan penolakan wajib diisi")
	}
	if len(rejectionReason) > 1000 {
		return nil, utils.NewAppError(http.StatusBadRequest, "Alasan penolakan maksimal 1000 karakter")
	}

	var submission models.PaymentSubmission
	var appErr *utils.AppError
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var initial models.PaymentSubmission
		if err := tx.Select("id", "subscription_id", "customer_id").First(&initial, id).Error; err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Pengajuan pembayaran tidak ditemukan")
			return err
		}

		var subscription models.Subscription
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&subscription, initial.SubscriptionID).Error; err != nil {
			appErr = utils.NewAppError(http.StatusConflict, "Langganan untuk pengajuan ini tidak ditemukan")
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&submission, id).Error; err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Pengajuan pembayaran tidak ditemukan")
			return err
		}
		if submission.Status != models.PaymentSubmissionPending {
			appErr = utils.NewAppError(http.StatusConflict, "Pengajuan pembayaran ini sudah diproses")
			return errors.New(appErr.Message)
		}
		if reviewerRole == string(models.RoleEmployee) {
			var customer models.User
			if err := tx.Select("id", "registered_by_id").First(&customer, submission.CustomerID).Error; err != nil {
				appErr = utils.NewAppError(http.StatusNotFound, "Customer pengajuan tidak ditemukan")
				return err
			}
			if customer.RegisteredByID == nil || *customer.RegisteredByID != reviewerID {
				appErr = utils.NewAppError(http.StatusForbidden, "Anda hanya dapat memeriksa pembayaran customer yang Anda daftarkan")
				return errors.New(appErr.Message)
			}
		}
		if subscription.CustomerID != submission.CustomerID {
			appErr = utils.NewAppError(http.StatusConflict, "Data langganan tidak cocok dengan pengajuan pembayaran")
			return errors.New(appErr.Message)
		}
		if status == models.PaymentSubmissionApproved && (subscription.Status != "active" || billingDate(subscription.NextDueDate) != billingDate(submission.BillingPeriod)) {
			appErr = utils.NewAppError(http.StatusConflict, "Periode langganan telah berubah; pengajuan ini tidak dapat diproses")
			return errors.New(appErr.Message)
		}

		reviewedAt := billingNow()
		submission.ReviewedByID = &reviewerID
		submission.ReviewedAt = &reviewedAt
		if status == models.PaymentSubmissionRejected {
			submission.Status = models.PaymentSubmissionRejected
			submission.RejectionReason = &rejectionReason
			if err := tx.Save(&submission).Error; err != nil {
				appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal menyimpan hasil penolakan pembayaran")
				return err
			}
			return tx.Preload("Customer").Preload("WifiPackage").Preload("ReviewedBy").First(&submission, submission.ID).Error
		}

		invoiceNumber, err := newInvoiceNumber()
		if err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal membuat nomor invoice")
			return err
		}
		createdByID := reviewerID
		payment := models.Payment{
			CustomerID:    submission.CustomerID,
			WifiPackageID: submission.WifiPackageID,
			PackagePrice:  submission.PackagePrice,
			PPN:           submission.PPN,
			TotalAmount:   submission.TotalAmount,
			Status:        "paid",
			PaymentMethod: submission.PaymentMethod,
			InvoiceNumber: invoiceNumber,
			BillingPeriod: &submission.BillingPeriod,
			SubmissionID:  &submission.ID,
			CreatedByID:   &createdByID,
		}
		if err := tx.Create(&payment).Error; err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal mencatat pembayaran yang disetujui")
			return err
		}

		subscription.NextDueDate = nextBillingDate(subscription.NextDueDate, subscription.BillingDay)
		if err := tx.Save(&subscription).Error; err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui jatuh tempo langganan")
			return err
		}

		submission.Status = models.PaymentSubmissionApproved
		submission.PaymentID = &payment.ID
		submission.RejectionReason = nil
		if err := tx.Save(&submission).Error; err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal menyelesaikan pembayaran")
			return err
		}
		return tx.Preload("Customer").Preload("WifiPackage").Preload("ReviewedBy").First(&submission, submission.ID).Error
	})
	if err != nil {
		if appErr != nil {
			return nil, appErr
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memproses pembayaran")
	}
	return &submission, nil
}
