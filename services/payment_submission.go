package services

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"app-netverse/config"
	"app-netverse/constants"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/dto/modules"
	"app-netverse/utils"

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
	q := query.Use(config.DB)
	customerID64 := databaseIDFromUint(customerID)
	subscription, err := q.Subscription.WithContext(context.Background()).
		Where(q.Subscription.CustomerID.Eq(customerID64), q.Subscription.Status.Eq("active")).First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil tagihan berjalan")
	}
	wifiPackage, err := q.WifiPackage.WithContext(context.Background()).Where(q.WifiPackage.ID.Eq(subscription.WifiPackageID)).First()
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil paket langganan")
	}

	period := billingDate(subscription.NextDueDate)
	packagePrice, ppn, totalAmount := calculateBillAmounts(wifiPackage.Price)
	bill := &CurrentBill{
		CustomerID:     customerID,
		SubscriptionID: uint(subscription.ID),
		WifiPackage:    *wifiPackage,
		BillingPeriod:  period,
		BillingDay:     int(subscription.BillingDay),
		PackagePrice:   packagePrice,
		PPN:            ppn,
		TotalAmount:    totalAmount,
		Status:         "unpaid",
		CanSubmit:      true,
	}

	payment, err := q.Payment.WithContext(context.Background()).
		Where(q.Payment.CustomerID.Eq(customerID64), q.Payment.BillingPeriod.Eq(period)).First()
	if err == nil {
		bill.Status = "paid"
		bill.CanSubmit = false
		if payment.SubmissionID != nil {
			id := uint(*payment.SubmissionID)
			bill.SubmissionID = &id
		}
		return bill, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pembayaran bulan ini")
	}

	pending, err := q.PaymentSubmission.WithContext(context.Background()).
		Where(q.PaymentSubmission.CustomerID.Eq(customerID64), q.PaymentSubmission.BillingPeriod.Eq(period), q.PaymentSubmission.Status.Eq(constants.PaymentSubmissionPending)).First()
	if err == nil {
		bill.Status = constants.PaymentSubmissionPending
		bill.CanSubmit = false
		submissionID := uint(pending.ID)
		bill.SubmissionID = &submissionID
		return bill, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pembayaran")
	}

	rejected, err := q.PaymentSubmission.WithContext(context.Background()).
		Where(q.PaymentSubmission.CustomerID.Eq(customerID64), q.PaymentSubmission.BillingPeriod.Eq(period), q.PaymentSubmission.Status.Eq(constants.PaymentSubmissionRejected)).
		Order(q.PaymentSubmission.CreatedAt.Desc()).First()
	if err == nil {
		bill.Status = constants.PaymentSubmissionRejected
		submissionID := uint(rejected.ID)
		bill.SubmissionID = &submissionID
		bill.RejectionReason = rejected.RejectionReason
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa riwayat pembayaran")
	}
	return bill, nil
}

