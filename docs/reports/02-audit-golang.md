# Laporan Audit 02 — Backend Go (`Golang-Backend`)

**Ruang lingkup:** `Golang-Backend` (Core, Bootstrap, Config, Constants, Database/Models/Backup SQL, Middlewares, Jobs, Utils, Scripts, Docs, serta seluruh modul `auth`, `user`, `attendance`, `allowance`, `overtime`, `package`, `subscription`, dan `payment`), diperiksa secara statis (*read-only*) pada 25 Desember 2026.  
**Sifat laporan:** Temuan faktual hasil pembelajaran dan *code review* berdasarkan kondisi kode aktual, tanpa saran perubahan kode.

---

## Ringkasan

Audit menyeluruh terhadap `Golang-Backend` menemukan sejumlah celah otorisasi (akses role `customer` pada endpoint `overtime` dan detail `allowance`, serta tidak diterapkannya pembatasan `registered_by_id` bagi role `employee` di modul `subscription` dan `payment/invoice`), kebocoran field sensitif `models.User` (termasuk hash bcrypt `password`) pada serialisasi JSON, bug logika pada pembaruan lembur dan *soft-delete* paket WiFi, job `Backfill` yang tidak pernah dijalankan, pola query N+1 di repository, serta ketidaksinkronan antara dump SQL backup, model GORM Gen, konfigurasi `.env`, dan dokumentasi proyek.

---

## A. Temuan Keamanan, Autentikasi, & Otorisasi

### 1. Celah Otorisasi pada Modul `overtime` untuk Role `customer`
**Lokasi:** `routers/modules/overtime/overtime.go:11-18`, `handlers/modules/overtime/overtime.go:18-109, 155-179`  
**Fakta:** Grup route `/api/overtimes` hanya memasang `middlewares.RequireAuth` tanpa `middlewares.RequireRole`. Pada handler `CreateOvertime` (baris 29-33), `GetOvertimes` (baris 70-85), `GetOvertime` (baris 101), dan `DeleteOvertime` (baris 159-171), logika hanya membedakan `RoleAdmin` dengan non-admin.  
**Dampak:** Akun `customer` yang memiliki JWT valid dapat membuat, membaca, dan menghapus data lembur milik `userID`-nya sendiri.

### 2. Celah Otorisasi pada `GET /api/allowances/:id` untuk Role `customer`
**Lokasi:** `routers/modules/allowance/allowance.go:15`, `handlers/modules/allowance/allowance.go:82-105`  
**Fakta:** Route `GET /api/allowances/:id` hanya menggunakan `middlewares.RequireAuth`. Di dalam `AllowanceHandler.GetAllowance` (baris 95-100), pemeriksaan kepemilikan hanya dijalankan ketika `userRole == string(constants.RoleEmployee)`.  
**Dampak:** Akun `customer` dengan JWT valid melewati pemeriksaan tersebut dan menerima respons `200 OK` berisi detail tunjangan karyawan lain (termasuk relasi `User` dan `CreatedBy`).

### 3. Scope `registered_by_id` untuk Role `employee` Tidak Diterapkan di Modul `subscription` dan `payment/invoice` + `payment/history`
**Lokasi:** `handlers/modules/subscription/subscription.go:18-47, 98-150`, `services/modules/subscription/subscription.go:22-119, 132-140`, `handlers/modules/payment/payment.go:18-35, 157-214`, `services/modules/payment/domain/invoice.go:25-123, 160-206`  
**Fakta:** Modul `user` (`services/modules/user/user.go:34-49, 60-80, 91-93`) dan `payment/submission` (`services/modules/payment/domain/submission.go:215-235, 259-267, 310-320`) membatasi `employee` agar hanya mengakses pelanggan dengan `registered_by_id == requesterID`. Namun pembatasan tersebut tidak diterapkan pada:
- `GET /api/subscriptions` dan `POST /api/subscriptions`
- `GET /api/subscriptions/customer/:id` (`employee` melewati blok `if userRole == string(constants.RoleCustomer)` pada baris 108-115)
- `GET /api/payments/invoice`, `POST /api/payments/invoice`, dan `PUT /api/payments/invoice/:id`
- `GET /api/payments/history/:customer_id` (hanya memeriksa kepemilikan bila `userRole == "customer"`)  
**Dampak:** Setiap akun `employee` dapat melihat serta mengubah data langganan dan mencatat/mengubah invoice pembayaran milik pelanggan di luar binaannya.

