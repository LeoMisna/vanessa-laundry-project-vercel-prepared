# Panduan dari Nol: Database TiDB Cloud Starter + Deploy Gratis di Render

Untuk proyek **Vanessa Laundry** (Go). Ditulis untuk yang belum pernah memakai TiDB. Tampilan menu di situs TiDB Cloud dan Render bisa sedikit berbeda dari yang tertulis di sini karena sering diperbarui; ikuti istilahnya, bukan letak persisnya.

Perkiraan waktu: 1 sampai 1,5 jam untuk pertama kali.

---

## 0. Gambaran besar

```
   Laptop kamu (sekali saja)                 Internet
 ┌─────────────────────────┐        ┌────────────────────────┐
 │ go run ./cmd/migrate    │ ─────► │  TiDB Cloud Starter    │ ◄───── dibaca/ditulis
 │ go run ./cmd/seed-admin │  TLS   │  (database MySQL-like) │        oleh aplikasi
 └─────────────────────────┘        └────────────────────────┘
                                               ▲
                                               │ TLS
                                    ┌──────────┴─────────────┐        ┌────────────┐
                                    │ Render (aplikasi Go     │ ◄───── │  Browser   │
                                    │ dalam Docker, HTTPS)    │        │ pemilik    │
                                    └────────────────────────┘        └────────────┘
```

Urutannya: **(1)** buat database di TiDB → **(2)** isi tabel dan akun dari laptop → **(3)** uji aplikasi di laptop yang terhubung ke TiDB → **(4)** deploy aplikasi ke Render.

### Istilah yang akan muncul

| Istilah                 | Artinya                                                                                                                                  |
| ----------------------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| **TiDB**                | Database yang protokol dan sintaksnya kompatibel dengan MySQL. Aplikasi Go kalian tetap memakai driver MySQL yang sama.                  |
| **TiDB Cloud Starter**  | Paket gratisnya, tanpa kartu kredit, dikelola di cloud. Di sebagian halaman disebut _cluster_, di halaman lain _instance_; artinya sama. |
| **DSN**                 | Satu baris teks berisi alamat, pengguna, dan kata sandi database. Aplikasi membacanya dari variabel `DB_DSN`.                            |
| **TLS**                 | Koneksi terenkripsi. TiDB Cloud Starter **mewajibkannya**; di DSN ditulis `tls=true`.                                                    |
| **Variabel lingkungan** | Pengaturan yang diberikan ke aplikasi dari luar kode (kata sandi tidak boleh ditulis di kode atau GitHub).                               |
| **Render**              | Layanan hosting; paket _Free_ menjalankan aplikasi dari GitHub tanpa kartu kredit.                                                       |
| **Docker/Dockerfile**   | Resep untuk membungkus aplikasi dan semua berkasnya (template, static, migrasi) agar jalan sama di mana pun.                             |

---

## 1. Yang perlu disiapkan

- Akun **GitHub** dan repositori proyek yang sudah di-push.
- **Go 1.24 atau lebih baru** dan **Git** terpasang di laptop (untuk migrasi dan uji lokal). Cek: `go version`.
- Browser dan koneksi internet.
- Tempat menyimpan catatan sementara (Notepad) untuk host, kata sandi, dan DSN. **Jangan** menyimpannya di dalam folder proyek.

---

## 2. Bersihkan repositori dulu (5 menit)

Aplikasi akan terhubung ke internet, jadi pastikan tidak ada rahasia di GitHub.

**2.1 Hapus `hash.go`.** Berkas di folder utama itu terlacak Git dan memuat kata sandi yang tertulis langsung. Hapus, dan anggap kata sandi itu sudah bocor (jangan dipakai lagi di mana pun).

```powershell
git rm hash.go
git commit -m "Hapus berkas hash.go yang memuat kata sandi"
```

**2.2 Pastikan `.env` tidak terlacak:**

```powershell
git ls-files .env
```

Bila perintah ini mengeluarkan teks `.env`, hentikan: kabari tim dan jalankan `git rm --cached .env`.

**2.3 Tambahkan `Dockerfile` dan `.dockerignore`** (dua berkas yang saya berikan) ke folder utama proyek, sejajar `go.mod`, lalu:

```powershell
git add Dockerfile .dockerignore
git commit -m "Tambah Dockerfile untuk deploy gratis"
git push
```

---

## 3. Buat database di TiDB Cloud Starter

**3.1 Daftar.** Buka situs TiDB Cloud, klik daftar (sign up), dan masuk dengan akun Google atau GitHub. Kartu kredit tidak diminta untuk Starter.

**3.2 Buat instance Starter.**