func CreatePaymentSubmission(customerID uint, method, proofPath string) (*modules.PaymentSubmission, *utils.AppError) {
	method, valid := normalizeCustomerPaymentMethod(method)
	if !valid {
		return nil, utils.NewAppError(http.StatusBadRequest, "Metode pembayaran harus BCA, Dana, atau Qris")
	}

	var submission *models.PaymentSubmission
	var appErr *utils.AppError
	q := query.Use(config.DB)
	err := q.Transaction(func(tx *query.Query) error {
		ctx := context.Background()
		customerID64 := databaseIDFromUint(customerID)
		customer, err := tx.User.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(tx.User.ID.Eq(customerID64)).First()
		if err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Customer tidak ditemukan")
			return err
		}
		if customer.Role != string(constants.RoleCustomer) {
			appErr = utils.NewAppError(http.StatusForbidden, "Hanya customer yang dapat mengirim bukti pembayaran")
			return errors.New(appErr.Message)
		}
		subscription, err := tx.Subscription.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(tx.Subscription.CustomerID.Eq(customerID64), tx.Subscription.Status.Eq("active")).First()
		if err != nil {
			appErr = utils.NewAppError(http.StatusConflict, "Langganan aktif tidak ditemukan")
			return err
		}
		wifiPackage, err := tx.WifiPackage.WithContext(ctx).Where(tx.WifiPackage.ID.Eq(subscription.WifiPackageID)).First()
		if err != nil {
			appErr = utils.NewAppError(http.StatusConflict, "Paket langganan tidak ditemukan")
			return err
		}

		period := billingDate(subscription.NextDueDate)
		_, err = tx.Payment.WithContext(ctx).
			Where(tx.Payment.CustomerID.Eq(customerID64), tx.Payment.BillingPeriod.Eq(period)).First()
		if err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Tagihan untuk bulan ini sudah lunas")
			return errors.New(appErr.Message)
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pembayaran bulan ini")
			return err
		}
		_, err = tx.PaymentSubmission.WithContext(ctx).
			Where(tx.PaymentSubmission.CustomerID.Eq(customerID64), tx.PaymentSubmission.BillingPeriod.Eq(period), tx.PaymentSubmission.Status.Eq(constants.PaymentSubmissionPending)).First()
		if err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Bukti pembayaran bulan ini masih menunggu pemeriksaan")
			return errors.New(appErr.Message)
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pembayaran")
			return err
		}

		packagePrice, ppn, totalAmount := calculateBillAmounts(wifiPackage.Price)
		submission = &models.PaymentSubmission{
			CustomerID:     customerID64,
			SubscriptionID: subscription.ID,
			BillingPeriod:  period,
			WifiPackageID:  subscription.WifiPackageID,
			PackagePrice:   packagePrice,
			Ppn:            ppn,
			TotalAmount:    totalAmount,
			PaymentMethod:  method,
			ProofPath:      proofPath,
			Status:         constants.PaymentSubmissionPending,
		}
		if err := tx.PaymentSubmission.WithContext(ctx).Create(submission); err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal menyimpan pembayaran")
			return err
		}
		return nil
	})
	if err != nil {
		if appErr != nil {
			return nil, appErr
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal menyimpan pembayaran")
	}
	return attachPaymentSubmissionRelation(q, submission), nil
}

func GetPaymentSubmissions(status string, requesterID uint, requesterRole string) ([]modules.PaymentSubmission, *utils.AppError) {
	q := query.Use(config.DB)
	ctx := context.Background()
	submissionsQuery := q.PaymentSubmission.WithContext(ctx)
	if requesterRole == string(constants.RoleEmployee) {
		customers, err := q.User.WithContext(ctx).Where(q.User.RegisteredByID.Eq(databaseIDFromUint(requesterID))).Find()
		if err != nil {
			return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pelanggan karyawan")
		}
		customerIDs := make([]int64, 0, len(customers))
		for _, customer := range customers {
			customerIDs = append(customerIDs, customer.ID)
		}
		if len(customerIDs) == 0 {
			return []modules.PaymentSubmission{}, nil
		}
		submissionsQuery = submissionsQuery.Where(q.PaymentSubmission.CustomerID.In(customerIDs...))
	}
	if status != "" {
		switch status {
		case constants.PaymentSubmissionPending, constants.PaymentSubmissionApproved, constants.PaymentSubmissionRejected:
			submissionsQuery = submissionsQuery.Where(q.PaymentSubmission.Status.Eq(status))
		default:
			return nil, utils.NewAppError(http.StatusBadRequest, "Filter status tidak valid")
		}
	}
	submissions, err := submissionsQuery.Order(q.PaymentSubmission.CreatedAt.Desc()).Find()
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil pembayaran")
	}
	return attachPaymentSubmissionRelations(q, submissions), nil
}