### 4. Kebocoran Field Sensitif `models.User` pada Serialisasi JSON
**Lokasi:** `database/gen/models/users.gen.go:21-29`, `dto/modules/user/user.go:10-13`, `handlers/modules/user/user.go:41, 61, 93, 125, 197`, serta `repositories/modules/user/user.go:34-46`, `repositories/modules/attendance/attendance.go:35-47, 68-73`, `repositories/modules/allowance/allowance.go:38-49`, `repositories/modules/overtime/overtime.go:32-40`, `repositories/modules/subscription/subscription.go:25-39`, `repositories/modules/payment/payment.go:36-40, 60-64`  
**Fakta:** Struct `models.User` memiliki tag JSON publik untuk `Password` (`json:"password"`), `FailedLoginAttempts` (`json:"failed_login_attempts"`), `LockedUntil` (`json:"locked_until"`), `DeviceID` (`json:"device_id"`), dan `DeletedAt` (`json:"deleted_at"`). Seluruh endpoint modul `user` (kecuali `GetAdminContact`) serta DTO yang menyematkan `*models.User` (`RegisteredBy`, `User`, `CreatedBy`, `ReviewedBy`) men-serialize struct tersebut secara langsung.  
**Dampak:** Hash bcrypt `password` akun admin, `device_id`, dan metadata penguncian akun ikut dikirim dalam respons JSON HTTP ke klien.

### 5. Autentikasi `employee` & `customer` Tanpa Password, Overwrite `device_id`, dan Eksposur Kontak Admin
**Lokasi:** `services/modules/auth/auth.go:97-129`, `dto/modules/auth/auth.go:3-7`, `routers/modules/auth/auth.go:15`, `handlers/modules/user/user.go:67-75`, `services/modules/user/user.go:51-59`  
**Fakta:**
- Login `employee` dan `customer` hanya membutuhkan `phone` dan string `device_id` yang dikirim klien.
- Untuk `customer` (baris 122-129), setiap login dengan `device_id` baru langsung menimpa `user.DeviceID` di database, sehingga jejak `DeviceID` sebelumnya hilang dari pengecekan `device_lockouts` saat login admin (baris 47-63).
- Untuk `employee` (baris 98-117), sebelum login pertama atau setelah `ResetUserIP`, akun dapat diklaim oleh `device_id` pertama yang masuk.
- Endpoint publik `GET /api/auth/admin-contact` mengembalikan `name` dan `phone` akun `admin` pertama tanpa autentikasi, sementara `phone` adalah pengenal login akun admin.  
**Dampak:** Pengambilalihan akun `customer`/`employee` hanya bermodalkan nomor telepon, dan identifier login admin terekspos secara publik.

### 6. Token JWT Tidak Divalidasi Terhadap Status User Terkini di Database
**Lokasi:** `middlewares/auth.go:14-63`, `services/modules/auth/auth.go:137-143`, `services/modules/user/user.go:117-150`  
**Fakta:** `RequireAuth` hanya memeriksa tanda tangan HMAC dan masa berlaku token (3 jam). Penghapusan akun (`DeleteUser`), perubahan role (`UpdateUser`), perubahan `phone` (`UpdateProfile`/`UpdateUser`), maupun reset perangkat (`ResetUserIP`) tidak membatalkan JWT yang telah terbit.  
**Dampak:** Sesi lama tetap aktif hingga 3 jam meskipun akun sudah dihapus, diubah rolenya, atau di-reset perangkatnya.

### 7. Kebijakan CORS Mengizinkan Semua Origin
**Lokasi:** `middlewares/cors.go:10-24`  
**Fakta:** `CORS()` menetapkan `config.AllowAllOrigins = true` secara permanen tanpa membaca daftar origin terizinkan dari konfigurasi environment.  
**Dampak:** Situs pihak ketiga dari origin mana pun tidak dibatasi oleh kebijakan CORS API.

