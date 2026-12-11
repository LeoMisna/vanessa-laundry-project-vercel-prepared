# PROJECT CONTEXT — SISTEM INFORMASI VANESSA LAUNDRY

Sumber: `Kelompok 5_Tahap 3 Perancangan Sistem Usulan.pdf`, Kelompok 5, 21 November 2026. Ringkasan ini mengikuti isi dokumen; periksa PDF asli bila ada konflik.

## 1. Tujuan dan aktor
Aplikasi web sederhana dengan database relasional, pendekatan TPS + MIS. TPS mencatat order, status cucian, pembayaran, pengeluaran. MIS menyajikan laporan rutin untuk dua pemilik. Dua pemilik memiliki akun; tidak ada karyawan. Pelanggan dan pemasok/teknisi tidak mengoperasikan sistem. WhatsApp tidak diotomatisasi.

## 2. Masalah dan solusi
M1 pemasukan/pengeluaran/laba tidak dicatat → pencatatan transaksi dan laporan laba.
M2 data pelanggan tidak sistematis → master pelanggan.
M3 nota tidak standar/hilang → nota bernomor order unik.
M4 cucian tertukar → nomor order, label, pencarian, riwayat status.
M5 bahan/perlengkapan tidak dicatat → pengeluaran berkategori.
M6 keputusan servis/beli mesin tanpa data → master mesin dan laporan biaya servis vs harga beli.

## 3. Use case (13)
UC01 Login/logout; UC02 Kelola pelanggan; UC03 Kelola layanan dan harga; UC04 Kelola mesin; UC05 Input order; UC06 Cetak nota dan label; UC07 Cari order; UC08 Perbarui status cucian; UC09 Catat pembayaran; UC10 Catat pengeluaran; UC11 Lihat dasbor; UC12 Laporan harian/mingguan; UC13 Laporan bulanan, per layanan, pelanggan langganan, biaya mesin.

## 4. Alur order dan aturan status
Cari pelanggan via nama/telepon; pelanggan baru dapat didaftarkan cepat. Satu order dapat berisi beberapa layanan. Isi jumlah (kg/pcs/pasang), pilih Ambil/Antar, isi alamat bila Antar. Sistem hitung subtotal, total, estimasi. Nomor order format `VL-YYMMDD-NNN`; status awal Diterima.
Status: Diterima → Dicuci → Dijemur/Disetrika → Siap Diambil/Diantar → Selesai. Status hanya maju berurutan. Setiap perubahan menyimpan waktu dan pengguna. Pembatalan hanya melalui catatan oleh pemilik.
Estimasi = tanggal masuk + durasi layanan. Nilai awal reguler 3 hari, kilat 1 hari; dapat diubah. Harga reguler Rp4.000/kg adalah data lapangan. Harga lain dalam contoh laporan hanya contoh dan perlu divalidasi.

## 5. Entitas ERD (10)
### PENGGUNA
`id_pengguna INT PK`, `nama VARCHAR(60)`, `username VARCHAR(30) UNIQUE`, `password_hash VARCHAR(255)`, `peran VARCHAR(15)` (keterangan Pemilik).
### PELANGGAN
`id_pelanggan INT PK`, `nama VARCHAR(80)`, `no_telepon VARCHAR(16)`, `alamat TEXT`, `catatan VARCHAR(150)`, `tgl_daftar DATE`.
### LAYANAN
`id_layanan INT PK`, `nama_layanan VARCHAR(60)`, `kategori VARCHAR(30)` (Cuci Setrika/Cuci Kering/Satuan/Sepatu), `kecepatan VARCHAR(10)` (Reguler/Kilat), `satuan VARCHAR(10)` (kg/pcs/pasang), `harga_satuan DECIMAL(10,0)`, `durasi_hari INT`, `aktif BOOLEAN`.
### ORDER
`id_order INT PK`, `no_order VARCHAR(20) UNIQUE` (VL-YYMMDD-NNN), `id_pelanggan FK`, `id_pengguna FK` (penerima order), `tgl_masuk DATE`, `tgl_estimasi DATE`, `tgl_selesai DATE` (saat Selesai), `metode_serah VARCHAR(10)` (Ambil/Antar), `alamat_antar TEXT` (boleh kosong), `status VARCHAR(25)`, `total_tagihan DECIMAL(12,0)`.
### DETAIL_ORDER
`id_detail INT PK`, `id_order FK`, `id_layanan FK`, `jumlah DECIMAL(6,2)`, `harga_satuan DECIMAL(10,0)` (snapshot harga), `subtotal DECIMAL(12,0)` (jumlah × harga).
### RIWAYAT_STATUS
`id_riwayat INT PK`, `id_order FK`, `id_pengguna FK`, `status VARCHAR(25)`, `waktu DATETIME` (gunakan tipe waktu ekuivalen DBMS).
### PEMBAYARAN
`id_pembayaran INT PK`, `id_order FK`, `id_pengguna FK`, `tgl_bayar DATE`, `metode VARCHAR(10)` (Tunai/Transfer), `jumlah_bayar DECIMAL(12,0)`, `catatan VARCHAR(100)`.
### KATEGORI_PENGELUARAN
`id_kategori INT PK`, `nama_kategori VARCHAR(40)`. Kategori awal: Bahan, Perlengkapan, Cetak Nota, Servis Mesin, Pembelian Mesin, Transport, Lainnya.
### MESIN
`id_mesin INT PK`, `nama_mesin VARCHAR(50)`, `tgl_beli DATE`, `harga_beli DECIMAL(12,0)`, `status VARCHAR(15)` (Aktif/Rusak/Diganti).
### PENGELUARAN
`id_pengeluaran INT PK`, `id_kategori FK`, `id_mesin FK` (boleh kosong), `id_pengguna FK`, `tgl_pengeluaran DATE`, `deskripsi VARCHAR(120)`, `nominal DECIMAL(12,0)`.

