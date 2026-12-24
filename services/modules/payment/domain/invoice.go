package paymentDomain

import (
	"app-netverse/database"
	"context"
	"errors"
	"net/http"

	"app-netverse/config"
	"app-netverse/constants"
	"app-netverse/database/gen/models"
	"app-netverse/database/gen/query"
	"app-netverse/dto"
	"app-netverse/utils"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var PaymentInvoice = &paymentInvoice{}

type paymentInvoice struct{}

func (p *paymentInvoice) CreatePayment(customerID, _ uint, createdByID uint, paymentMethod string) (*dto.Payment, *utils.AppError) {
	var payment *models.Payment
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
			appErr = utils.NewAppError(http.StatusBadRequest, "Pengguna bukan pelanggan")
			return errors.New(appErr.Message)
		}

		subscription, err := tx.Subscription.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(tx.Subscription.CustomerID.Eq(customerID64)).First()
		if err != nil || subscription.Status == nil || *subscription.Status != "active" {
			appErr = utils.NewAppError(http.StatusForbidden, "Pelanggan tidak memiliki langganan aktif atau langganan telah dinonaktifkan")
			return err
		}
		wifiPackage, err := tx.WifiPackage.WithContext(ctx).Where(tx.WifiPackage.ID.Eq(subscription.WifiPackageID)).First()
		if err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Paket WiFi langganan tidak ditemukan")
			return err
		}
		period := utils.BillingDate(subscription.NextDueDate)

		_, err = tx.PaymentSubmission.WithContext(ctx).
			Where(tx.PaymentSubmission.CustomerID.Eq(customerID64), tx.PaymentSubmission.BillingPeriod.Eq(period), tx.PaymentSubmission.Status.Eq(constants.PaymentSubmissionPending)).First()
		if err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Bukti pembayaran bulan ini masih menunggu pemeriksaan")
			return errors.New(appErr.Message)
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa data pembayaran")
			return err
		}
		_, err = tx.Payment.WithContext(ctx).
			Where(tx.Payment.CustomerID.Eq(customerID64), tx.Payment.BillingPeriod.Eq(period)).First()
		if err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Pembayaran bulan ini sudah tercatat")
			return errors.New(appErr.Message)
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pembayaran bulan ini")
			return err
		}

		method, valid := utils.NormalizeStaffPaymentMethod(paymentMethod)
		if !valid {
			appErr = utils.NewAppError(http.StatusBadRequest, "Metode pembayaran tidak valid")
			return errors.New(appErr.Message)
		}
		packagePrice, ppn, totalAmount := utils.CalculateBillAmounts(wifiPackage.Price)
		invoiceNumber, err := utils.NewInvoiceNumber()
		if err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal membuat nomor invoice")
			return err
		}
		paidStatus := "paid"
		methodValue := method
		invoiceValue := invoiceNumber
		createdBy := database.IDFromUint(createdByID)
		payment = &models.Payment{
			CustomerID:    customerID64,
			WifiPackageID: subscription.WifiPackageID,
			PackagePrice:  packagePrice,
			Ppn:           ppn,
			TotalAmount:   totalAmount,
			Status:        &paidStatus,
			PaymentMethod: &methodValue,
			InvoiceNumber: &invoiceValue,
			BillingPeriod: &period,
			CreatedByID:   &createdBy,
		}
		if err := tx.Payment.WithContext(ctx).Create(payment); err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal mencatat pembayaran")
			return err
		}

		subscription.NextDueDate = utils.NextBillingDate(subscription.NextDueDate, int(subscription.BillingDay))
		if err := tx.Subscription.WithContext(ctx).Save(subscription); err != nil {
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
	return p.attachPaymentRelation(q, payment), nil
}

