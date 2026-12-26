# Rencana Pengembangan Pembayaran Tagihan Customer

**Status:** Backend selesai diimplementasikan; frontend dan verifikasi alur masih menunggu
**Branch backend:** `feature/customer-bill-payment`, dibuat dari `development`  
**Branch frontend:** `feature/customer-bill-payment`, dibuat dari `development`

## 1. Tujuan dan keputusan bisnis

Customer dapat melihat tagihan langganan berjalan dan mengirim bukti pembayaran lewat aplikasi. Pengajuan menunggu verifikasi admin/karyawan. Jatuh tempo hanya maju satu bulan setelah pengajuan disetujui.

Keputusan yang telah dikonfirmasi:

- Upload customer menghasilkan status `pending`.
- Admin/karyawan dapat menyetujui atau menolak pengajuan.
- Penolakan tidak mengubah jatuh tempo; customer dapat mengajukan ulang untuk periode yang sama.
- Hanya satu pengajuan aktif untuk satu periode tagihan. Aturan lock 14 hari diganti dengan pembatasan per periode.
- Customer, paket, nominal, dan periode ditentukan backend dari JWT dan langganan; client tidak boleh memilih atau mengubah nilai tersebut.
- Customer dapat memulai langganan sendiri saat belum memiliki langganan aktif, dengan memilih paket yang tersedia.
- Customer dapat meminta berhenti langganan dari halaman langganan.
- Langganan baru mencatat tanggal mulai. Tagihan pertama jatuh tempo satu bulan setelah tanggal mulai; siklus berikutnya mengikuti jatuh tempo langganan.
- Penghentian berlaku segera dengan status `cancelled`; customer perlu memulai langganan baru untuk aktif kembali.
- Pembatalan dan perubahan langganan ditolak selama ada pengajuan bukti berstatus `pending`, agar review tidak berlomba dengan perubahan paket/status.

## 2. Kondisi sekarang

- Tabel `payments` mencatat pembayaran yang langsung dianggap `paid`, dibuat oleh admin/karyawan.
- Customer hanya dapat melihat riwayat; belum ada pengajuan, bukti, atau proses review.
- `CreatePayment` memeriksa lock 14 hari, menyimpan payment, lalu menyimpan `Subscription.NextDueDate` melalui dua operasi terpisah. Ini membuka risiko payment tersimpan tanpa perpanjangan dan race saat dua request bersamaan.
- Customer hanya dapat membaca data langganan melalui endpoint yang menerima customer ID pada URL. Belum tersedia endpoint self-service untuk mulai atau berhenti langganan.
- Model subscription memiliki `CreatedAt`, `BillingDay`, `NextDueDate`, dan status, tetapi belum menyimpan tanggal mulai atau waktu pembatalan secara eksplisit.
- Folder `storage` tersedia tetapi backend belum mempunyai alur upload bukti atau akses file terautentikasi.

## 3. Definisi periode tagihan

Periode aktif memakai `Subscription.NextDueDate` yang berlaku ketika pengajuan dibuat. Nilai ini menjadi tanggal jatuh tempo/tagihan yang customer lihat; backend menyimpan snapshot periode pada pengajuan. Server tidak memakai bulan/periode yang dikirim client.

Setelah payment disetujui atau dicatat langsung oleh petugas, `NextDueDate` maju satu bulan dari nilai yang sedang dikunci. Pengajuan pending mempertahankan periode yang sama sampai disetujui atau ditolak.

## 4. Alur customer

1. Customer membuka halaman tagihan berjalan.
2. Frontend meminta detail tagihan untuk customer dari JWT: paket, jatuh tempo/periode, harga, PPN, total, status pembayaran/pengajuan, dan kemampuan mengajukan.
3. Customer memilih metode non-tunai dan mengunggah bukti.
4. Backend memastikan customer mempunyai langganan aktif, tipe/ukuran file sah, dan tidak ada payment lunas atau pengajuan pending pada periode tersebut.
5. Backend menyimpan submission `pending` berikut customer, subscription, paket dan nilai snapshot, periode, metode, proof key, serta waktu upload.
6. Selama pending customer tidak dapat membuat pengajuan lain untuk periode itu. Jika ditolak, customer boleh mengirim submission baru; riwayat lama tetap tersedia.