### 8. Rate Limiter Rentan Bypass via `ClientIP()` & Tanpa Batas Memori
**Lokasi:** `main.go:25, 29`, `middlewares/ratelimit.go:18-67`, `routers/modules/auth/auth.go:14`  
**Fakta:** `gin.Default()` tidak mengonfigurasi `SetTrustedProxies`, sehingga `c.ClientIP()` di `RateLimit` mempercayai header forwarding (`X-Forwarded-For` / `X-Real-IP`) dari klien. `RateLimit` menyimpan map `clients` di memori tanpa batas entri maksimum, dan endpoint `POST /api/auth/login` hanya dibatasi per IP (bukan per nomor telepon target).  
**Dampak:** Pembatasan rate dapat dilewati lewat manipulasi header atau IP terdistribusi, dan map in-memory dapat terus membesar di dalam satu window.

### 9. Unsafe Type Assertion atas Klaim Konteks Gin di `RequireRole` dan Handler
**Lokasi:** `middlewares/auth.go:77`, `handlers/modules/user/user.go:27, 30, 48, 53, 81, 86, 109, 114, 161, 165, 192, 211`, `handlers/modules/attendance/attendance.go:29, 55, 81, 101, 118`, `handlers/modules/allowance/allowance.go:30, 56, 92`, `handlers/modules/overtime/overtime.go:27, 68, 99, 162`, `handlers/modules/subscription/subscription.go:30, 56, 75, 92, 110`, `handlers/modules/payment/payment.go:27, 46, 79, 94, 111, 146, 169`  
**Fakta:** `RequireAuth` menyalin klaim `claims["id"]` dan `claims["role"]` langsung ke konteks Gin tanpa memvalidasi tipe datanya. `RequireRole` dan seluruh handler tersebut melakukan type assertion tunggal `.(string)` / `.(float64)` tanpa pemeriksaan `, ok` (dan di `CreatePayment` baris 26-27 bahkan mengabaikan flag `exists` dari `c.Get("userID")`).  
**Dampak:** Klaim token bertipe tidak sesuai dapat memicu runtime panic pada handler atau middleware.

### 10. Duplikasi Route Pembacaan Langganan per Customer ID
**Lokasi:** `routers/modules/subscription/subscription.go:28`, `handlers/modules/subscription/subscription.go:98-129`, `routers/modules/user/user.go:19`, `handlers/modules/user/user.go:149-171`  
**Fakta:** Terdapat dua route untuk membaca langganan berdasarkan customer ID: `GET /api/subscriptions/customer/:id` (tanpa `RequireRole`, terbuka untuk `admin`, `employee`, dan `customer` pemilik) dan `GET /api/users/:id/subscription` (`RequireRole("customer")`, meskipun handler `GetCustomerSubscription` memiliki percabangan `if userRole == string(constants.RoleCustomer)`).  
**Dampak:** Inkonsistensi kontrol akses dan permukaan API ganda untuk operasi pembacaan yang sama.

---

## B. Bug Logika, Integritas Data, & Concurrency

### 1. `UpdateOvertime` Menimpa `UserID` Menjadi `0` Saat `user_id` Tidak Dikirim & Validasi Waktu Lembur
**Lokasi:** `dto/modules/overtime/overtime.go:10-17`, `handlers/modules/overtime/overtime.go:111-148`, `services/modules/overtime/overtime.go:18-43, 80-110`  
**Fakta:** Field `UserID uint` pada `OvertimeRequest` tidak memiliki `binding:"required"`. Pada `UpdateOvertime` baris 103, kode selalu mengeksekusi `overtime.UserID = database.IDFromUint(userID)` tanpa mengecek `userID == 0`. Selain itu, validasi durasi di `CreateOvertime` (baris 20) dan `UpdateOvertime` (baris 92) menggunakan `durationMinutes < 0`, mem-parse `start_time` dan `end_time` pada tanggal yang sama (`input.Date`), meng-hardcode tarif `5000.0`, serta tidak memeriksa eksistensi maupun role karyawan target.  
**Dampak:** Pembaruan lembur tanpa field `user_id` melepas record lembur ke `user_id = 0`; input `start_time == end_time` diterima dengan `Price = 0`; lembur lintas tengah malam ditolak; dan record lembur dapat dibuat untuk user non-karyawan atau ID yang tidak ada.

### 2. Job `Backfill` Tidak Pernah Dijalankan
**Lokasi:** `jobs/jobs.go:14-22`, `jobs/modules/backfill/backfill.go:14-16`  
**Fakta:** `InitializeJobs()` hanya mengeksekusi item pada `AutoRunning` yang memenuhi interface `interface{ Start() }`. Struct `backfill` hanya mengimplementasikan `Run()`, bukan `Start()`, dan tidak dipanggil di tempat lain.  
**Dampak:** Pengisian otomatis `registered_by_id` untuk pelanggan lama oleh `Backfill` tidak pernah berjalan saat startup.

