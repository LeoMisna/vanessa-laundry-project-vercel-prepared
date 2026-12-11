package repository

import (
	"context"
	"database/sql"
	"fmt"
)

type PaymentInput struct {
	OrderID int64
	UserID  int64
	Date    string
	Method  string
	Amount  int64
	Note    string
}

func (r *Orders) RecordPayment(ctx context.Context, input PaymentInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("mulai transaksi pembayaran: %w", err)
	}
	defer tx.Rollback()

	var total int64
	if err := tx.QueryRowContext(ctx, `SELECT total_tagihan FROM laundry_order
		WHERE id_order = ? FOR UPDATE`, input.OrderID).Scan(&total); err != nil {
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		return fmt.Errorf("ambil total tagihan: %w", err)
	}
	var paid int64
	if err := tx.QueryRowContext(ctx, `SELECT COALESCE(SUM(jumlah_bayar), 0)
		FROM pembayaran WHERE id_order = ?`, input.OrderID).Scan(&paid); err != nil {
		return fmt.Errorf("hitung pembayaran sebelumnya: %w", err)
	}
	if input.Amount <= 0 || paid > total || input.Amount > total-paid {
		return ErrPaymentExceedsBalance
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO pembayaran
		(id_order, id_pengguna, tgl_bayar, metode, jumlah_bayar, catatan)
		VALUES (?, ?, ?, ?, ?, ?)`, input.OrderID, input.UserID, input.Date,
		input.Method, input.Amount, nullable(input.Note)); err != nil {
		return fmt.Errorf("simpan pembayaran: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("simpan transaksi pembayaran: %w", err)
	}
	return nil
}