### Customer memulai langganan

1. Jika customer tidak memiliki subscription aktif, halaman langganan menampilkan pilihan paket dan tombol **Mulai Berlangganan**.
2. Customer memilih `wifi_package_id`; backend mengambil customer dari JWT dan memvalidasi paket.
3. Backend mencatat tanggal mulai dari waktu server zona `Asia/Jakarta`, menetapkan `BillingDay` dari tanggal mulai, lalu menghitung jatuh tempo pertama satu bulan setelah tanggal mulai.
4. Customer tidak dapat menetapkan tanggal mulai, billing day, harga, status, atau jatuh tempo melalui payload.
5. Bila tanggal mulai berada di hari yang tidak ada pada bulan berikutnya (misalnya tanggal 31), jatuh tempo memakai hari terakhir bulan berikutnya.
6. Periode tagihan pertama adalah `NextDueDate`, yang selanjutnya dapat dibayar melalui alur upload bukti.
7. Karena customer ID pada subscription bersifat unik, bila ada row lama berstatus cancelled, backend mengaktifkannya kembali dan mencatat tanggal mulai baru. Start baru ditolak jika sudah ada subscription aktif.

### Customer berhenti langganan

- Customer meminta berhenti dari subscription aktif miliknya. Backend mendapatkan customer ID dari JWT, mengunci row subscription, memvalidasi status aktif, lalu mencatat status `cancelled` serta `CancelledAt`.
- Customer tidak dapat mengirim subscription ID milik customer lain atau membatalkan subscription yang bukan miliknya.
- Customer tanpa subscription aktif tidak dapat membatalkan.
- Saat status cancelled, backend tidak membuat periode tagihan baru dan customer tidak dapat mengirim bukti untuk periode baru.

## 5. Alur admin/karyawan

- Daftar pembayaran menampilkan antrean submission pending dan payment lunas.
- Admin/karyawan melihat rincian, mengakses bukti melalui API terproteksi, lalu approve atau reject.
- Reject wajib disertai alasan. Tidak ada perubahan jatuh tempo atau payment lunas.
- Approve hanya menerima submission pending. Dalam satu transaksi, backend membuat payment `paid`, menautkannya ke submission, mengubah submission menjadi approved, menyimpan reviewer/waktu, dan memajukan `NextDueDate` satu bulan.
- Review ulang atau approval bersamaan tidak boleh menghasilkan payment atau perpanjangan kedua.
- Input langsung petugas tetap tersedia untuk transaksi yang diterima langsung (misalnya tunai). Jika submission untuk periode sama masih pending, petugas harus menyelesaikannya dahulu.

## 6. Rancangan data

### `payment_submissions` (baru)

- `id`, `customer_id`, `subscription_id`, `billing_period`, `wifi_package_id`
- Snapshot `package_price`, `ppn`, `total_amount`
- `payment_method`, `proof_path` privat
- `status`: `pending`, `approved`, `rejected`
- `rejection_reason` nullable, `reviewed_by_id`, `reviewed_at` nullable
- `payment_id` nullable, unik bila terisi; timestamps

Submission ditaruh pada tabel tersendiri supaya payment ledger hanya memuat pembayaran final dan percobaan yang ditolak tetap tercatat. Payment yang dibuat dari approval memiliki referensi unik ke submission.

### `subscriptions` (perubahan)

- Tambahkan `started_at` dan nullable `cancelled_at` untuk mencatat tanggal mulai dan waktu pembatalan.
- Start customer mengisi atau memperbarui row subscription dengan status active, paket, tanggal mulai, billing day, dan jatuh tempo.
- Cancel mengubah hanya row milik customer yang active menjadi cancelled.
- Row subscription dipertahankan karena `customer_id` unik; start ulang memakai row tersebut dan menetapkan tanggal mulai serta jatuh tempo baru.

### `payments` (perubahan kompatibel)

