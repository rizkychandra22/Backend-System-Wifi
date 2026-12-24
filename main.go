package main

import (
	"log"
	"net/http"
	"app-netverse/config"
	"app-netverse/database/gen/models"
	"app-netverse/jobs"
	"app-netverse/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	appConfig, err := config.LoadAppConfig()
	if err != nil {
		log.Fatalf("Konfigurasi aplikasi tidak valid: %v", err)
	}
	db, err := config.ConnectDatabase(appConfig.Database)
	if err != nil {
		log.Fatal(err)
	}
	if _, err := config.JWTSecret(); err != nil {
		log.Fatalf("Konfigurasi JWT tidak valid: %v", err)
	}

	// Auto Migrate Schema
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

	jobs.StartAttendanceScheduler()
	jobs.BackfillRegisteredBy()

	r := gin.Default()

	// Enable CORS untuk semua origin dan izinkan header Authorization
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	r.Use(cors.New(corsConfig))

	// Setup Routes
	routes.SetupAuthRoutes(r)
	routes.SetupUserRoutes(r)
	routes.SetupAttendanceRoutes(r)
	routes.SetupCustomerRoutes(r)
	routes.SetupWifiPackageRoutes(r)
	routes.SetupPaymentRoutes(r)
	routes.SetupOvertimeRoutes(r)
	routes.SetupSubscriptionRoutes(r)
	routes.SetupAllowanceRoutes(r)

	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Backend Golang is Running",
		})
	})

	port := appConfig.Port
	if port == "" {
		log.Fatal("PORT not configured in environment")
	}

	log.Println("Server is running on port " + port + "...")
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
