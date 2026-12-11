Migration awal proyek: `001_schema.sql`. Jangan mengubah file ini setelah digunakan bersama; tambahkan migration bernomor berikutnya untuk perubahan skema baru.

Jalankan migration dari root repository menggunakan `go run ./cmd/migrate` setelah `DB_DSN` dikonfigurasi. Runner membuat database dari nama pada DSN bila belum ada, mencatat file yang telah diterapkan pada tabel internal `schema_migrations`, dan menjalankan file SQL secara berurutan.

`002_order_number_sequence.sql` menambahkan tabel pendukung nomor order dan mengisi sequence dari nomor order yang sudah ada. Tabel ini merupakan mekanisme teknis, bukan entitas bisnis tambahan.

`003_reporting_indexes.sql` menambahkan indeks untuk filter transaksi dan agregasi laporan. Migration ini tidak mengubah atau menghapus data.