func GetPaymentSubmissionProofPath(id string, requesterID uint, requesterRole string) (string, *utils.AppError) {
	submissionID, err := parseDatabaseID(id)
	if err != nil {
		return "", utils.NewAppError(http.StatusNotFound, "Bukti pembayaran tidak ditemukan")
	}
	q := query.Use(config.DB)
	submission, err := q.PaymentSubmission.WithContext(context.Background()).Where(q.PaymentSubmission.ID.Eq(submissionID)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", utils.NewAppError(http.StatusNotFound, "Bukti pembayaran tidak ditemukan")
		}
		return "", utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil bukti pembayaran")
	}
	if requesterRole == string(constants.RoleCustomer) && submission.CustomerID != databaseIDFromUint(requesterID) {
		return "", utils.NewAppError(http.StatusForbidden, "Anda tidak memiliki akses ke bukti pembayaran ini")
	}
	if requesterRole != string(constants.RoleCustomer) && requesterRole != string(constants.RoleAdmin) && requesterRole != string(constants.RoleEmployee) {
		return "", utils.NewAppError(http.StatusForbidden, "Anda tidak memiliki akses ke bukti pembayaran ini")
	}
	if requesterRole == string(constants.RoleEmployee) {
		customer, err := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(submission.CustomerID)).First()
		if err != nil {
			return "", utils.NewAppError(http.StatusNotFound, "Customer pengajuan tidak ditemukan")
		}
		if customer.RegisteredByID == nil || *customer.RegisteredByID != databaseIDFromUint(requesterID) {
			return "", utils.NewAppError(http.StatusForbidden, "Anda tidak memiliki akses ke bukti pembayaran ini")
		}
	}
	return submission.ProofPath, nil
}

