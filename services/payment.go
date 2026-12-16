package services

import (
	"system-wifi/config"
	"system-wifi/database/models"
	"system-wifi/utils"
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"
	"time"
)

func CreatePayment(customerID, WifiPackageID, createdByID uint, paymentMethod string) (*models.Payment, *utils.AppError) {
	var customer models.User
	if err := config.DB.First(&customer, customerID).Error; err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pelanggan tidak ditemukan")
	}
	if customer.Role != models.RoleCustomer {
		return nil, utils.NewAppError(http.StatusBadRequest, "Pengguna bukan pelanggan")
	}

	// 1. Dapatkan data langganan aktif pelanggan
	var sub models.Subscription
	if err := config.DB.Preload("WifiPackage").Where("customer_id = ? AND status = ?", customerID, "active").First(&sub).Error; err != nil {
		return nil, utils.NewAppError(http.StatusForbidden, "Pelanggan tidak memiliki langganan aktif atau langganan telah dinonaktifkan")
	}

	// 2. Validasi Lock 14 Hari berdasarkan pembayaran terakhir
	var latestPayment models.Payment
	errLatest := config.DB.Where("customer_id = ?", customerID).Order("created_at desc").First(&latestPayment).Error
	if errLatest == nil {
		if time.Since(latestPayment.CreatedAt).Hours() < 14*24 {
			nextInputDate := latestPayment.CreatedAt.AddDate(0, 0, 14)
			return nil, utils.NewAppError(http.StatusForbidden, fmt.Sprintf("Pembayaran terkunci. Pembayaran terakhir baru diinput pada %s. Penginputan kembali baru dapat dilakukan setelah 14 hari (mulai %s).", latestPayment.CreatedAt.Format("02-01-2006"), nextInputDate.Format("02-01-2006")))
		}
	}

	// Gunakan paket WiFi dari langganan aktif (mengabaikan parameter WifiPackageID agar tidak dimanipulasi)
	activePackage := sub.WifiPackage
	totalAmount := activePackage.Price
	ppn := totalAmount * 0.11
	packagePrice := totalAmount - ppn

	// Generate unique random invoice number INV-XXXX-XXXX
	n1, _ := rand.Int(rand.Reader, big.NewInt(10000))
	n2, _ := rand.Int(rand.Reader, big.NewInt(10000))
	invoiceNumber := fmt.Sprintf("INV-%04d-%04d", n1.Int64(), n2.Int64())

	payment := models.Payment{
		CustomerID:    customerID,
		WifiPackageID: sub.WifiPackageID,
		PackagePrice:  packagePrice,
		PPN:           ppn,
		TotalAmount:   totalAmount,
		Status:        "paid",
		PaymentMethod: paymentMethod,
		InvoiceNumber: invoiceNumber,
		CreatedByID:   &createdByID,
	}

	// Simpan transaksi pembayaran
	if err := config.DB.Create(&payment).Error; err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal mencatat pembayaran")
	}

	// 3. Majukan tanggal jatuh tempo (NextDueDate) langganan 1 bulan ke depan
	sub.NextDueDate = sub.NextDueDate.AddDate(0, 1, 0)
	if err := config.DB.Save(&sub).Error; err != nil {
		return nil, utils.NewAppError(http.StatusInternalServerError, "Gagal memperbarui tanggal jatuh tempo langganan")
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

	var customer models.User
	if err := config.DB.First(&customer, customerID).Error; err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Pelanggan tidak ditemukan")
	}
	if customer.Role != models.RoleCustomer {
		return nil, utils.NewAppError(http.StatusBadRequest, "Pengguna bukan pelanggan")
	}

	var ws models.WifiPackage
	if err := config.DB.First(&ws, wifiPackageID).Error; err != nil {
		return nil, utils.NewAppError(http.StatusNotFound, "Layanan WiFi tidak ditemukan")
	}

	totalAmount := ws.Price
	ppn := totalAmount * 0.11
	packagePrice := totalAmount - ppn

	payment.CustomerID = customerID
	payment.WifiPackageID = wifiPackageID
	payment.PackagePrice = packagePrice
	payment.PPN = ppn
	payment.TotalAmount = totalAmount
	payment.PaymentMethod = paymentMethod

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

	if err := config.DB.Delete(&payment).Error; err != nil {
		return utils.NewAppError(http.StatusInternalServerError, "Gagal menghapus pembayaran")
	}

	return nil
}