### 3. Race Condition pada `FailedLoginAttempts` Admin & Ketiadaan Transaksi pada `UpdatePayment`
**Lokasi:** `services/modules/auth/auth.go:40, 75-87`, `services/modules/payment/domain/invoice.go:160-206, 233-286`, `services/modules/payment/domain/submission.go:324-396`  
**Fakta:**
- `Login` admin membaca dan memperbarui `FailedLoginAttempts` tanpa transaksi maupun `FOR UPDATE`.
- `UpdatePayment` berjalan tanpa transaksi maupun lock baris `FOR UPDATE`.
- Urutan penguncian di `DeletePayment` (`Payment -> Subscription`) berbeda dari `CreatePayment` (`User -> Subscription`) dan `ReviewPaymentSubmission` (`Subscription -> PaymentSubmission`).
- `ReviewPaymentSubmission` tidak melakukan pengecekan eksplisit terhadap tabel `payments` untuk `(customer_id, billing_period)` sebelum menyisipkan pembayaran baru, dan tidak ada unique constraint di DB pada `(customer_id, billing_period)` maupun `payments.invoice_number`.  
**Dampak:** Percobaan login gagal paralel dapat mengalami *lost update* pada hitungan penguncian akun, dan mutasi invoice/submission rentan inkonsistensi apabila terjadi akses bersamaan atau pemunduran `next_due_date`.

### 4. Ketiadaan Validasi pada `UpdateAllowance`, `UpdateAttendance`, `CreateOrUpdateSubscription`, `CreateUser`, dan `WifiPackage`
**Lokasi:** `services/modules/allowance/allowance.go:21-34, 111-153`, `services/modules/attendance/attendance.go:426-537`, `services/modules/subscription/subscription.go:26-29, 84-88`, `services/modules/user/user.go:19-32, 83-115`, `dto/modules/wifi/package/package.go:3-11`, `services/modules/package/package.go:12-52`  
**Fakta:**
- `UpdateAllowance` melewati validasi `title`, `amount > 0`, dan format `month` yang ada di `CreateAllowance`.
- `UpdateAttendance` tidak memeriksa urutan `ClockOut > ClockIn`, tanggal/jam masa depan, maupun daftar status sah; bisa menghasilkan status `hadir` dengan `ClockIn == nil`; fallback diam-diam ke tanggal hari ini jika `attendance.Date` gagal di-parse; serta menduplikasi kalkulasi `Grade` di tiga tempat (`ClockIn`, `attendanceGrade`, dan inline di `UpdateAttendance`).
- `CreateOrUpdateSubscription` menormalisasi nilai `status` tidak dikenal menjadi `"active"` secara diam-diam dan membiarkan `CancelledAt` terisi saat transisi `cancelled` ke `suspended`.
- `CreateUser` tidak memvalidasi nilai `role` terhadap konstanta role, memungkinkan pembuatan `admin` tanpa `Password` (yang juga tidak bisa menggunakan `UpdatePassword`), serta `CreateUser`/`UpdateUser`/`UpdateProfile` tidak menangani duplicate key `idx_users_phone` sehingga mengembalikan `500`. `UpdateUser` untuk `employee` juga tidak memeriksa `user.Role == "customer"`.
- `WifiPackageCreateRequest` / `WifiPackageUpdateRequest` dan service `package` tidak menolak harga negatif atau panjang `Name` melebihi `varchar(100)`, sementara `Price == 0` ditolak saat `Create` namun diterima saat `Update`.

### 5. Dampak *Soft-Delete* `wifi_packages` terhadap `subscriptions` dan Tagihan
**Lokasi:** `services/modules/package/package.go:54-70`, `services/modules/payment/domain/submission.go:49-52, 154-157`, `services/modules/payment/domain/invoice.go:48-51`, `repositories/modules/subscription/subscription.go:40-42`, `repositories/modules/payment/payment.go:34-36, 58-60`  
**Fakta:** `DeleteWifiPackage` melakukan *soft-delete* pada `wifi_packages` tanpa memeriksa apakah masih ada `subscriptions` aktif yang memakai paket tersebut.  
**Dampak:** Penghapusan paket yang masih dipakai langganan aktif menyebabkan `GetCurrentBill` gagal dengan HTTP `500`, `CreatePaymentSubmission` gagal dengan HTTP `409`, `CreatePayment` gagal dengan HTTP `404`, dan `WifiPackage` bernilai `nil` pada DTO langganan/pembayaran.

