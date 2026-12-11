# MASTER GUIDE — SISTEM INFORMASI VANESSA LAUNDRY

## Identitas
Aplikasi web sederhana dengan database relasional, pendekatan TPS + MIS. TPS mencatat order, status cucian, pembayaran, pengeluaran. MIS menyajikan dasbor dan laporan rutin untuk dua pemilik.

## Sumber yang wajib dibaca
1. `AGENTS.md`
2. `.github/copilot-instructions.md`
3. `docs/PROJECT_CONTEXT.md`
4. PDF asli Tahap 3 bila tersedia di workspace.
5. README, manifest, konfigurasi, migration, schema, source code, dan test yang sudah ada.

## Urutan implementasi
1. Audit project.
2. Konfigurasi database dan migration.
3. Login dan akun dua pemilik.
4. Master pelanggan, layanan, mesin.
5. Order, detail order, nomor order, estimasi, nota, label.
6. Antrean, pencarian, status, riwayat status.
7. Pembayaran.
8. Pengeluaran.
9. Dasbor.
10. Laporan.
11. Review integrasi, keamanan, responsivitas, testing.

## Teknologi
Dokumen hanya menyebut aplikasi web dan database relasional. Tidak menentukan bahasa, framework, DBMS, ORM, atau library PDF. Pertahankan stack yang ada. Jika repository kosong, ajukan opsi dan tunggu persetujuan sebelum scaffold.

## Database
10 entitas konseptual: PENGGUNA, PELANGGAN, LAYANAN, ORDER, DETAIL_ORDER, RIWAYAT_STATUS, PEMBAYARAN, KATEGORI_PENGELUARAN, MESIN, PENGELUARAN. Nama fisik dapat disesuaikan aturan DBMS (misalnya `orders`), dengan mapping terdokumentasi.

## Batasan
- Pengguna: dua pemilik, masing-masing akun; tidak ada karyawan.
- Pelanggan aktor eksternal, tidak login.
- Tidak ada modul piutang atau stok bahan.
- Pembelian bahan/perlengkapan dicatat sebagai pengeluaran.
- WhatsApp tidak diotomatisasi.
- Jangan menambah portal pelanggan, payment gateway, payroll, inventory, atau integrasi lain tanpa persetujuan.

## UI
Menu: Dasbor, Order Baru, Daftar Order, Pelanggan, Pengeluaran, Laporan, Master (Layanan, Mesin, Pengguna). Responsif untuk laptop dan ponsel. Dokumen tidak menentukan palet HEX/font final. Pertahankan design system yang ada; bila belum ada, ajukan usulan terlebih dahulu. Jangan mengklaim warna sebagai ketentuan dokumen.

## Aturan agent
- Kerjakan hanya modul yang diminta.
- Periksa implementasi sebelum mengubah.
- Rencanakan file yang disentuh.
- Jangan menghapus data atau melakukan reset database.
- Gunakan migration untuk perubahan schema.
- Validasi input di server.
- Jalankan test/lint/build yang tersedia.
- Jangan mengubah file yang tidak terkait.
- Jika kebutuhan ambigu/konflik, tanyakan.
- Laporkan ringkasan, file berubah, migration, test, cara uji, dan hal yang perlu keputusan.