func (p *paymentInvoice) GetCustomerPayments(customerID string) ([]dto.Payment, *utils.AppError) {
	customerID64, err := database.ParseID(customerID)
	if err != nil {
		return nil, utils.NewAppError(http.StatusBadRequest, "ID pelanggan tidak valid")
	}
	q := query.Use(config.DB)
	payments, err := q.Payment.WithContext(context.Background()).Where(q.Payment.CustomerID.Eq(customerID64)).
		Order(q.Payment.CreatedAt.Desc()).Find()
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil data pembayaran")
	}
	return p.attachPaymentRelations(q, payments), nil
}

func (p *paymentInvoice) GetPaymentByID(id string) (*dto.Payment, *utils.AppError) {
	paymentID, err := database.ParseID(id)
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pembayaran tidak ditemukan")
	}
	q := query.Use(config.DB)
	payment, err := q.Payment.WithContext(context.Background()).Where(q.Payment.ID.Eq(paymentID)).First()
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pembayaran tidak ditemukan")
	}
	return p.attachPaymentRelation(q, payment), nil
}

func (p *paymentInvoice) GetAllPayments() ([]dto.Payment, *utils.AppError) {
	q := query.Use(config.DB)
	payments, err := q.Payment.WithContext(context.Background()).Order(q.Payment.CreatedAt.Desc()).Find()
	if err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mengambil seluruh data pembayaran")
	}
	return p.attachPaymentRelations(q, payments), nil
}

func (p *paymentInvoice) UpdatePayment(id string, customerID, wifiPackageID uint, paymentMethod string) (*dto.Payment, *utils.AppError) {
	paymentID, err := database.ParseID(id)
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pembayaran tidak ditemukan")
	}
	q := query.Use(config.DB)
	payment, err := q.Payment.WithContext(context.Background()).Where(q.Payment.ID.Eq(paymentID)).First()
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pembayaran tidak ditemukan")
	}
	if payment.SubmissionID != nil {
		return nil, utils.NewAppError(http.StatusConflict, "Pembayaran hasil verifikasi bukti tidak dapat diubah")
	}

	customer, err := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(database.IDFromUint(customerID))).First()
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pelanggan tidak ditemukan")
	}
	if customer.Role != string(constants.RoleCustomer) {
		return nil, utils.NewAppError(http.StatusBadRequest, "Pengguna bukan pelanggan")
	}
	if payment.BillingPeriod != nil && (payment.CustomerID != database.IDFromUint(customerID) || payment.WifiPackageID != database.IDFromUint(wifiPackageID)) {
		return nil, utils.NewAppError(http.StatusConflict, "Customer dan paket pada pembayaran periode tidak dapat diubah")
	}
	wifiPackage, err := q.WifiPackage.WithContext(context.Background()).Where(q.WifiPackage.ID.Eq(database.IDFromUint(wifiPackageID))).First()
	if err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Layanan WiFi tidak ditemukan")
	}
	if payment.BillingPeriod == nil {
		packagePrice, ppn, totalAmount := utils.CalculateBillAmounts(wifiPackage.Price)
		payment.CustomerID = database.IDFromUint(customerID)
		payment.WifiPackageID = database.IDFromUint(wifiPackageID)
		payment.PackagePrice = packagePrice
		payment.Ppn = ppn
		payment.TotalAmount = totalAmount
	}
	method, valid := utils.NormalizeStaffPaymentMethod(paymentMethod)
	if !valid {
		return nil, utils.NewAppError(http.StatusBadRequest, "Metode pembayaran tidak valid")
	}
	payment.PaymentMethod = &method
	if err := q.Payment.WithContext(context.Background()).Save(payment); err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui pembayaran")
	}
	return p.attachPaymentRelation(q, payment), nil
}

