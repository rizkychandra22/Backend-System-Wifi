package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() *gorm.DB {
	loadDatabaseEnv()

	host     := os.Getenv("DB_HOST")
	user     := os.Getenv("DB_USERNAME")
	password := os.Getenv("DB_PASSWORD")
	dbname   := os.Getenv("DB_DATABASE")
	port     := os.Getenv("DB_PORT")
	sslmode  := os.Getenv("DB_SSLMODE")

	if sslmode == "required" || sslmode == "" {
		sslmode = "require"
	}

	dsn := os.Getenv("DATABASE_URL")
	log.Printf("Database target config: host=%s dbname=%s port=%s DATABASE_URL_set=%t", host, dbname, port, dsn != "")
	if dsn == "" {
		if host == "" || user == "" || dbname == "" || port == "" {
			log.Fatal("Konfigurasi database tidak lengkap: pastikan .env backend dimuat atau environment database tersedia")
		}
		dsn = fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Jakarta",
			host, user, password, dbname, port, sslmode)
	}

	database, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true,
	}), &gorm.Config{})

	if err != nil {
		log.Fatal("Gagal terkoneksi ke database PostgreSQL:", err)
	}

	var connectedDatabase string
	if err := database.Raw("SELECT current_database()").Scan(&connectedDatabase).Error; err != nil {
		log.Fatal("Gagal membaca database PostgreSQL yang terhubung:", err)
	}
	log.Printf("Berhasil terkoneksi ke database PostgreSQL: %s", connectedDatabase)
	DB = database
	return database
}

func loadDatabaseEnv() {
	executablePath, err := os.Executable()
	if err == nil {
		currentDir := filepath.Dir(executablePath)
		for i := 0; i < 3; i++ {
			envPath := filepath.Join(currentDir, ".env")
			if _, statErr := os.Stat(envPath); statErr == nil {
				if loadErr := godotenv.Load(envPath); loadErr == nil {
					log.Printf("File konfigurasi database dimuat dari %s", envPath)
					return
				}
			}

			parentDir := filepath.Dir(currentDir)
			if parentDir == currentDir {
				break
			}
			currentDir = parentDir
		}
	}

	if err := godotenv.Load(); err == nil {
		return
	}

	log.Println("Peringatan: File .env tidak ditemukan; mencoba menggunakan environment variable sistem")
}
