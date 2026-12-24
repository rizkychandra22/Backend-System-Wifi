# Sistem WiFi & Presensi — Backend Go

REST API Go (Gin/GORM) untuk PostgreSQL. Gunakan Air untuk development dengan auto-reload. Untuk production Linux, build dan jalankan binary `app-main` langsung dari terminal; Docker tidak diperlukan.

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

## Membuat model dan query database dengan GORM Gen

Generator berada di file `gen.go` pada root project dan menggunakan PostgreSQL.
Ia membaca schema database, lalu membuat snapshot model di
`database/models/generated` serta query bertipe di `database/query`. Generator
tidak mengubah schema database. Model hasil generate belum dipakai oleh runtime;
bandingkan tipe khusus, JSON tag, relasi, dan perilaku migrasi sebelum mengganti
model yang sekarang digunakan aplikasi.

Generator membaca konfigurasi yang sama dengan aplikasi dari `.env` atau
environment: `DATABASE_URL`, atau `DB_HOST`, `DB_PORT`, `DB_USERNAME`,
`DB_PASSWORD`, `DB_DATABASE`, dan `DB_SSLMODE`. Secara default, database harus
berada di host lokal (`localhost`, `127.0.0.1`, atau `::1`). Jalankan dari root
project:

GORM Gen membawa driver MySQL sebagai dependency transitif melalui
`gorm.io/datatypes`. Aplikasi dan generator tetap terhubung ke PostgreSQL.

```powershell
go run gen.go
```

Untuk memilih tabel tertentu:

```powershell
go run gen.go users subscriptions
```

Generator menolak database remote kecuali `GORM_GEN_ALLOW_REMOTE=true` diatur
secara eksplisit. Pastikan target database benar sebelum mengizinkan akses remote.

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

## Build dan menjalankan binary lokal

Di Windows, build binary lokal dengan nama `tmp/build/app-main.exe`:

```sh
go build -trimpath -ldflags="-s -w" -o tmp/build/app-main.exe .
```

Jalankan dari PowerShell:

```powershell
.\tmp\build\app-main.exe
```

Di Linux/macOS, gunakan nama tanpa ekstensi:

```sh
go build -trimpath -ldflags="-s -w" -o tmp/build/app-main .
chmod +x app-main
./tmp/build/app-main
```

## Build Linux dari Windows

Binary Windows (`.exe`) tidak dapat dijalankan langsung di server Linux. Untuk server Linux x86_64 (`uname -m` menghasilkan `x86_64`), jalankan perintah berikut di PowerShell dari root `Golang-Backend`:

```powershell
$previousGoos = [Environment]::GetEnvironmentVariable("GOOS", "Process")
$previousGoarch = [Environment]::GetEnvironmentVariable("GOARCH", "Process")
$previousCgo = [Environment]::GetEnvironmentVariable("CGO_ENABLED", "Process")
try {
    $env:GOOS = "linux"
    $env:GOARCH = "amd64"
    $env:CGO_ENABLED = "0"
    New-Item -ItemType Directory -Force tmp/linux-amd64 | Out-Null
    go build -trimpath -ldflags="-s -w" -o tmp/linux-amd64/app-main .
    if ($LASTEXITCODE -ne 0) { throw "Build Linux gagal" }
} finally {
    [Environment]::SetEnvironmentVariable("GOOS", $previousGoos, "Process")
    [Environment]::SetEnvironmentVariable("GOARCH", $previousGoarch, "Process")
    [Environment]::SetEnvironmentVariable("CGO_ENABLED", $previousCgo, "Process")
}
```

Hasil build ada di `tmp/linux-amd64/app-main`. Untuk server ARM64 (`uname -m` menghasilkan `aarch64`), ganti `GOARCH` menjadi `arm64` dan folder output menjadi `tmp/linux-arm64`. Variabel build dipulihkan setelah proses selesai, jadi Air di terminal Windows tetap membangun binary Windows.

## Production melalui terminal

Build di komputer lokal atau CI, lalu upload binary Linux hasil build ke `/www/server/go_project` di server. Server hanya membutuhkan binary, konfigurasi `.env`, folder `storage`, akses PostgreSQL, serta sertifikat CA sistem jika menggunakan koneksi TLS. Go compiler dan Air tidak diperlukan di server untuk menjalankan binary.

Contoh isi direktori aplikasi:

```text
go_project/
├── app-main
├── .env
└── storage/
    ├── app/
    │   ├── private/
    │   └── public/
    └── logs/
```

Gunakan `GIN_MODE=release` di `.env` production dan pastikan `DB_HOST`, `DB_PORT`, `DB_USERNAME`, `DB_PASSWORD`, `DB_DATABASE`, serta `DB_SSLMODE` sesuai database server. Jalankan dari direktori aplikasi agar `.env` dan path storage ditemukan. Pastikan user aplikasi dapat membaca `.env` dan memiliki izin menulis ke `storage`. Jangan unggah `.env` ke folder publik website.

```sh
cd /www/server/go_project
chmod +x app-main
./app-main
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