- Tetap menjadi ledger/invoice pembayaran lunas untuk laporan dan riwayat.
- Tambahkan `billing_period` dan nullable `submission_id`.
- Field tambahan nullable bagi data lama.
- Payment manual dan hasil approval sama-sama memakai periode langganan dan transaksi atomik.

## 7. Rancangan API

Endpoint berikut sudah tersedia pada branch backend ini.

### Customer

- `GET /api/payments/current-bill`: ambil tagihan sendiri berdasarkan JWT.
- `POST /api/payments/current-bill/submissions`: multipart berisi `payment_method` dan `proof`; customer ID, harga, paket, due date, dan periode tidak boleh dikirim sebagai otoritas client.
- Riwayat customer memuat payment final dan status pengajuan periode berjalan (atau endpoint submissions terpisah).
- `POST /api/subscriptions/me`: mulai subscription sendiri; payload hanya memuat `wifi_package_id`.
- `POST /api/subscriptions/me/cancel`: batalkan subscription aktif sendiri; customer ID diambil dari JWT.
- `GET /api/subscriptions/me`: endpoint pembacaan subscription sendiri agar halaman customer tidak perlu mengirim ID di URL. Endpoint lama dapat tetap tersedia dengan pemeriksaan ownership.

### Admin/karyawan

- `GET /api/payments/submissions?status=pending|approved|rejected`: daftar pengajuan. Admin melihat semua; karyawan hanya melihat pengajuan customer yang didaftarkan oleh karyawan tersebut.
- `GET /api/payments/submissions/:id/proof`: endpoint autentikasi untuk membaca bukti; customer hanya bukti miliknya, admin/karyawan untuk review.
- `PATCH /api/payments/submissions/:id/review`: `approved` atau `rejected`; alasan wajib untuk rejected.
- Karyawan hanya dapat melihat bukti dan memeriksa pengajuan customer yang didaftarkannya; admin dapat memeriksa semua.
- Endpoint invoice manual tetap ada dan menerapkan satu payment per billing period.

## 8. Bukti pembayaran dan keamanan file

- Simpan di `storage/app/private/payment-proof` menggunakan nama acak backend; jangan gunakan nama file dari client sebagai path.
- Tipe awal: JPEG, PNG, WebP, PDF. Validasi MIME dari isi file selain ekstensi. Batas awal 5 MB.
- Jangan expose direktori melalui static public route. Route view/download memeriksa JWT, role, dan kepemilikan.
- Jika DB gagal setelah file ditulis, hapus file orphan. File lama baru dibersihkan setelah penggantian bukti berhasil.
- Backup production mencakup direktori bukti dan database.

## 9. Transaksi dan konkurensi

Proses create submission, direct payment, dan approval memakai transaksi GORM dan row lock pada subscription customer (`FOR UPDATE`). Setelah subscription dikunci, backend membaca periode dan mengecek submission/payment yang ada. Ini menserialisasi dua request untuk customer/periode yang sama.

Approval menyimpan payment, status submission/reviewer, dan `NextDueDate` sekaligus. Bila salah satu query gagal, transaksi rollback. File system tidak ikut transaksi PostgreSQL, sehingga handler/service perlu membersihkan file baru jika transaksi gagal.

Pemeriksaan duplikasi periode dilakukan di seluruh jalur: upload customer, approval, dan input manual. Database juga mencegah satu submission menghasilkan lebih dari satu payment melalui unique constraint pada `payments.submission_id`.

## 10. Perubahan frontend

### Customer

- Tambah kartu tagihan aktif pada halaman pembayaran/langganan: paket, periode/jatuh tempo, nominal/PPN, status, alasan reject, dan upload.
- Form metode non-tunai, pilih/pratinjau file, indikator upload, error dan konfirmasi sukses.
- Disable upload saat status pending atau sudah lunas; izinkan kirim ulang setelah reject.
- Refresh data tagihan dan riwayat sesudah upload.
- Di halaman langganan, tampilkan detail subscription aktif dan tombol **Berhenti Langganan** dengan konfirmasi. Jika tidak ada yang aktif, tampilkan pilihan paket dan tombol **Mulai Berlangganan**.
- Setelah start, tampilkan tanggal mulai, paket, billing day, dan jatuh tempo pertama satu bulan kemudian.
- Setelah cancel, muat ulang subscription dan tagihan agar UI mengikuti status baru.