1. Di halaman **Clusters** / **My TiDB**, klik **Create Cluster** (atau **Create Instance**).
2. Pastikan jenisnya **Starter** (biasanya sudah terpilih).
3. Beri nama, misalnya `vanessa-laundry`.
4. Pilih **region** terdekat dengan Indonesia (biasanya Singapura). Catat region ini; nanti pilih region Render yang sama.
5. Klik **Create**. Pembuatannya sekitar setengah menit.

**3.3 Buka halaman koneksi.** Klik nama instance, lalu klik **Connect** di pojok kanan atas. Pada dialog:

- **Connection Type**: `Public`
- **Connect With**: `General` (atau `Go`)
- **Branch**: `main`

Bila ada pesan bahwa _public endpoint_ sedang diaktifkan, tunggu sampai selesai.

**3.4 Buat kata sandi.** Klik **Generate Password** (atau **Set Root Password**). Kata sandi hanya **tampil sekali**, jadi salin ke catatan. Bila tidak membuat kata sandi, kamu tidak bisa terhubung.

> **Penting:** DSN Go tidak mengubah karakter khusus pada kata sandi. Jika kata sandi hasil generate memuat salah satu dari `/ @ : ? # % &` atau spasi, klik **Generate Password** lagi sampai kata sandinya hanya berisi huruf dan angka (atau atur sendiri kata sandi huruf-angka minimal 16 karakter bila dialognya mengizinkan).

**3.5 Catat empat nilai dari dialog:**

| Nilai    | Contoh bentuk                                     | Dari mana                        |
| -------- | ------------------------------------------------- | -------------------------------- |
| Host     | `gateway01.ap-southeast-1.prod.aws.tidbcloud.com` | dialog Connect                   |
| Port     | `4000`                                            | dialog Connect                   |
| User     | `abc123xyz.root` (**ada awalan** sebelum `.root`) | dialog Connect                   |
| Database | `test`                                            | dialog Connect (database bawaan) |

---

## 4. Izinkan koneksi (langkah yang sering terlewat)

TiDB Cloud Starter hanya menerima koneksi dari alamat IP yang ada di daftar izin (_IP access list / firewall rules_). Tanpa langkah ini, koneksi akan **timeout**.

1. Di halaman instance, buka **Settings** → **Networking**.
2. Pastikan **Public Endpoint** dalam keadaan **Enable**.
3. Klik **Add IP Address** dan tambahkan:
   - **IP laptop kamu** (tombol seperti _Add Current IP_), untuk migrasi dan uji lokal.
   - **Akses dari mana saja** (_Allow access from anywhere_, yaitu `0.0.0.0/0`), untuk Render. Alamat IP keluar Render paket gratis tidak tetap, sehingga sulit didaftarkan satu per satu.
4. Simpan.

**Soal keamanan:** TiDB menandai opsi "dari mana saja" sebagai berisiko. Untuk tugas kuliah ini risikonya bisa diterima bila kamu memakai **kata sandi acak yang kuat** (koneksi sudah terenkripsi TLS) dan **menghapus aturan `0.0.0.0/0` serta mengganti kata sandi setelah penilaian selesai**. Jika di dasbor Render service kamu tersedia daftar _outbound IP_, kamu boleh memakai daftar itu sebagai ganti `0.0.0.0/0`.

---

## 5. Susun DSN

Rumus (satu baris, tanpa spasi):

```
USER:KATASANDI@tcp(HOST:4000)/test?parseTime=true&charset=utf8mb4&tls=true
```

Contoh bentuk (ganti dengan nilai milikmu):

```
abc123xyz.root:KataSandi1234567890@tcp(gateway01.ap-southeast-1.prod.aws.tidbcloud.com:4000)/test?parseTime=true&charset=utf8mb4&tls=true
```

| Bagian                 | Isi                                                        |
| ---------------------- | ---------------------------------------------------------- |
| `abc123xyz.root`       | User lengkap **beserta awalan**                            |
| `KataSandi1234567890`  | Kata sandi dari langkah 3.4                                |
| `gateway01...com:4000` | Host dan port                                              |
| `test`                 | Nama database                                              |
| `parseTime=true`       | **Wajib**: agar tanggal terbaca benar oleh aplikasi        |
| `tls=true`             | **Wajib**: TiDB Starter hanya menerima koneksi terenkripsi |

Simpan DSN di catatan pribadi. **Jangan** menaruhnya di repositori.

---

## 6. Buat tabel dan akun dari laptop (sekali saja)

Render paket gratis tidak menyediakan shell, jadi bagian ini dilakukan dari laptop. Buka **PowerShell** di folder proyek.

**6.1 Buat kunci rahasia aplikasi** (`APP_SECRET`, minimal 32 karakter; aplikasi menolak yang lebih pendek) dan atur DSN:

