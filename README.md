# Vanessa Laundry — Panduan Struktur Proyek

Repository ini adalah aplikasi Sistem Informasi Manajemen Vanessa Laundry berbasis Go, `net/http`, `html/template`, dan MySQL/MariaDB.

Struktur `internal/` mengikuti pemisahan handler, service, repository, model, middleware, konfigurasi, dan database.

## 1. Struktur folder

```text
vanessa-laundry/
├── cmd/
│   ├── server/
│   │   └── main.go              # Entry point: merangkai dependency dan menjalankan HTTP server
│   └── seed-admin/
│       └── main.go              # Membuat/memperbarui akun pemilik
├── internal/
│   ├── config/                  # Membaca dan memvalidasi konfigurasi aplikasi
│   ├── database/                # Inisialisasi koneksi dan utilitas database
│   ├── middleware/              # Autentikasi, session, security headers, dll.
│   ├── handler/                 # HTTP handler: menerima request dan mengirim response
│   ├── service/                 # Aturan bisnis dan validasi proses
│   ├── repository/              # Query SQL dan akses data
│   ├── model/                   # Struct/model data yang dipakai antar-layer
│   └── helper/                  # Fungsi bantuan umum yang benar-benar reusable
├── migrations/
│   ├── 001_schema.sql           # Skema dan data master awal
│   ├── 002_order_number_sequence.sql
│   └── 003_reporting_indexes.sql
├── static/
│   ├── css/                     # File stylesheet
│   ├── js/                      # JavaScript sisi browser
│   └── images/                  # Gambar/logo
├── templates/
│   ├── layouts/                 # Template dasar, misalnya base.html
│   ├── pages/                   # Halaman, misalnya dashboard.html dan orders.html
│   └── partials/                # Komponen HTML berulang: header, sidebar, footer
├── .env.example                 # Contoh konfigurasi; aman untuk dibagikan
├── .gitignore
├── go.mod
└── README.md
```

## 2. Tanggung jawab setiap layer

Alur request yang disarankan:

```text
Browser
   |
   v
Handler  -> membaca request, validasi format dasar, menentukan HTTP response
   |
   v
Service  -> menjalankan aturan bisnis dan validasi proses
   |
   v
Repository -> menjalankan query SQL
   |
   v
MySQL/MariaDB
```

Model dipakai sebagai bentuk data yang dipertukarkan antar-layer. Middleware berjalan sebelum handler untuk kebutuhan seperti autentikasi dan security headers.

### `cmd/server`
Hanya untuk merangkai aplikasi:
- membaca konfigurasi;
- membuka koneksi database;
- memuat template;
- membuat repository, service, dan handler;
- mendaftarkan route;
- menjalankan HTTP server.

Hindari menaruh query SQL atau aturan bisnis di `main.go`.

### `internal/handler`
Satu file atau kelompok file untuk satu area fitur. Contoh:
- `order_handler.go`: daftar/detail order dan perubahan status;
- `payment_handler.go`: halaman dan pencatatan pembayaran;
- `report_handler.go`: laporan harian.

Handler tidak seharusnya menulis query SQL langsung.

### `internal/service`
Tempat aturan bisnis. Contoh:
- memastikan status laundry hanya maju sesuai urutan;
- memastikan jumlah pembayaran tidak melebihi sisa tagihan;
- menghitung sisa tagihan dari total order dikurangi seluruh pembayaran.

### `internal/repository`
Tempat query SQL. Contoh:
- mengambil daftar order;
- mengambil riwayat status;
- menyimpan pembayaran;
- mengambil data laporan.

Repository tidak mengurus tampilan HTML atau membaca HTTP request.

### `internal/model`
Berisi struct seperti `Order`, `Payment`, `StatusHistory`, dan `DailyReport`. Sesuaikan field dengan skema database yang disepakati.

### `internal/config` dan `internal/database`
`config` mengelola konfigurasi aplikasi. `database` mengelola koneksi database. Pilih satu tempat sebagai pemilik fungsi koneksi agar tidak ada implementasi koneksi ganda.

### `internal/middleware`
Berisi fungsi pembungkus handler, misalnya pemeriksaan login dan security headers.

### `internal/helper`
Hanya untuk fungsi umum yang dipakai lintas fitur. Jangan menjadikan folder ini tempat menaruh semua fungsi yang belum jelas lokasinya.

## 3. Aturan dependensi

Ikuti arah dependensi berikut:

- Handler boleh memanggil Service.
- Service boleh memanggil Repository.
- Repository boleh memakai koneksi `*sql.DB`.
- Model boleh dipakai oleh Handler, Service, dan Repository.
- Repository tidak boleh mengimpor Handler.
- Service tidak boleh mengimpor Handler.
- Hindari siklus import antar-package.

