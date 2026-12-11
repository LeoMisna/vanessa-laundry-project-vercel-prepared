CREATE INDEX idx_pembayaran_tgl_metode ON pembayaran (tgl_bayar, metode);
CREATE INDEX idx_pengeluaran_tgl_kategori ON pengeluaran (tgl_pengeluaran, id_kategori);
CREATE INDEX idx_laundry_order_status_tgl ON laundry_order (status, tgl_masuk);
CREATE INDEX idx_laundry_order_tgl ON laundry_order (tgl_masuk);
CREATE INDEX idx_detail_order_order_layanan ON detail_order (id_order, id_layanan);