### 6. Pola Query N+1, Error Relasi Diabaikan, & Tidak Pakai `Unscoped()` di Repository
**Lokasi:** `repositories/modules/payment/payment.go:24-69`, `repositories/modules/subscription/subscription.go:25-51`, `repositories/modules/user/user.go:17-48`, `repositories/modules/attendance/attendance.go:35-73`, `repositories/modules/allowance/allowance.go:16-50`, `repositories/modules/overtime/overtime.go:16-40`  
**Fakta:** `PaymentRepository` (`WithRelations`, `WithSubmissionRelations`) dan `SubscriptionRepository` (`WithRelationsMany`) mengeksekusi query relasi di dalam loop per item (N+1). Seluruh repository tidak melakukan deduplikasi slice ID, mengabaikan error query secara diam-diam (`if err == nil`), dan tidak memakai `Unscoped()` sehingga relasi ke user yang sudah di-soft-delete menjadi `nil`.  
**Dampak:** Degradasi performa query pada daftar pembayaran/langganan dan hilangnya info relasi user historis yang telah di-soft-delete.

### 7. Anomali Logika & Penanganan Error Lainnya
- **`GetAttendanceHistory` (`services/modules/attendance/attendance.go:253-264`)**: Mengembalikan `[]models.Attendance` tanpa relasi `user`, berbeda dari `GetAllAttendance` (`[]dto.Attendance`).
- **`GetTodayAttendance` (`services/modules/attendance/attendance.go:250-259`)**: Menelan seluruh error DB sebagai `nil, nil` (`200 OK`), bukan hanya `gorm.ErrRecordNotFound`.
- **`RequestIzin` (`services/modules/attendance/attendance.go:239-243`)**: Tidak menangani duplicate key constraint sebagai HTTP `409`.
- **`GetAllowances` (`handlers/modules/allowance/allowance.go:58-72`) & `GetOvertimes` (`handlers/modules/overtime/overtime.go:70-85`)**: Menimpa `appErr.StatusCode` dan `appErr.Message` dari service dengan `500 InternalServerError`.
- **`CreatePayment` (`dto/modules/payment/payment.go:38-42`, `services/modules/payment/domain/invoice.go:25, 48, 86`)**: `PaymentCreateRequest` mewajibkan `wifi_package_id`, namun `CreatePayment` mengabaikan parameter tersebut dan memakai `subscription.WifiPackageID`.
- **`GetPaymentByID` (`services/modules/payment/domain/invoice.go:137-149`)**: Didefinisikan dan diekspor tetapi tidak pernah dihubungkan ke router/handler.
- **`GetCurrentBill` (`services/modules/payment/domain/submission.go:69, 106-117`)**: Tidak memeriksa `legacyPeriod` pada pencarian submission berstatus `rejected` (berbeda dengan `payments` dan submission `pending`), serta menimpa status `"window_closed"` menjadi `"rejected"` ketika jendela tutup dan sudah ada penolakan di periode tersebut.
- **`CreatePaymentSubmission` & `paymentProof.go` (`handlers/modules/payment/payment.go:73-84`, `utils/paymentProof.go:107`)**: Menulis file bukti ke disk sebelum transaksi DB dan menggunakan path relatif `"storage"` yang bergantung pada working directory proses; saat ini terdapat 3 file bukti di `storage/app/private/payment-proof/`.

---

## C. Skema Database, Backup SQL, Jobs, Konfigurasi, & Dokumentasi