## 6. Relasi
Pelanggan 1:N Order; Order 1:N Detail_Order; Layanan 1:N Detail_Order; Order 1:N Riwayat_Status; Order 1:N Pembayaran (0 bila belum bayar); Kategori_Pengeluaran 1:N Pengeluaran; Mesin 1:N Pengeluaran (opsional); Pengguna mencatat Order, Riwayat_Status, Pembayaran, Pengeluaran.

## 7. Aturan bisnis dan normalisasi
Rancangan menyatakan 3NF. Status bayar dan sisa tagihan dihitung, tidak disimpan. Harga layanan disalin ke DETAIL_ORDER agar order lama tidak berubah. Total tagihan = jumlah subtotal. Sisa = total tagihan - total pembayaran. Pemasukan dihitung dari tanggal bayar, bukan tanggal order. Pengeluaran kategori Servis Mesin wajib memilih mesin.

## 8. Antarmuka dan menu
Menu: Dasbor, Order Baru, Daftar Order, Pelanggan, Pengeluaran, Laporan, Master (Layanan, Mesin, Pengguna).
- Login: username, password.
- Dasbor: pemasukan hari ini, pengeluaran hari ini, order belum selesai, siap diambil, belum lunas, lima order terbaru, pintasan Order Baru.
- Order Baru: cari pelanggan, pelanggan baru, baris layanan, jumlah, harga, subtotal, tambah baris, Ambil/Antar, alamat bila antar, estimasi, total, Simpan dan Cetak Nota.
- Daftar Order: filter status/tanggal, No. Order, nama, layanan, tgl masuk, estimasi, status, status bayar, pencarian, Ubah Status, Bayar.
- Detail Order: pelanggan, rincian layanan, total, timeline status, riwayat pembayaran, sisa, Ubah Status, Catat Pembayaran, Cetak Ulang Nota.
- Pembayaran: tanggal, metode, jumlah default sisa, catatan.
- Pelanggan: daftar, cari, tambah/ubah, riwayat order.
- Pengeluaran: tanggal, kategori, mesin bila servis, deskripsi, nominal, daftar per periode.
- Laporan: jenis, periode, tampilkan, cetak/PDF.
- Master layanan/mesin: tabel dan form ubah harga/durasi/status aktif serta harga beli mesin.
Responsif untuk ponsel.

## 9. Nota dan label
Nota memuat logo/nama Vanessa Laundry, alamat Jl. Manggis Raya, Sekaran, Gn. Pati, Semarang, nomor telepon pemilik; No. Order, tanggal masuk, estimasi; nama, telepon, alamat bila antar; rincian layanan/jumlah/harga/subtotal; total, dibayar, sisa, status bayar; catatan dan ketentuan. Ketentuan cucian tidak diambil lebih dari 30 hari di dokumen masih perlu persetujuan pemilik. Label memuat No. Order dan nama pelanggan.

## 10. Laporan
1. Harian pemasukan/pengeluaran, metode tunai/transfer, selisih.
2. Cucian belum selesai/belum diambil, status, estimasi, status bayar, sisa.
3. Bulanan dan pendapatan per layanan, volume, kategori pengeluaran, laba bersih.
4. Pelanggan langganan: peringkat, jumlah order, total belanja, order terakhir.
5. Biaya servis vs harga mesin: jumlah servis, total servis, rasio terhadap harga beli, rekomendasi. Aturan awal: jika biaya servis >50% harga beli, tandai “Pertimbangkan beli baru”; selain itu “Layak diservis”. Ambang dapat diubah pemilik.

## 11. Hal yang belum ditentukan
Framework, bahasa, DBMS, ORM, hosting, library PDF/print, palet warna/HEX, font, logo digital, hak akses rinci dua pemilik, pembayaran melebihi tagihan, detail pembatalan, harga final layanan selain reguler Rp4.000/kg, persetujuan kebijakan nota 30 hari. Agent harus memeriksa repository atau bertanya; jangan mengarang. Contoh data laporan bukan data produksi.
