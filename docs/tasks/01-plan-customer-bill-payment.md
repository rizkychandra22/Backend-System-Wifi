# Rencana Pengembangan Pembayaran Tagihan Customer

**Status:** Rencana, belum diimplementasikan  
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

## 2. Kondisi sekarang

- Tabel `payments` mencatat pembayaran yang langsung dianggap `paid`, dibuat oleh admin/karyawan.
- Customer hanya dapat melihat riwayat; belum ada pengajuan, bukti, atau proses review.
- `CreatePayment` memeriksa lock 14 hari, menyimpan payment, lalu menyimpan `Subscription.NextDueDate` melalui dua operasi terpisah. Ini membuka risiko payment tersimpan tanpa perpanjangan dan race saat dua request bersamaan.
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

### `payments` (perubahan kompatibel)

- Tetap menjadi ledger/invoice pembayaran lunas untuk laporan dan riwayat.
- Tambahkan `billing_period` dan nullable `submission_id`.
- Field tambahan nullable bagi data lama.
- Payment manual dan hasil approval sama-sama memakai periode langganan dan transaksi atomik.

## 7. Rancangan API

Path berikut rancangan awal dan bisa diselaraskan dengan route yang sudah ada saat implementasi.

### Customer

- `GET /api/payments/current-bill`: ambil tagihan sendiri berdasarkan JWT.
- `POST /api/payments/current-bill/submissions`: multipart berisi `payment_method` dan `proof`; customer ID, harga, paket, due date, dan periode tidak boleh dikirim sebagai otoritas client.
- Riwayat customer memuat payment final dan status pengajuan periode berjalan (atau endpoint submissions terpisah).

### Admin/karyawan

- Daftar payment mendukung melihat submission pending.
- `GET /api/payments/submissions/:id/proof`: endpoint autentikasi untuk membaca bukti; customer hanya bukti miliknya, admin/karyawan untuk review.
- `PATCH /api/payments/submissions/:id/review`: `approved` atau `rejected`; alasan wajib untuk rejected.
- Endpoint invoice manual tetap ada dan menerapkan satu payment per billing period.

## 8. Bukti pembayaran dan keamanan file

- Simpan di `storage/payment-proofs` menggunakan nama acak backend; jangan gunakan nama file dari client sebagai path.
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

### Admin/karyawan

- Tambah antrean pending dalam modul pembayaran.
- Detail menampilkan bukti dari endpoint protected bersama data customer, paket, nilai, periode, dan metode.
- Tambah approve serta reject dengan input alasan; perbarui badge/status dan daftar setelah review.

## 11. Urutan implementasi

1. Tambah model/migrasi submission dan kolom kompatibel di payment.
2. Buat validasi, penyimpanan privat, akses bukti, serta cleanup file.
3. Buat endpoint current bill dan upload submission dengan customer ID dari JWT.
4. Buat antrean serta endpoint approve/reject.
5. Ubah create payment manual dan approval menjadi atomik dengan row lock; ganti lock 14 hari dengan batas periode.
6. Bangun UI customer dan UI admin/karyawan serta update API client/types.
7. Perbarui dokumentasi backup/deploy.
8. Verifikasi alur, akses, transaksi, file, dan race conditions sebelum merge/deploy.

## 12. Skenario verifikasi

- Customer tanpa langganan aktif tidak dapat membuat pengajuan.
- Customer tidak dapat melihat atau mengakses bukti milik customer lain.
- Nilai/periode/paket yang dimanipulasi client tidak mengubah tagihan server.
- File kosong, terlalu besar, atau tipe tak diizinkan ditolak.
- Upload kedua ketika pending atau setelah paid ditolak; upload ulang setelah reject diperbolehkan.
- Reject membutuhkan alasan dan tidak memajukan jatuh tempo.
- Approve menghasilkan satu payment paid dan satu perpanjangan satu bulan.
- Request upload/approval/manual payment bersamaan tidak menggandakan payment atau perpanjangan.
- Kegagalan DB tidak meninggalkan state parsial atau file orphan.

## 13. Asumsi untuk ditinjau sebelum implementasi

- Periode tagihan diturunkan dari `Subscription.NextDueDate`; sistem belum memiliki konsep invoice bulanan terpisah.
- Self-service customer memakai metode non-tunai; Cash tetap untuk petugas.
- JPEG/PNG/WebP/PDF dan batas 5 MB merupakan default teknis awal.
- Alur hanya membuat pengajuan untuk periode aktif, bukan periode bulan depan yang belum jatuh.