```powershell
$secretBytes = New-Object byte[] 48
[Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($secretBytes)
$env:APP_SECRET = [Convert]::ToBase64String($secretBytes)
$env:DB_DSN = "ISI_DSN_KAMU_DI_SINI"
$env:APP_SECRET        # tampilkan, lalu salin untuk dipakai di Render nanti
```

Variabel `$env:` hanya berlaku di jendela PowerShell ini. Jika jendela ditutup, ulangi dua baris `$env:` untuk DSN dan secret.

**6.2 Jalankan migrasi** (membuat semua tabel):

```powershell
go run ./cmd/migrate
```

Bila tidak ada pesan galat, migrasi berhasil. Jika ini pertama kali, Go akan mengunduh dependensi sehingga agak lama.

**6.3 Buat akun dua pemilik.** Kata sandi minimal **12 karakter**:

```powershell
$env:OWNER_1_NAME = "Nama Pemilik 1"
$env:OWNER_1_USERNAME = "pemilik1"
$env:OWNER_1_PASSWORD = "kata-sandi-acak-1"
$env:OWNER_2_NAME = "Nama Pemilik 2"
$env:OWNER_2_USERNAME = "pemilik2"
$env:OWNER_2_PASSWORD = "kata-sandi-acak-2"
go run ./cmd/seed-admin
```

**6.4 Periksa hasilnya di konsol TiDB.** Buka menu **SQL Editor** / **Data Explorer** pada instance kamu dan jalankan satu per satu:

```sql
SELECT VERSION();
SHOW TABLES;
SELECT id_pengguna, username, peran FROM pengguna;
```

Hasilnya harus menampilkan 11 tabel proyek (di antaranya `pengguna`, `pelanggan`, `layanan`, `mesin`, `laundry_order`, `detail_order`, `pembayaran`, `pengeluaran`, `order_sequences`) dan dua akun pemilik. Versi TiDB sebaiknya **8.5 atau lebih baru** (dukungan foreign key penuh).

---

## 7. Uji aplikasi di laptop yang terhubung ke TiDB

Ini langkah pengaman: bila ini jalan, sisa masalah hanyalah soal deploy.

```powershell
go run ./cmd/server
```

Buka `http://localhost:8080`, login dengan akun dari 6.3, buat satu order contoh, buka halaman laporan. Hentikan server dengan `Ctrl+C`.

Bila gagal di sini, lihat bagian 11 (pemecahan masalah) sebelum lanjut.

---

## 8. Deploy ke Render

**8.1 Daftar** di Render dengan akun GitHub (tanpa kartu kredit).

**8.2 Buat Web Service.**

1. Klik **New +** → **Web Service**.
2. Pilih **Build and deploy from a Git repository**, hubungkan GitHub, dan beri izin ke repositori proyek.
3. Pilih repositori dan klik **Connect**.

**8.3 Isi pengaturan:**

| Kolom            | Nilai                                         |
| ---------------- | --------------------------------------------- |
| Name             | `vanessa-laundry` (menjadi bagian alamat URL) |
| Region           | Singapore (samakan dengan region TiDB)        |
| Branch           | `main`                                        |
| Language/Runtime | **Docker** (terdeteksi dari `Dockerfile`)     |
| Instance Type    | **Free**                                      |

**8.4 Tambahkan Environment Variables** (klik _Add Environment Variable_):

| Key              | Value                                 |
| ---------------- | ------------------------------------- |
| `DB_DSN`         | DSN dari bagian 5                     |
| `APP_SECRET`     | secret dari 6.1 (minimal 32 karakter) |
| `APP_ENV`        | `production`                          |
| `APP_ADDR`       | `:10000`                              |
| `BUSINESS_PHONE` | (opsional) nomor telepon untuk nota   |

Mengapa `APP_ADDR=:10000`: Render mengirim lalu-lintas ke port 10000 secara bawaan, dan aplikasi harus mendengarkan di port itu. `APP_ENV=production` membuat cookie sesi bertanda _Secure_, yang aman karena Render menyajikan HTTPS.

**8.5 Klik Create Web Service.** Render akan membangun image Docker (beberapa menit). Pantau tab **Logs**. Deploy berhasil ketika status berubah menjadi **Live**.

**8.6 Buka URL** `https://vanessa-laundry.onrender.com` (sesuai nama yang kamu pilih) dan login.

**8.7 Deploy ulang otomatis.** Setiap `git push` ke branch `main` akan memicu deploy baru. Mengubah variabel lingkungan juga memicu deploy ulang.

---

## 9. Cek setelah deploy

- [ ] Halaman login terbuka lewat `https://...onrender.com`
- [ ] Login dengan akun pemilik berhasil
- [ ] Membuat order, mencetak nota, mengubah status berjalan
- [ ] Mencatat pembayaran dan pengeluaran berhasil
- [ ] Halaman laporan tampil
- [ ] Setelah logout, membuka halaman internal diarahkan ke login