### Admin/karyawan

- Tambah antrean pending dalam modul pembayaran.
- Detail menampilkan bukti dari endpoint protected bersama data customer, paket, nilai, periode, dan metode.
- Tambah approve serta reject dengan input alasan; perbarui badge/status dan daftar setelah review.

## 11. Status implementasi

Selesai pada backend:

1. Menambahkan model submission, kolom periode dan referensi pada payment, serta timestamp mulai/batal subscription. Startup memakai `AutoMigrate` yang sudah ada.
2. Menyediakan GET, start, dan cancel subscription sendiri dengan identitas customer dari JWT.
3. Menyimpan bukti secara privat di `storage/app/private/payment-proof`, membatasi isi ke JPEG/PNG/WebP/PDF maksimal 5 MB, dan menyajikannya hanya lewat endpoint terautentikasi.
4. Menyediakan current bill dan upload pengajuan customer tanpa mempercayai nilai customer/paket/harga/periode dari client.
5. Menyediakan antrean dan review approve/reject dengan reviewer, waktu, alasan, dan batas akses karyawan.
6. Membuat input pembayaran petugas dan approval atomik dengan row lock; membatasi pembayaran satu kali per periode dan menghapus lock 14 hari.

Belum selesai:

1. UI customer dan UI admin/karyawan serta API client/types pada frontend.
2. Dokumentasi operasional backup bukti pembayaran dan prosedur retensi.
3. Verifikasi terarah untuk ownership, kalender tanggal 29/30/31, rollback database/file, persaingan request, dan alur end-to-end sebelum merge/deploy.

## 12. Skenario verifikasi

- Customer tanpa langganan aktif tidak dapat membuat pengajuan.
- Customer dapat start satu subscription; payload tidak dapat menetapkan customer ID, start date, billing day, atau due date.
- Start ditolak jika subscription sudah aktif; tanggal 29/30/31 menghasilkan jatuh tempo valid pada bulan berikutnya.
- Customer hanya dapat cancel subscription aktif miliknya; akses ke ID customer lain dan request cancel berulang ditolak.
- Cancel menghentikan tagihan baru; restart memakai row subscription yang sama dan mencatat tanggal mulai baru.
- Customer tidak dapat melihat atau mengakses bukti milik customer lain.
- Nilai/periode/paket yang dimanipulasi client tidak mengubah tagihan server.
- File kosong, terlalu besar, atau tipe tak diizinkan ditolak.
- Upload kedua ketika pending atau setelah paid ditolak; upload ulang setelah reject diperbolehkan.
- Reject membutuhkan alasan dan tidak memajukan jatuh tempo.
- Approve menghasilkan satu payment paid dan satu perpanjangan satu bulan.
- Request upload/approval/manual payment bersamaan tidak menggandakan payment atau perpanjangan.
- Kegagalan DB tidak meninggalkan state parsial atau file orphan.

## 13. Batasan dan keputusan implementasi

- Periode tagihan diturunkan dari `Subscription.NextDueDate`; sistem belum memiliki konsep invoice bulanan terpisah.
- Self-service customer memakai metode non-tunai; Cash tetap untuk petugas.
- JPEG/PNG/WebP/PDF dan batas 5 MB merupakan default teknis awal.
- Alur hanya membuat pengajuan untuk periode aktif, bukan periode bulan depan yang belum jatuh.
- Cancel mengubah status layanan segera; keputusan ini belum memiliki masa tenggang sampai `NextDueDate`.
- Cancel dan perubahan langganan diblokir saat ada submission `pending`; admin/karyawan perlu menolak atau menyetujui pengajuan terlebih dahulu.
- Package yang dipilih saat mulai langganan harus merupakan row paket yang masih tersedia di database. Model saat ini belum memiliki flag aktif/nonaktif paket.
- Jalankan `go build ./...` sebagai pemeriksaan kompilasi; skenario bisnis dan race masih perlu diverifikasi sebelum merge/deploy.

