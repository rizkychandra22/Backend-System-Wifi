package paymentDomain

import (
	"app-netverse/database"
	"context"
	"errors"
	"net/http"
	"strings"

	"app-netverse/config"
	"app-netverse/constants"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/dto"
	"app-netverse/repositories"
	"app-netverse/utils"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var PaymentSubmission = &paymentSubmission{}

type paymentSubmission struct{}

func (p *paymentSubmission) normalizeCustomerPaymentMethod(method string) (string, bool) {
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

func (p *paymentSubmission) GetCurrentBill(customerID uint) (*dto.CurrentBill, *utils.AppError) {
	q := query.Use(config.DB)
	customerID64 := database.IDFromUint(customerID)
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

	period := utils.BillingPeriodDate(subscription.NextDueDate)
	windowStart, windowEnd, windowOpen := utils.PaymentWindow(subscription.NextDueDate, utils.BillingNow())
	packagePrice, ppn, totalAmount := utils.CalculateBillAmounts(wifiPackage.Price)
	bill := &dto.CurrentBill{
		CustomerID:         customerID,
		SubscriptionID:     uint(subscription.ID),
		WifiPackage:        *wifiPackage,
		BillingPeriod:      period,
		BillingDay:         int(subscription.BillingDay),
		PaymentWindowStart: windowStart,
		PaymentWindowEnd:   windowEnd,
		PackagePrice:       packagePrice,
		PPN:                ppn,
		TotalAmount:        totalAmount,
		Status:             "unpaid",
		CanSubmit:          windowOpen,
	}
	if !windowOpen {
		bill.Status = "window_closed"
	}

	payment, err := q.Payment.WithContext(context.Background()).
		Where(q.Payment.CustomerID.Eq(customerID64), q.Payment.BillingPeriod.Eq(period)).First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		legacyPeriod := period.AddDate(0, 0, -1)
		payment, err = q.Payment.WithContext(context.Background()).
			Where(q.Payment.CustomerID.Eq(customerID64), q.Payment.BillingPeriod.Eq(legacyPeriod)).First()
	}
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
	if errors.Is(err, gorm.ErrRecordNotFound) {
		legacyPeriod := period.AddDate(0, 0, -1)
		pending, err = q.PaymentSubmission.WithContext(context.Background()).
			Where(q.PaymentSubmission.CustomerID.Eq(customerID64), q.PaymentSubmission.BillingPeriod.Eq(legacyPeriod), q.PaymentSubmission.Status.Eq(constants.PaymentSubmissionPending)).First()
	}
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

func (p *paymentSubmission) CreatePaymentSubmission(customerID uint, method, proofPath string) (*dto.PaymentSubmission, *utils.AppError) {
	method, valid := p.normalizeCustomerPaymentMethod(method)
	if !valid {
		return nil, utils.NewAppError(http.StatusBadRequest, "Metode pembayaran harus BCA, Dana, atau Qris")
	}

	var submission *models.PaymentSubmission
	var appErr *utils.AppError
	q := query.Use(config.DB)
	err := q.Transaction(func(tx *query.Query) error {
		ctx := context.Background()
		customerID64 := database.IDFromUint(customerID)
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

		period := utils.BillingPeriodDate(subscription.NextDueDate)
		_, _, windowOpen := utils.PaymentWindow(subscription.NextDueDate, utils.BillingNow())
		if !windowOpen {
			appErr = utils.NewAppError(http.StatusConflict, "Pembayaran hanya dapat diajukan mulai H-7 sampai H+3 dari tanggal jatuh tempo")
			return errors.New(appErr.Message)
		}
		_, err = tx.Payment.WithContext(ctx).
			Where(tx.Payment.CustomerID.Eq(customerID64), tx.Payment.BillingPeriod.Eq(period)).First()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			legacyPeriod := period.AddDate(0, 0, -1)
			_, err = tx.Payment.WithContext(ctx).
				Where(tx.Payment.CustomerID.Eq(customerID64), tx.Payment.BillingPeriod.Eq(legacyPeriod)).First()
		}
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
		if errors.Is(err, gorm.ErrRecordNotFound) {
			legacyPeriod := period.AddDate(0, 0, -1)
			_, err = tx.PaymentSubmission.WithContext(ctx).
				Where(tx.PaymentSubmission.CustomerID.Eq(customerID64), tx.PaymentSubmission.BillingPeriod.Eq(legacyPeriod), tx.PaymentSubmission.Status.Eq(constants.PaymentSubmissionPending)).First()
		}
		if err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Bukti pembayaran bulan ini masih menunggu pemeriksaan")
			return errors.New(appErr.Message)
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pembayaran")
			return err
		}

		packagePrice, ppn, totalAmount := utils.CalculateBillAmounts(wifiPackage.Price)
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
	return repositories.PaymentRepository.WithSubmissionRelation(submission), nil
}

func (p *paymentSubmission) GetPaymentSubmissions(status string, requesterID uint, requesterRole string) ([]dto.PaymentSubmission, *utils.AppError) {
	q := query.Use(config.DB)
	ctx := context.Background()
	submissionsQuery := q.PaymentSubmission.WithContext(ctx)
	if requesterRole == string(constants.RoleEmployee) {
		customers, err := q.User.WithContext(ctx).Where(q.User.RegisteredByID.Eq(database.IDFromUint(requesterID))).Find()
		if err != nil {
			return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pelanggan karyawan")
		}
		customerIDs := make([]int64, 0, len(customers))
		for _, customer := range customers {
			customerIDs = append(customerIDs, customer.ID)
		}
		if len(customerIDs) == 0 {
			return []dto.PaymentSubmission{}, nil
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
	return repositories.PaymentRepository.WithSubmissionRelations(submissions), nil
}

func (p *paymentSubmission) GetPaymentSubmissionProofPath(id string, requesterID uint, requesterRole string) (string, *utils.AppError) {
	submissionID, err := database.ParseID(id)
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
	if requesterRole == string(constants.RoleCustomer) && submission.CustomerID != database.IDFromUint(requesterID) {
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
		if customer.RegisteredByID == nil || *customer.RegisteredByID != database.IDFromUint(requesterID) {
			return "", utils.NewAppError(http.StatusForbidden, "Anda tidak memiliki akses ke bukti pembayaran ini")
		}
	}
	return submission.ProofPath, nil
}

func (p *paymentSubmission) ReviewPaymentSubmission(id string, reviewerID uint, reviewerRole, status, rejectionReason string) (*dto.PaymentSubmission, *utils.AppError) {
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
	submissionID, err := database.ParseID(id)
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
			if customer.RegisteredByID == nil || *customer.RegisteredByID != database.IDFromUint(reviewerID) {
				appErr = utils.NewAppError(http.StatusForbidden, "Anda hanya dapat memeriksa pembayaran customer yang Anda daftarkan")
				return errors.New(appErr.Message)
			}
		}
		if subscription.CustomerID != submission.CustomerID {
			appErr = utils.NewAppError(http.StatusConflict, "Data langganan tidak cocok dengan pengajuan pembayaran")
			return errors.New(appErr.Message)
		}
		if status == constants.PaymentSubmissionApproved {
			if subscription.Status == nil || *subscription.Status != "active" {
				appErr = utils.NewAppError(http.StatusConflict, "Periode langganan telah berubah; pengajuan ini tidak dapat diproses")
				return errors.New(appErr.Message)
			}

			currentPeriod := utils.BillingPeriodDate(subscription.NextDueDate)
			submissionPeriod := utils.BillingPeriodDate(submission.BillingPeriod)
			if !currentPeriod.Equal(submissionPeriod) {
				// Submissions created before BillingPeriodDate could be stored one day
				// early when a WIB midnight was cast to PostgreSQL DATE. Accept only
				// that exact legacy offset and only when it was submitted in-window.
				legacyPreviousDay := submissionPeriod.Equal(currentPeriod.AddDate(0, 0, -1))
				submittedInWindow := false
				if submission.CreatedAt != nil {
					_, _, submittedInWindow = utils.PaymentWindow(subscription.NextDueDate, *submission.CreatedAt)
				}
				if !legacyPreviousDay || !submittedInWindow {
					appErr = utils.NewAppError(http.StatusConflict, "Periode langganan telah berubah; pengajuan ini tidak dapat diproses")
					return errors.New(appErr.Message)
				}
				submission.BillingPeriod = currentPeriod
			}
		}

		reviewedAt := utils.BillingNow()
		reviewerID64 := database.IDFromUint(reviewerID)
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

		invoiceNumber, err := utils.NewInvoiceNumber()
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
		subscription.NextDueDate = utils.NextBillingDate(subscription.NextDueDate, int(subscription.BillingDay))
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
	return repositories.PaymentRepository.WithSubmissionRelation(submission), nil
}
