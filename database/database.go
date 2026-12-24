package database

import (
	"app-netverse/database/gen/models"
	"log"

	"gorm.io/gorm"
)

// AutoMigrate keeps the runtime schema in sync with the generated model types.
func AutoMigrate(db *gorm.DB) {
	if err := db.AutoMigrate(
		&models.User{},
		&models.DeviceLockout{},
		&models.Attendance{},
		&models.WifiPackage{},
		&models.Payment{},
		&models.PaymentSubmission{},
		&models.Overtime{},
		&models.Subscription{},
		&models.Allowance{},
	); err != nil {
		log.Fatalf("Gagal melakukan migrasi database: %v", err)
	}
	log.Println("Migrasi database berhasil")
}
