# Sistem WiFi & Presensi — Backend Go

REST API Go (Gin/GORM) untuk PostgreSQL.

## Persiapan

- Go 1.25.5; PostgreSQL. Docker dan Compose v2 hanya diperlukan untuk opsi Docker.
- Buat `.env` di folder ini:

```dotenv
PORT=8080
DB_HOST=127.0.0.1
DB_PORT=5432
DB_USERNAME=postgres
DB_PASSWORD=your_password
DB_DATABASE=sistem_wifi
DB_SSLMODE=disable
JWT_SECRET=your_random_secret
ADMIN_PHONE=08xxxxxxxxxx
ADMIN_PASSWORD=your_admin_password
```

Gunakan `DB_SSLMODE=require` jika database mewajibkan TLS. `DATABASE_URL` dapat dipakai sebagai pengganti variabel DB terpisah. Jangan commit `.env`.

## Run dan build tanpa Docker

Jalankan dari folder `Golang-Backend`, setelah database siap:

```powershell
go mod download
go run main.go
```

Health check: `http://localhost:8080/api/health`.

Build Windows dan jalankan binary:

```powershell
go build -trimpath -ldflags="-s -w" -o backend-api-wifi.exe .
.\backend-api-wifi.exe
```

Linux/macOS: `go build -trimpath -ldflags="-s -w" -o backend-api-wifi . && ./backend-api-wifi`.

## Run dan build dengan Docker

Image aplikasi:

```powershell
docker build -t system-wifi-api:local .
docker run --rm --env-file .env -e PORT=8080 -e DB_HOST=host.docker.internal -p 8080:8080 system-wifi-api:local
```

Development dengan hot reload (port 8081):

```powershell
docker compose -f docker-compose.local.yml up --build
```

Compose produksi menggunakan `network_mode: host` (Linux) dan memerlukan `.env.production`:

```powershell
docker compose -f docker-compose.yml up --build api-production
```

PostgreSQL harus disediakan terpisah dan dapat dijangkau dari backend. Backup database sebelum menjalankan backend pada data penting karena startup menjalankan migrasi serta pembersihan data presensi.
