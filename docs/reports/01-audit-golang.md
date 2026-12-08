# Laporan Audit 01 — Backend Go

**Ruang lingkup:** `Golang-Backend` (Gin, GORM, PostgreSQL), diperiksa secara statis pada 9 Desember 2026. Audit tidak mengubah kode dan tidak menjalankan tes.

## Ringkasan

Ada risiko pengambilalihan akun pada alur login, pembatasan data pengguna yang dapat dilewati karyawan, serta beberapa risiko integritas data dan presensi. Urutan di bawah mengikuti dampak praktis.

## Temuan

### 1. Kritis — Login pelanggan/karyawan tidak membuktikan identitas

**Lokasi:** [services/auth.go](../../services/auth.go#L15)

Cabang login pelanggan tidak meminta password atau faktor verifikasi lain. Cabang karyawan juga menerima nomor telepon dan `device_id` yang dikirim klien; jika belum ada `DeviceID`, nilai itu langsung ditautkan ke akun. Karena itu, mengetahui nomor telepon cukup untuk masuk sebagai pelanggan, dan penyerang dapat mengikat perangkatnya sebagai perangkat pertama karyawan.

**Dampak:** akses ke data pelanggan, pembayaran, dan fitur karyawan dapat diambil alih. `device_id` buatan browser bukan bukti identitas atau perangkat fisik.

**Saran:** minta kredensial atau OTP terverifikasi untuk seluruh role; proses ikat/pergantian perangkat melalui proses yang telah diautentikasi; tambahkan rate limit login dan hindari respons yang mengungkap apakah nomor terdaftar.

### 2. Tinggi — Karyawan dapat membaca seluruh pengguna lewat parameter dan endpoint detail

**Lokasi:** [controllers/user.go](../../controllers/user.go#L44), [routes/user.go](../../routes/user.go#L10)

Pada `GET /api/users`, parameter `all=true` menyebabkan filter `registered_by_id` tidak dipasang. Endpoint `GET /api/users/:id` juga mengambil pengguna berdasarkan ID tanpa mengecek apakah pelanggan tersebut didaftarkan oleh karyawan yang sedang login. Route mengizinkan role employee untuk keduanya.

**Dampak:** karyawan dapat melihat nomor telepon, alamat, dan data profil pengguna di luar cakupan kerjanya.

**Saran:** terapkan scope kepemilikan di service/query untuk semua endpoint dan abaikan parameter yang dapat menonaktifkan scope bagi role employee.

### 3. Tinggi jika `JWT_SECRET` tidak dikonfigurasi — middleware memverifikasi token dengan secret kosong

**Lokasi:** [middlewares/auth.go](../../middlewares/auth.go#L29), [services/auth.go](../../services/auth.go#L100)

Login menolak konfigurasi tanpa `JWT_SECRET`, tetapi middleware tetap memanggil parser JWT dengan secret kosong. Bila konfigurasi terlupa saat deploy, pihak luar dapat menandatangani token dengan secret kosong dan memasukkan klaim role sendiri.

**Dampak:** akses ke seluruh route terautentikasi dan route admin yang hanya mengandalkan klaim token.

**Saran:** validasi `JWT_SECRET` saat startup dan hentikan proses jika nilainya kosong atau terlalu pendek. Middleware juga perlu fail closed sebelum mencoba parse token.

### 4. Tinggi — Koordinat presensi tidak divalidasi dalam rentang geografis

**Lokasi:** [controllers/attendance.go](../../controllers/attendance.go#L18), [services/attendance.go](../../services/attendance.go#L20)

Input hanya diwajibkan berupa angka. Tidak ada validasi latitude `-90..90` dan longitude `-180..180`. Rumus Haversine berulang setiap 360 derajat, sehingga koordinat seperti longitude lokasi kantor ditambah 360 derajat dapat menghasilkan jarak yang sama dan lolos geofence.

**Dampak:** validasi radius 100 meter dapat dilewati dengan request API yang dimodifikasi.

**Saran:** validasi rentang koordinat sebelum menghitung jarak. Untuk mitigasi pemalsuan GPS yang lebih kuat, jangan menganggap koordinat browser sebagai bukti lokasi tepercaya.

### 5. Sedang — Pencatatan pembayaran dan perpanjangan jatuh tempo tidak atomik

**Lokasi:** [services/payment.go](../../services/payment.go#L29)

Pemeriksaan pembayaran terakhir, penyimpanan pembayaran, dan pembaruan `NextDueDate` dilakukan terpisah tanpa transaksi atau penguncian. Jika pembaruan langganan gagal, pembayaran sudah tersimpan walaupun API mengembalikan error. Dua request bersamaan juga dapat sama-sama lolos dari lock 14 hari, mencatat pembayaran ganda, dan memajukan jatuh tempo dua kali.

**Saran:** bungkus pemeriksaan dan perubahan terkait dalam transaksi, kunci row langganan/pelanggan saat memeriksa, dan gunakan constraint/idempotency key untuk mencegah duplikasi request.

### 6. Sedang — Startup menghapus catatan presensi berulang pada setiap boot

**Lokasi:** [main.go](../../main.go#L23)

Sebelum migrasi, query menghapus baris presensi dengan ID lebih tinggi untuk user dan tanggal yang sama. Operasi ini berjalan setiap kali server start, bukan hanya sebagai migrasi satu kali.

**Dampak:** data jam keluar, catatan, atau bukti yang tersimpan pada baris yang dihapus dapat hilang permanen.

**Saran:** jadikan deduplikasi migrasi satu kali dengan laporan/backup dan aturan pemilihan baris yang ditinjau; jangan menjalankannya otomatis pada setiap startup.

## Batasan audit

Audit ini berfokus pada kode backend dan konfigurasi yang terbaca. Isi file `.env` dan kredensial tidak diperiksa atau dicantumkan. Temuan perlu dikonfirmasi dengan tes integrasi terkontrol sebelum rilis perbaikan.