func (p *paymentInvoice) DeletePayment(id string) *utils.AppError {
	paymentID, err := database.ParseID(id)
	if err != nil {
		return utils.NewAppError(http.StatusNotFound, "Pembayaran tidak ditemukan")
	}
	q := query.Use(config.DB)
	payment, err := q.Payment.WithContext(context.Background()).Where(q.Payment.ID.Eq(paymentID)).First()
	if err != nil {
		return utils.NewAppError(http.StatusNotFound, "Pembayaran tidak ditemukan")
	}
	if payment.SubmissionID != nil {
		return utils.NewAppError(http.StatusConflict, "Pembayaran yang berasal dari bukti customer tidak dapat dihapus")
	}
	if payment.BillingPeriod == nil {
		if _, err := q.Payment.WithContext(context.Background()).Delete(payment); err != nil {
			return utils.NewAppError(http.StatusInternalServerError, "Gagal menghapus pembayaran")
		}
		return nil
	}

	var appErr *utils.AppError
	err = q.Transaction(func(tx *query.Query) error {
		ctx := context.Background()
		lockedPayment, err := tx.Payment.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(tx.Payment.ID.Eq(paymentID)).First()
		if err != nil {
			appErr = utils.NewAppError(http.StatusNotFound, "Pembayaran tidak ditemukan")
			return err
		}
		if lockedPayment.SubmissionID != nil || lockedPayment.BillingPeriod == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Pembayaran ini tidak dapat dihapus secara langsung")
			return errors.New(appErr.Message)
		}

		subscription, err := tx.Subscription.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(tx.Subscription.CustomerID.Eq(lockedPayment.CustomerID)).First()
		if err != nil {
			appErr = utils.NewAppError(http.StatusConflict, "Langganan pembayaran tidak ditemukan")
			return err
		}
		period := utils.BillingDate(*lockedPayment.BillingPeriod)
		expectedNextDueDate := utils.NextBillingDate(period, int(subscription.BillingDay))
		if utils.BillingDate(subscription.NextDueDate) != utils.BillingDate(expectedNextDueDate) {
			appErr = utils.NewAppError(http.StatusConflict, "Pembayaran tidak dapat dihapus karena langganan sudah melewati periode ini")
			return errors.New(appErr.Message)
		}

		_, err = tx.Payment.WithContext(ctx).Where(
			tx.Payment.CustomerID.Eq(lockedPayment.CustomerID),
			tx.Payment.BillingPeriod.Gt(period),
		).First()
		if err == nil {
			appErr = utils.NewAppError(http.StatusConflict, "Pembayaran periode lama tidak dapat dihapus setelah ada pembayaran periode berikutnya")
			return errors.New(appErr.Message)
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal memeriksa pembayaran periode berikutnya")
			return err
		}

		subscription.NextDueDate = period
		if err := tx.Subscription.WithContext(ctx).Save(subscription); err != nil {
			appErr = utils.NewAppError(http.StatusInternalServerError, "Gagal mengembalikan jatuh tempo langganan")
			return err
		}
		if _, err := tx.Payment.WithContext(ctx).Delete(lockedPayment); err != nil {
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

func (p *paymentInvoice) attachPaymentRelations(q *query.Query, payments []*models.Payment) []dto.Payment {
	result := make([]dto.Payment, 0, len(payments))
	for _, payment := range payments {
		result = append(result, *p.attachPaymentRelation(q, payment))
	}
	return result
}

func (p *paymentInvoice) attachPaymentRelation(q *query.Query, payment *models.Payment) *dto.Payment {
	response := &dto.Payment{Payment: *payment}
	if customer, err := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(payment.CustomerID)).First(); err == nil {
		response.Customer = customer
	}
	if wifiPackage, err := q.WifiPackage.WithContext(context.Background()).Where(q.WifiPackage.ID.Eq(payment.WifiPackageID)).First(); err == nil {
		response.WifiPackage = wifiPackage
	}
	if payment.CreatedByID != nil {
		if creator, err := q.User.WithContext(context.Background()).Where(q.User.ID.Eq(*payment.CreatedByID)).First(); err == nil {
			response.CreatedBy = creator
		}
	}
	return response
}
