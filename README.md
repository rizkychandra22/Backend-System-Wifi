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

Binary Windows (`.exe`) tidak dapat dijalankan langsung di server Linux. Target build disimpan di `.env.sv`; file ini diabaikan Git.

Untuk server x86_64, template memakai `GOOS=linux`, `GOARCH=amd64`, dan `CGO_ENABLED=0`. Jalankan dari PowerShell di root `Golang-Backend`:

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\build-server.ps1
```

Script membaca target dan lokasi output dari `.env.sv`, lalu membuat binary di `tmp/linux-amd64/app-main`. Untuk server ARM64, ubah `GOARCH` menjadi `arm64` dan `BUILD_OUTPUT` menjadi `tmp/linux-arm64/app-main`. Build ini hanya mengatur target binary; konfigurasi aplikasi production tetap dibaca saat runtime dari `.env` di server dan tidak disisipkan ke binary.

## Production melalui terminal

Build di komputer lokal atau CI, lalu upload binary Linux hasil build ke `/www/server/go_project/App-Netverse` di server. Server hanya membutuhkan binary, konfigurasi `.env`, folder `storage`, akses PostgreSQL, serta sertifikat CA sistem jika menggunakan koneksi TLS. Go compiler dan Air tidak diperlukan di server untuk menjalankan binary.

Contoh isi direktori aplikasi:

```text
App-Netverse/
├── app-main
├── .env
└── storage/
    ├── app/
    │   ├── private/
    │   └── public/
    └── logs/
```

Gunakan `GIN_MODE=release` di `.env` production dan pastikan `DB_HOST`, `DB_PORT`, `DB_USERNAME`, `DB_PASSWORD`, `DB_DATABASE`, serta `DB_SSLMODE` sesuai database server. Jalankan dari direktori aplikasi agar `.env` dan path storage ditemukan. Pastikan user aplikasi dapat membaca `.env` dan memiliki izin menulis ke `storage`. Jangan unggah `.env` ke folder publik website.

### Setup ownership database

Role `DB_USERNAME` harus menjadi pemilik database, schema `public`, tabel, dan sequence karena backend menjalankan `AutoMigrate` saat startup. Saat membuat database di aaPanel, pilih `app_netverse` sebagai user/owner. Jika database hasil import dimiliki `postgres`, jalankan script [`scripts/setup-postgres-owner.sql`](scripts/setup-postgres-owner.sql) satu kali sebagai PostgreSQL superuser setelah database dan role tersedia. Script ini tidak mengubah isi data.

Contoh menjalankan script di server setelah file script tersedia di folder project:

```sh
sudo -u postgres /www/server/pgsql/bin/psql -p 5432 -d db_netverse \
  -f /www/server/go_project/App-Netverse/scripts/setup-postgres-owner.sql
```

Script ini khusus untuk `db_netverse` dan `app_netverse`. Untuk database lain, sesuaikan nama database dan role di script sebelum menjalankannya. Setelah ownership benar, aplikasi tetap dijalankan menggunakan konfigurasi `.env` dan role aplikasi biasa; jangan gunakan akun `postgres` pada `.env` backend.

```sh
cd /www/server/go_project/App-Netverse
sudo chmod 755 app-main
./app-main
```

Untuk menjalankan backend dari SSH dan membiarkannya tetap hidup setelah sesi SSH ditutup, gunakan `nohup`. Jalankan dari direktori aplikasi supaya `.env` dan folder storage ditemukan. Log diarahkan ke home user `netverse` karena folder aplikasi dapat dimiliki user `www` dan tidak selalu bisa ditulis oleh `netverse`.

```sh
cd /www/server/go_project/App-Netverse
nohup ./app-main > /home/netverse/app-main.log 2>&1 < /dev/null &
```

Periksa proses, log, dan health check:

```sh
tail -n 50 /home/netverse/app-main.log
curl -i http://127.0.0.1:8080/api/health
```

### Stop dan start ulang dengan nohup

Sebelum mengganti binary, cari PID proses yang benar:

```sh
pgrep -af app-main
```

Hentikan PID tersebut dengan `SIGTERM`. Jika proses dimiliki user `www`, gunakan `sudo`:

```sh
sudo kill -TERM <PID>
```

Pastikan proses lama sudah berhenti sebelum mengganti file agar tidak ada dua instance yang berebut port atau menjalankan scheduler bersamaan:

```sh
pgrep -af app-main
```

Setelah mengunggah binary Linux terbaru, pastikan executable lalu jalankan kembali:

```sh
cd /www/server/go_project/App-Netverse
sudo chmod 755 app-main
nohup ./app-main > /home/netverse/app-main.log 2>&1 < /dev/null &
```

Lihat log startup dan cek health endpoint lagi. Pertahankan `.env` dan `storage` saat deployment. Jalankan hanya satu instance backend.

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