Karena setiap folder `internal/...` adalah package Go yang terpisah, gunakan nama yang diawali huruf kapital untuk tipe/fungsi yang perlu diakses package lain. Contoh: `type OrderService`, `func NewOrderService(...)`.

Contoh pola constructor (ilustrasi, bukan implementasi siap pakai):

```go
orderRepo := repository.NewOrderRepository(db)
orderService := service.NewOrderService(orderRepo)
orderHandler := handler.NewOrderHandler(orderService)
```

Sesuaikan nama constructor dan parameter dengan implementasi tim.

## 4. Migration database

Migration yang tersedia:

- `migrations/001_schema.sql`: membuat database `vanessa_laundry`, 10 tabel utama, kategori pengeluaran, dan dua layanan awal.
- `migrations/002_order_number_sequence.sql`: sequence nomor order dan backfill nomor order lama.
- `migrations/003_reporting_indexes.sql`: indeks untuk pencarian dan agregasi laporan.

Jalankan migration melalui `go run ./cmd/migrate` agar setiap versi dicatat dan diterapkan berurutan. Jangan menjalankan migration ulang secara manual pada database yang sudah dipakai aplikasi.

### Aturan menambah migration

Jangan mengubah migration lama setelah dipakai bersama oleh anggota tim atau sudah dijalankan pada database masing-masing. Untuk perubahan skema berikutnya, buat file baru dengan nomor berurutan, misalnya:

```text
migrations/
├── 001_schema.sql
├── 002_add_order_indexes.sql
└── 003_add_new_column.sql
```

Nama di atas hanya contoh penamaan. Isi migration harus berasal dari perubahan skema yang benar-benar disepakati. Catat perubahan dan urutan eksekusinya di Pull Request.

## 5. Konfigurasi dan menjalankan aplikasi

1. Pastikan Go 1.24 atau lebih baru dan MySQL 8.0.13+ atau MariaDB 10.2.1+ sudah terpasang.
2. Jalankan server MySQL atau MariaDB, termasuk MariaDB yang disertakan dengan XAMPP.
3. Buat database menggunakan migration.
4. Salin `.env.example` menjadi `.env` jika diperlukan untuk dokumentasi konfigurasi lokal.
5. Periksa `README` dan kode `cmd/server` untuk mengetahui environment variable yang benar-benar dibaca program.

File `.env` **tidak otomatis dimuat**. Program membaca environment variable proses. Jalankan command dari root repository di PowerShell; sesuaikan kredensial dan port server MySQL/MariaDB:

```powershell
$env:DB_DSN = "root:password@tcp(127.0.0.1:3306)/vanessa_laundry?parseTime=true&charset=utf8mb4&loc=Local"
$secretBytes = New-Object byte[] 32
$rng = [Security.Cryptography.RandomNumberGenerator]::Create()
$rng.GetBytes($secretBytes)
$rng.Dispose()
$env:APP_SECRET = [Convert]::ToBase64String($secretBytes)
$env:APP_ENV = "development"
$env:APP_ADDR = ":8080"

go run ./cmd/migrate
```

`cmd/migrate` membuat database sesuai nama pada `DB_DSN` jika belum ada, lalu menerapkan migration yang belum tercatat. Migration awal `001_schema.sql` dipertahankan.

Untuk menyiapkan dua akun pemilik, jalankan setelah migration. Nilai password dibaca dari environment, tidak disimpan di source code:

```powershell
$env:OWNER_1_NAME = "Nama Pemilik 1"
$env:OWNER_1_USERNAME = "pemilik1"
$env:OWNER_1_PASSWORD = "password-acak-minimal-12-karakter"
$env:OWNER_2_NAME = "Nama Pemilik 2"
$env:OWNER_2_USERNAME = "pemilik2"
$env:OWNER_2_PASSWORD = "password-acak-minimal-12-karakter"
go run ./cmd/seed-admin
```

Setelah akun pemilik dibuat, jalankan server:

```powershell
go run ./cmd/server
```

Buka `http://localhost:8080`.

Login memakai username/password dengan verifikasi bcrypt dan cookie session bertanda tangan yang berlaku 8 jam. Form login tidak memakai token CSRF terpisah; CSRF tetap diwajibkan pada operasi POST terautentikasi, termasuk logout. MFA tidak diterapkan.

Server memerlukan `APP_SECRET` minimal 32 karakter. Untuk produksi gunakan secret acak, `APP_ENV=production`, HTTPS, dan secure cookie; aplikasi menolak secure cookie nonaktif pada mode produksi. `BUSINESS_PHONE` bersifat opsional karena nomor telepon usaha belum tersedia di dokumen sumber.

