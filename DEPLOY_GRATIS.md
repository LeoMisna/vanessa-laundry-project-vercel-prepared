# Deploy Gratis: Aplikasi Go + Database MySQL-compatible (TiDB Cloud Starter) + Render

Hasil riset per awal Desember 2026. Kebijakan paket gratis sering berubah, jadi cek ulang halaman harga masing-masing sebelum hari presentasi.

## 1. Rekomendasi singkat

| Peran | Layanan | Alasan |
|---|---|---|
| Database | **TiDB Cloud Starter** | Gratis tanpa kartu kredit, kompatibel dengan protokol dan sintaks MySQL, jadi **kode Go dan SQL kalian tidak perlu diubah** |
| Aplikasi Go | **Render** (Web Service, paket Free, runtime Docker) | Gratis tanpa kartu kredit, deploy langsung dari GitHub, HTTPS otomatis |

Perubahan yang dibutuhkan hanya pada **nilai `DB_DSN`** dan beberapa variabel lingkungan. Tidak ada perubahan kode.

## 2. Perbandingan pilihan database gratis

| Pilihan | Status | Cocok untuk proyek ini? |
|---|---|---|
| **TiDB Cloud Starter** | Gratis, tanpa kartu; kompatibel MySQL; kuota bulanan terbatas; wajib TLS; instans bisa "tidur" saat sepi | **Ya, paling mudah** (nol perubahan kode) |
| MySQL gratis lain (Aiven, PlanetScale) | Menurut ulasan terbaru, Aiven berhenti menawarkan MySQL gratis dan PlanetScale tidak punya paket gratis | Tidak |
| PostgreSQL gratis (Neon, Supabase) | Gratis, tetapi PostgreSQL, bukan MySQL | Bisa, tetapi **harus menulis ulang** repository, migrasi, dan pembuat migrasi (lihat bagian 8) |
| PostgreSQL bawaan Render (paket gratis) | Kedaluwarsa setelah 30 hari | Tidak cocok untuk demo yang harus hidup sampai penilaian |
| SQLite/Turso | Gratis | Perlu menulis ulang SQL juga; tidak disarankan mendekati tenggat |

## 3. Siapkan database di TiDB Cloud Starter

1. Daftar di TiDB Cloud (bisa dengan akun Google atau GitHub), lalu buat cluster **Starter** (gratis). Pilih region terdekat yang tersedia.
2. Buka cluster, klik **Connect**, pilih koneksi **public**, dan pilih driver/bahasa **Go** atau **General**. Catat:
   - Host, misalnya `gateway01.<region>.prod.aws.tidbcloud.com`
   - Port `4000`
   - Username dengan awalan, misalnya `abc123xyz.root`
   - Nama database bawaan (`test`)
3. Buat/atur kata sandi. **Pakai kata sandi huruf dan angka saja (minimal 16 karakter)**. Karakter seperti `/`, `@`, atau `:` bisa merusak format DSN Go.
4. Susun `DB_DSN` (satu baris, tanpa spasi):

```
USERNAME.root:KATASANDI@tcp(HOST:4000)/test?parseTime=true&charset=utf8mb4&tls=true
```

Contoh bentuknya (ganti semua huruf kapital):

```
abc123xyz.root:KataSandi1234567890@tcp(gateway01.ap-southeast-1.prod.aws.tidbcloud.com:4000)/test?parseTime=true&charset=utf8mb4&tls=true
```

Catatan: `tls=true` wajib. Parameter `loc=Local` pada contoh README boleh dihapus; zona waktu bisnis aplikasi sudah memakai WIB di kode.

## 4. Jalankan migrasi dan buat akun dari laptop (sekali saja)

Render paket gratis tidak punya akses shell, jadi migrasi dilakukan dari laptop yang terhubung internet. Jalankan di PowerShell, dari folder proyek:

```powershell
$env:DB_DSN = "ISI_DSN_TIDB_DI_SINI"
$secretBytes = New-Object byte[] 48
[Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($secretBytes)
$env:APP_SECRET = [Convert]::ToBase64String($secretBytes)
go run ./cmd/migrate
```

Lalu buat akun pemilik:

```powershell
$env:OWNER_1_NAME = "Nama Pemilik 1"
$env:OWNER_1_USERNAME = "pemilik1"
$env:OWNER_1_PASSWORD = "password-acak-minimal-12-karakter"
$env:OWNER_2_NAME = "Nama Pemilik 2"
$env:OWNER_2_USERNAME = "pemilik2"
$env:OWNER_2_PASSWORD = "password-acak-minimal-12-karakter"
go run ./cmd/seed-admin
```