---

## 10. Hal yang harus dipahami tentang paket gratis

| Hal                                                                         | Dampak                                            | Yang harus dilakukan                                                   |
| --------------------------------------------------------------------------- | ------------------------------------------------- | ---------------------------------------------------------------------- |
| Render gratis **tidur** setelah sekitar 15 menit tanpa trafik               | Permintaan pertama bisa lambat sekitar satu menit | Buka URL **2–3 menit sebelum presentasi** dan klik beberapa halaman    |
| TiDB Starter punya **kuota bulanan** dan bisa melambat saat pertama diakses | Bila kuota habis, koneksi baru bisa ditolak       | Cukup untuk demo dan uji pengguna; jangan uji beban                    |
| Kebijakan gratis bisa berubah                                               | Layanan bisa berubah syarat                       | Cek halaman harga TiDB Cloud dan Render sebelum hari presentasi        |
| Internet di ruang presentasi                                                | Demo daring bisa gagal                            | Siapkan **video demo** dan cara menjalankan **lokal** sebagai cadangan |
| Data demo                                                                   | Data di TiDB tetap ada walau aplikasi tidur       | Isi data contoh (nama disamarkan) lewat aplikasi sebelum demo          |

---

## 11. Pemecahan masalah

| Gejala                                                        | Penyebab paling mungkin                                              | Solusi                                                                          |
| ------------------------------------------------------------- | -------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| `Error 1045: Access denied`                                   | User tanpa awalan, atau kata sandi salah                             | Pakai user lengkap `awalan.root`; generate ulang kata sandi lalu perbarui DSN   |
| `dial tcp ...: i/o timeout`                                   | IP belum diizinkan atau Public Endpoint belum aktif                  | Ulangi bagian 4 (tambahkan IP laptop dan `0.0.0.0/0`)                           |
| `invalid DSN: missing the slash separating the database name` | Kata sandi memuat karakter khusus                                    | Generate ulang sampai hanya huruf dan angka                                     |
| `x509: certificate ... unknown authority`                     | Sertifikat TLS tidak dikenali                                        | Pastikan `tls=true`; bila tetap gagal, kabari saya (perlu sertifikat CA khusus) |
| `APP_SECRET wajib diisi dengan minimal 32 karakter`           | Secret kosong atau pendek                                            | Isi `APP_SECRET` (6.1 menghasilkan 64 karakter)                                 |
| Migrasi gagal di foreign key                                  | Versi TiDB lama                                                      | Cek `SELECT VERSION();`; kabari saya bila kurang dari 8.5                       |
| Render: `No open ports detected`                              | Aplikasi tidak mendengarkan di 10000                                 | Isi `APP_ADDR=:10000`                                                           |
| Render: build gagal di `go mod download`                      | `go.sum` tidak ikut di-push                                          | Pastikan `go.mod` dan `go.sum` ada di repositori                                |
| Render: service langsung berhenti (`exited`)                  | Variabel wajib kosong atau DSN salah                                 | Baca baris terakhir di tab **Logs**; perbaiki variabel                          |
| Login gagal di Render, berhasil di laptop                     | Akun dibuat di database lain, atau DSN Render beda dengan DSN laptop | Samakan DSN; ulangi 6.3 pada database yang sama                                 |
| Halaman lama sekali terbuka lalu normal                       | Instans bangun dari tidur                                            | Wajar; hangatkan sebelum presentasi                                             |

Saat meminta bantuan, **jangan tempel DSN atau kata sandi**; sensor bagian kata sandinya.

---

## 12. Setelah penilaian selesai

1. Hapus aturan `0.0.0.0/0` di **Settings → Networking** TiDB Cloud.
2. Ganti kata sandi database (Generate Password lagi).
3. Hapus atau jeda Web Service di Render bila tidak dipakai.

---

## 13. Ringkasan cepat (contekan)

| Apa                    | Nilai                                                                        |
| ---------------------- | ---------------------------------------------------------------------------- |
| Database               | TiDB Cloud Starter, database `test`, port `4000`, `tls=true`                 |
| `DB_DSN`               | `USER.root:PASS@tcp(HOST:4000)/test?parseTime=true&charset=utf8mb4&tls=true` |
| Dijalankan dari laptop | `go run ./cmd/migrate`, lalu `go run ./cmd/seed-admin`                       |
| Env di Render          | `DB_DSN`, `APP_SECRET`, `APP_ENV=production`, `APP_ADDR=:10000`              |
| Uji lokal              | `go run ./cmd/server` → `http://localhost:8080`                              |