func ReviewPaymentSubmission(id string, reviewerID uint, reviewerRole, status, rejectionReason string) (*modules.PaymentSubmission, *utils.AppError) {
	status = strings.ToLower(strings.TrimSpace(status))
	rejectionReason = strings.TrimSpace(rejectionReason)
	if status != constants.PaymentSubmissionApproved && status != constants.PaymentSubmissionRejected {
		return nil, utils.NewAppError(http.StatusBadRequest, "Status review harus approved atau rejected")
	}
	if status == constants.PaymentSubmissionRejected && rejectionReason == "" {
		return nil, utils.NewAppError(http.StatusBadRequest, "Alasan penolakan wajib diisi")
	}
	if len(rejectionReason) > 1000 {
		return nil, utils.NewAppError(http.StatusBadRequest, "Alasan penolakan maksimal 1000 karakter")
	}
	submissionID, err := parseDatabaseID(id)
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pengajuan pembayaran tidak ditemukan")
	}

	q := query.Use(config.DB)
	var submission *models.PaymentSubmission
	var appErr *utils.AppError
	err = q.Transaction(func(tx *query.Query) error {
		ctx := context.Background()
		initial, err := tx.PaymentSubmission.WithContext(ctx).Where(tx.PaymentSubmission.ID.Eq(submissionID)).First()
		if err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Pengajuan pembayaran tidak ditemukan")
			return err
		}
		subscription, err := tx.Subscription.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(tx.Subscription.ID.Eq(initial.SubscriptionID)).First()
		if err != nil {
			appErr = utils.NewAppError(http.StatusConflict, "Langganan untuk pengajuan ini tidak ditemukan")
			return err
		}
		submission, err = tx.PaymentSubmission.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(tx.PaymentSubmission.ID.Eq(submissionID)).First()
		if err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Pengajuan pembayaran tidak ditemukan")
			return err
		}
		if submission.Status != constants.PaymentSubmissionPending {
			appErr = utils.NewAppError(http.StatusConflict, "Pengajuan pembayaran ini sudah diproses")
			return errors.New(appErr.Message)
		}
		if reviewerRole == string(constants.RoleEmployee) {
			customer, err := tx.User.WithContext(ctx).Where(tx.User.ID.Eq(submission.CustomerID)).First()
			if err != nil {
				appErr = utils.NewAppError(http.StatusNotFound, "Customer pengajuan tidak ditemukan")
				return err
			}
			if customer.RegisteredByID == nil || *customer.RegisteredByID != databaseIDFromUint(reviewerID) {
				appErr = utils.NewAppError(http.StatusForbidden, "Anda hanya dapat memeriksa pembayaran customer yang Anda daftarkan")
				return errors.New(appErr.Message)
			}
		}
		if subscription.CustomerID != submission.CustomerID {
			appErr = utils.NewAppError(http.StatusConflict, "Data langganan tidak cocok dengan pengajuan pembayaran")
			return errors.New(appErr.Message)
		}
		if status == constants.PaymentSubmissionApproved && (subscription.Status == nil || *subscription.Status != "active" || billingDate(subscription.NextDueDate) != billingDate(submission.BillingPeriod)) {
			appErr = utils.NewAppError(http.StatusConflict, "Periode langganan telah berubah; pengajuan ini tidak dapat diproses")
			return errors.New(appErr.Message)
		}

		reviewedAt := billingNow()
		reviewerID64 := databaseIDFromUint(reviewerID)
		submission.ReviewedByID = &reviewerID64
		submission.ReviewedAt = &reviewedAt
		if status == constants.PaymentSubmissionRejected {
			submission.Status = constants.PaymentSubmissionRejected
			submission.RejectionReason = &rejectionReason
			if err := tx.PaymentSubmission.WithContext(ctx).Save(submission); err != nil {
				appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal menyimpan hasil penolakan pembayaran")
				return err
			}
			return nil
		}

		invoiceNumber, err := newInvoiceNumber()
		if err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal membuat nomor invoice")
			return err
		}
		paidStatus := "paid"
		method := submission.PaymentMethod
		invoice := invoiceNumber
		payment := &models.Payment{
			CustomerID:    submission.CustomerID,
			WifiPackageID: submission.WifiPackageID,
			PackagePrice:  submission.PackagePrice,
			Ppn:           submission.Ppn,
			TotalAmount:   submission.TotalAmount,
			Status:        &paidStatus,
			PaymentMethod: &method,
			InvoiceNumber: &invoice,
			BillingPeriod: &submission.BillingPeriod,
			SubmissionID:  &submission.ID,
			CreatedByID:   &reviewerID64,
		}
		if err := tx.Payment.WithContext(ctx).Create(payment); err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal mencatat pembayaran yang disetujui")
			return err
		}
		subscription.NextDueDate = nextBillingDate(subscription.NextDueDate, int(subscription.BillingDay))
		if err := tx.Subscription.WithContext(ctx).Save(subscription); err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui jatuh tempo langganan")
			return err
		}
		submission.Status = constants.PaymentSubmissionApproved
		paymentID := payment.ID
		submission.PaymentID = &paymentID
		submission.RejectionReason = nil
		if err := tx.PaymentSubmission.WithContext(ctx).Save(submission); err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal menyelesaikan pembayaran")
			return err
		}
		return nil
	})
	if err != nil {
		if appErr != nil {
			return nil, appErr
		}
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memproses pembayaran")
	}
	return attachPaymentSubmissionRelation(q, submission), nil
}

func attachPaymentSubmissionRelations(q *query.Query, submissions []*models.PaymentSubmission) []modules.PaymentSubmission {
	result := make([]modules.PaymentSubmission, 0, len(submissions))
	for _, submission := range submissions {
		result = append(result, *attachPaymentSubmissionRelation(q, submission))
	}
	return result
}

func attachPaymentSubmissionRelation(q *query.Query, submission *models.PaymentSubmission) *modules.PaymentSubmission {
	response := &modules.PaymentSubmission{PaymentSubmission: *submission}
	if customer, err := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(submission.CustomerID)).First(); err == nil {
		response.Customer = customer
	}
	if wifiPackage, err := q.WifiPackage.WithContext(context.Background()).Where(q.WifiPackage.ID.Eq(submission.WifiPackageID)).First(); err == nil {
		response.WifiPackage = wifiPackage
	}
	if submission.ReviewedByID != nil {
		if reviewer, err := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(*submission.ReviewedByID)).First(); err == nil {
			response.ReviewedBy = reviewer
		}
	}
	return response
}
