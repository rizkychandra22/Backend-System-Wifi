# Sistem WiFi & Presensi — Backend Go

REST API Go (Gin/GORM) untuk PostgreSQL. Jalankan dari terminal: gunakan Air untuk development dengan auto-reload dan binary `app-main.exe` untuk production.

## Persiapan

- Go 1.25.5 atau lebih baru untuk menjalankan source, build, dan Air.
- PostgreSQL yang dapat dijangkau backend.
- Jalankan semua perintah dari folder `Golang-Backend`.
- Buat `.env` lokal (jangan commit):

```dotenv
PORT=8080
GIN_MODE=debug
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

Isi `DB_HOST` dengan alamat PostgreSQL yang sebenarnya; gunakan `127.0.0.1` jika database berjalan di komputer yang sama.

Unduh dependency:

```sh
go mod download
```

## Development dengan Air

Install [Air](https://github.com/air-verse/air) sekali jika belum tersedia:

```sh
go install github.com/air-verse/air@latest
```

Pastikan folder `bin` di dalam `go env GOPATH` berada di `PATH`. Pada Windows, lokasi defaultnya `%USERPROFILE%\go\bin`. Periksa instalasi dengan `air -v`.

Jalankan dari root backend:

```sh
air
```

Air otomatis membaca `.air.toml`, membangun `tmp/app-main.exe`, dan menjalankannya kembali ketika source Go berubah. Konfigurasi mencakup Windows dan Linux/macOS. Folder `storage`, `tmp`, dan `vendor` tidak dipantau. Jika build gagal, Air menghentikan proses aplikasi sebelumnya dan menunggu perbaikan source.

Untuk memilih konfigurasi secara eksplisit, gunakan `air -c .air.toml`. Tidak perlu menjalankan `air init` karena konfigurasi sudah disertakan dalam repository. Hentikan dengan `Ctrl+C`.

## Menjalankan source langsung

Untuk menjalankan tanpa auto-reload:

```sh
go run .
```

## Build dan menjalankan binary

Build untuk sistem operasi komputer saat ini:

```sh
go build -trimpath -ldflags="-s -w" -o app-main.exe .
```

Windows PowerShell:

```powershell
.\app-main.exe
```

Linux/macOS:

```sh
chmod +x app-main.exe
./app-main.exe
```

Nama output tetap `app-main.exe` di semua platform. Ekstensi `.exe` tidak menentukan format binary; target build harus sesuai sistem operasi dan arsitektur server.

## Build Linux dari Windows

Untuk server Linux x86_64 (`uname -m` menghasilkan `x86_64`), jalankan di PowerShell:

```powershell
$previousGoos = $env:GOOS
$previousGoarch = $env:GOARCH
$previousCgo = $env:CGO_ENABLED
try {
    $env:GOOS = "linux"
    $env:GOARCH = "amd64"
    $env:CGO_ENABLED = "0"
    go build -trimpath -ldflags="-s -w" -o tmp/linux-amd64/app-main.exe .
    if ($LASTEXITCODE -ne 0) { throw "Build Linux gagal" }
} finally {
    $env:GOOS = $previousGoos
    $env:GOARCH = $previousGoarch
    $env:CGO_ENABLED = $previousCgo
}
```

Untuk server ARM64 (`aarch64`), gunakan `GOARCH=arm64` dan folder output `tmp/linux-arm64/`. Pengaturan environment dipulihkan setelah build agar Air di Windows tetap membangun binary Windows.

## Production melalui terminal

Build di komputer lokal atau CI, lalu upload binary yang sesuai ke server. Server hanya membutuhkan binary, konfigurasi `.env`, folder `storage`, akses PostgreSQL, serta sertifikat CA sistem jika menggunakan koneksi TLS. Go compiler dan Air tidak diperlukan di server untuk menjalankan binary.

Contoh isi direktori aplikasi:

```text
api-wifi/
├── app-main.exe
├── .env
└── storage/
    ├── app/
    │   ├── private/
    │   └── public/
    └── logs/
```

Gunakan `GIN_MODE=release` di `.env` production. Jalankan dari direktori aplikasi agar `.env` dan path storage ditemukan. Pastikan user aplikasi memiliki izin menulis ke storage.

```sh
cd /www/wwwroot/api-wifi
chmod +x app-main.exe
./app-main.exe
```

Proses berjalan di foreground. Gunakan sesi terminal persisten seperti `tmux` bila aplikasi perlu tetap berjalan setelah SSH terputus. Jalankan satu instance agar scheduler presensi tidak dieksekusi ganda. Hentikan dengan `Ctrl+C` sebelum mengganti binary; pertahankan `.env` dan `storage` setiap deployment.

Deployment dilakukan manual; workflow deployment otomatis lama sudah dihapus.

Health check dari terminal lain: `http://localhost:8080/api/health` (sesuaikan dengan `PORT`).

```sh
curl http://localhost:8080/api/health
```

Backup database sebelum menjalankan backend pada data penting karena startup menjalankan migrasi serta pembersihan data presensi.

## Pemeriksaan kode

```sh
go test ./...
go vet ./...
```