MySQL dan MariaDB didukung. Migration awal memakai expression default tanggal; gunakan MySQL 8.0.13+ atau MariaDB 10.2.1+. Pastikan versi server sebelum menjalankan migration.
Tanggal operasional order menggunakan zona waktu WIB (Asia/Jakarta), sesuai lokasi usaha.
Migration lama sudah berisi layanan Kilat seharga Rp6.000. Nilai ini dipertahankan, tetapi belum dikonfirmasi pemilik dan perlu ditinjau sebelum dipakai untuk transaksi.

### Test dan uji manual

Jalankan:

```powershell
go test -p 1 ./...
go vet -p 1 ./...
go build -p 1 ./...
```

Alur uji dengan MySQL/MariaDB: terapkan migration, seed dua akun, login sebagai pemilik, buat/edit pelanggan dan master layanan/mesin, buat order dengan satu dan beberapa layanan, periksa snapshot harga dan estimasi, catat pembayaran sebagian lalu pelunasan, pastikan pembayaran melebihi sisa ditolak, cetak nota/label, majukan status satu per satu, catat pengeluaran biasa dan servis dengan mesin, lalu bandingkan dasbor/laporan dengan transaksi. Ubah rentang laporan dan gunakan fungsi cetak browser. Periksa timeline status dan pengguna pada setiap perubahan.

## 6. Cara bekerja bersama tim

Sebelum mulai mengerjakan fitur:

1. Tarik perubahan terbaru dari `main`.
2. Buat branch untuk pekerjaan sendiri.
3. Pastikan nama route, nama tabel/kolom, model, dan aturan bisnis disepakati.
4. Implementasikan fitur sesuai layer.
5. Jalankan formatter dan test.
6. Push branch dan buat Pull Request ke `main`.

Contoh:

```powershell
git switch main
git pull origin main
git switch -c feature/nama-fitur

# setelah coding
gofmt -w .
go test ./...
git add .
git commit -m "feat: deskripsi fitur"
git push -u origin feature/nama-fitur
```

Jangan mengerjakan langsung di branch `main`. Jangan commit `.env`, kredensial database, password admin, atau data pelanggan asli.

## 7. Pembagian tanggung jawab fitur

| Anggota | Area pekerjaan |
|---|---|
| Leo (koordinator) | Fondasi proyek, login, master layanan dan mesin, laporan biaya mesin, integrasi |
| Fachreza | Order baru, cetak nota/label, dashboard, laporan cucian belum selesai |
| Caesar | Daftar order, perubahan status dan riwayat, pembayaran, laporan harian |
| Hilal | Master pelanggan, pengeluaran, laporan laba bulanan dan pelanggan langganan, data contoh, uji pemilik |

Setiap anggota sebaiknya membuat perubahan pada file milik fiturnya. Jika perlu mengubah file bersama seperti `main.go`, route, model bersama, atau migration, koordinasikan terlebih dahulu.

## 8. Aturan bisnis penting

- Status laundry: `Diterima` → `Dicuci` → `Dijemur/Disetrika` → `Siap Diambil/Diantar` → `Selesai`.
- Setiap perubahan status harus dicatat di `riwayat_status`, termasuk waktu dan pengguna.
- Harga layanan disalin ke detail transaksi saat order dibuat agar perubahan harga master tidak mengubah transaksi lama.
- Sisa tagihan dihitung dari total tagihan dikurangi akumulasi pembayaran.
- Pemasukan harian dihitung berdasarkan tanggal pembayaran (`pembayaran.tgl_bayar`), bukan tanggal order.
- Pengeluaran servis mesin harus dikaitkan dengan mesin.
- Biaya servis mesin yang melebihi 50% harga beli menjadi tanda untuk mempertimbangkan pembelian mesin baru.

## 9. Status implementasi

Fitur yang tersedia: autentikasi akun pemilik, konfigurasi dan migration MySQL/MariaDB, CRUD pelanggan/layanan/mesin, order multi-layanan dengan snapshot harga, nota dan label cetak, pencarian/filter order, transisi dan riwayat status, pencatatan pembayaran, pencatatan pengeluaran, dasbor, dan laporan operasional/manajemen. Test unit mencakup validasi aturan order, pembayaran, pengeluaran, status, sesi, password, dan pemisahan SQL migration.

Laporan dapat dicetak atau disimpan sebagai PDF menggunakan dialog cetak browser. Laporan pendapatan per layanan dan pelanggan dikelompokkan berdasarkan tanggal order; pemasukan kas dan laba bersih tetap menggunakan tanggal pembayaran dikurangi tanggal pengeluaran. Ambang rekomendasi servis dapat diubah pada filter laporan (default 50%, berlaku untuk laporan yang sedang diminta).