### Bila migrasi gagal
- **Error `foreign key`:** skema memakai foreign key. TiDB mendukung foreign key secara penuh pada versi 8.5 ke atas. Cek versi dengan menjalankan `SELECT VERSION();` di SQL Editor TiDB Cloud. Jika versinya lebih lama dan error muncul, kabari saya; solusinya membuat migrasi khusus tanpa foreign key.
- **`Access denied` / `unknown database`:** pastikan username memakai awalan (`abc123xyz.root`) dan nama database di DSN adalah `test` (atau database yang sudah kamu buat di TiDB Cloud).
- **Timeout:** pastikan memakai endpoint **public** dan `tls=true`.
- Jangan menjalankan `001_schema.sql` secara manual; biarkan `cmd/migrate` yang mencatat versi.

## 5. Berkas deployment

Salin dua berkas ini ke **folder utama repositori** (sejajar dengan `go.mod`): `Dockerfile` dan `.dockerignore`. Lalu:

```powershell
git add Dockerfile .dockerignore
git commit -m "Tambah Dockerfile untuk deploy gratis"
git push
```

## 6. Deploy di Render

1. Daftar di Render dengan akun GitHub (tanpa kartu kredit), lalu **New, Web Service**, pilih repositori proyek ini dan branch `main`.
2. Isi: **Language/Runtime: Docker**, **Instance Type: Free**, region terdekat.
3. Tambahkan **Environment Variables**:

| Key | Value |
|---|---|
| `DB_DSN` | DSN TiDB dari bagian 3 |
| `APP_SECRET` | rahasia acak minimal 32 karakter (boleh pakai nilai yang dibuat di bagian 4) |
| `APP_ENV` | `production` |
| `APP_ADDR` | `:10000` |

4. Klik **Create Web Service**. Tunggu build selesai, lalu buka URL `https://nama-layanan.onrender.com` dan login dengan akun dari bagian 4.

## 7. Hal yang perlu diketahui sebelum demo

- **Instans tidur.** Web service gratis di Render tidur setelah sekitar 15 menit tanpa trafik dan butuh sekitar satu menit untuk bangun. TiDB Starter juga bisa melambat saat pertama diakses. **Buka URL 2–3 menit sebelum presentasi** dan klik beberapa halaman agar "hangat".
- **Kuota gratis terbatas.** Jika kuota bulanan TiDB habis, koneksi baru bisa ditolak. Untuk demo dan uji pengguna kuota ini sangat cukup, tetapi hindari menjalankan uji beban.
- **Siapkan cadangan.** Tetap simpan cara menjalankan lokal (README) dan video demo, kalau-kalau internet di ruang presentasi bermasalah.
- **Keamanan.** Database sekarang berada di internet: pakai kata sandi kuat, jangan menaruh `DB_DSN` atau kata sandi di repositori, dan ganti kata sandi TiDB bila pernah tertulis di tempat umum.
- **Hapus `hash.go` di folder utama.** Berkas itu terlacak Git dan memuat kata sandi yang tertulis langsung. Jika repositori GitHub publik atau dibagikan ke dosen, hapus berkasnya dan **anggap kata sandi itu sudah bocor** (ganti di mana pun pernah dipakai):

```powershell
git rm hash.go
git commit -m "Hapus berkas hash.go yang memuat kata sandi"
git push
```

## 8. Jika tetap ingin PostgreSQL (Neon/Supabase)

Perlu perubahan kode berikut, jadi sebaiknya hanya dilakukan bila TiDB tidak bisa dipakai:

1. Ganti driver `go-sql-driver/mysql` dengan driver PostgreSQL (`pgx`), dan ubah DSN.
2. Ubah semua placeholder `?` menjadi `$1, $2, ...`.
3. Ganti `LastInsertId()` dengan `INSERT ... RETURNING id`.
4. Ganti `INSERT ... ON DUPLICATE KEY UPDATE` dengan `ON CONFLICT ... DO UPDATE`.
5. Ganti `GROUP_CONCAT`, `SUBSTRING_INDEX`, dan fungsi tanggal khas MySQL dengan padanan PostgreSQL (`string_agg`, `split_part`, dan seterusnya).
6. Tulis ulang `migrations/*.sql` (tipe, `AUTO_INCREMENT`, `ENGINE=InnoDB`, collation) dan pembuat migrasi di `cmd/migrate` (pembuatan database dan pemecahan statement).
7. Sesuaikan seluruh uji yang mengandung SQL.

Perkiraan: perubahan di hampir semua berkas repository, migrasi, dan tes. Dengan sisa waktu yang pendek, risiko lebih besar daripada manfaatnya.