### 1. Ketidaksinkronan Dump SQL Backup vs Model GORM Gen & Ketiadaan FK Baru
**Lokasi:** `database/backup/db_development.sql`, `database/backup/db_production.sql` vs `database/gen/models/*`, `database/database.go:11-26`  
**Fakta:**
- Kedua dump SQL belum memuat tabel `payment_submissions`, kolom `subscriptions.{started_at, cancelled_at}`, kolom `payments.{billing_period, submission_id}`, maupun indeks `idx_payments_billing_period` dan `idx_payments_submission_id`. Seluruh 277 baris `payments` di `db_production.sql` merupakan data legacy (`billing_period` dan `submission_id` kosong).
- Seluruh model `*.gen.go` tidak memiliki struct field relasi GORM, sehingga `AutoMigrate` membuat tabel/kolom baru tanpa membuat constraint `FOREIGN KEY` di PostgreSQL.
- `idx_users_phone` (`users.gen.go:19`) dan `idx_user_attendance_date` (`attendances.gen.go:18-19`) tidak memakai partial index `WHERE deleted_at IS NULL`, sehingga data yang di-soft-delete tetap memblokir nomor telepon atau absensi tanggal yang sama.
- Pada `db_production.sql` ditemukan anomali data `phone = '0'` (ID `73`) dan `phone = '085863061172\t'` (ID `110`), serta perbedaan owner database (`wifi_prod_u` di dump vs `app_netverse` di `.env.production` dan `scripts/setup-postgres-owner.sql`).

### 2. Zona Waktu & Perilaku Scheduler Absensi
**Lokasi:** `jobs/modules/autoCheckout/autoCheckout.go:18-34`, `jobs/modules/holiday/holiday.go:19-66`, `services/modules/attendance/attendance.go:25-30, 92-93, 171-172`  
**Fakta:** `autoCheckout` dan `holiday` mengabaikan error `time.LoadLocation("Asia/Jakarta")` (berpotensi panic jika `locWIB == nil`) alih-alih memakai `config.ZonaWaktu`. `holiday` job berjalan setiap hari pukul `12:01 WIB` dan menandai semua karyawan `libur` bila `count == 0` untuk `Status != "libur"` tanpa membedakan hari kerja atau hari libur nasional. Koordinat kantor (`-7.033562, 106.949204`) juga di-hardcode ganda pada `ClockIn` dan `ClockOut`.

### 3. Konfigurasi Startup, `.env`, & `GIN_MODE`
**Lokasi:** `main.go:16-47`, `config/app.go:47-80`, `.env`, `.env.production`, `.env.sv`  
**Fakta:**
- `.env` dan `.env.production` memiliki nilai `JWT_SECRET` yang identik dan file kredensial plaintext tersimpan di direktori workspace.
- `ADMIN_PHONE` dan `ADMIN_PASSWORD` di `.env:17-18` tidak dirujuk di kode Go mana pun.
- `GIN_MODE=release` di `.env.production:2` dimuat melalui `godotenv` di `main.go:17` setelah paket `gin` terinisialisasi (tanpa `gin.SetMode`), sehingga tidak mengubah mode Gin bila tidak di-set pada environment OS.
- `main.go` tidak memiliki *graceful shutdown* untuk DB dan scheduler cron; `config/app.go` tidak memvalidasi `DB_PASSWORD` ketika `DATABASE_URL` kosong dan tidak menegakkan `DB_SSLMODE` ketika `DATABASE_URL` diisi.

### 4. Ketidaksesuaian Routing & Dokumentasi (`README.md`, `docs/*`)
**Lokasi:** `routers/modules/attendance/attendance.go:28`, `README.md:41-44, 125, 196, 219`, `docs/reports/01-audit-golang.md`, `docs/tasks/01-plan-customer-bill-payment.md`  
**Fakta:**
- Route list admin attendance memakai trailing slash `adminRoutes.GET("/", ...)` yang berbeda dari seluruh modul lain (`""`).
- `README.md` masih menyebut hasil GORM Gen berada di `database/models/generated` dan `database/query` serta belum dipakai runtime (faktanya ada di `database/gen/models` & `database/gen/query` dan aktif dipakai), menyebut output build `tmp/linux-amd64/app-main` (`.env.sv` memakai `tmp/build/app-main`), serta menyebut startup membersihkan presensi duplikat.
- `docs/reports/01-audit-golang.md` memuat beberapa temuan pra-modularisasi yang sudah ditangani (`all=true`, `JWT_SECRET` kosong, `CreatePayment` non-atomik, pembersihan presensi di `main.go`), sementara temuan login tanpa password masih berlaku dan rencana scoping `employee` pada `01-plan-customer-bill-payment.md` belum lengkap di `subscription` serta `payment/invoice`.

---

## Batasan Audit

Audit dilakukan secara statis tanpa memodifikasi kode dan tanpa menjalankan suite test integrasi terhadap database aktif. Seluruh temuan merujuk langsung pada isi aktual file sumber di `d:\Coding\!Project\System-Wifi\Golang-Backend`.
