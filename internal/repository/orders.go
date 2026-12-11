package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/caesar-john/vanessa-laundry-project/internal/helper"
	"github.com/caesar-john/vanessa-laundry-project/internal/model"
)

type Orders struct {
	db *sql.DB
}

type SelectedItem struct {
	ServiceID          int64
	QuantityHundredths int64
}

type CreateOrderInput struct {
	CustomerID   int64
	NewCustomer  *model.Customer
	UserID       int64
	Delivery     string
	DeliveryAddr string
	Note         string
	Items        []SelectedItem
}

func NewOrders(db *sql.DB) *Orders { return &Orders{db: db} }

func (r *Orders) List(ctx context.Context, search, status, from, to string) ([]model.Order, error) {
	return r.orderList(ctx, 0, search, status, from, to)
}

func (r *Orders) orderList(ctx context.Context, customerID int64, search, status, from, to string) ([]model.Order, error) {
	query := `SELECT o.id_order, o.no_order, o.id_pelanggan, p.nama, p.no_telepon, COALESCE(p.alamat, ''),
		u.nama, o.tgl_masuk, o.tgl_estimasi, o.tgl_selesai, o.metode_serah, COALESCE(o.alamat_antar, ''),
		o.status, COALESCE(o.catatan, ''), o.total_tagihan,
		COALESCE((SELECT SUM(b.jumlah_bayar) FROM pembayaran b WHERE b.id_order = o.id_order), 0),
		COALESCE((SELECT GROUP_CONCAT(DISTINCT l.nama_layanan ORDER BY l.nama_layanan SEPARATOR ', ')
			FROM detail_order d JOIN layanan l ON l.id_layanan = d.id_layanan
			WHERE d.id_order = o.id_order), '')
		FROM laundry_order o
		JOIN pelanggan p ON p.id_pelanggan = o.id_pelanggan
		JOIN pengguna u ON u.id_pengguna = o.id_pengguna
		WHERE (? = 0 OR o.id_pelanggan = ?)
		AND (? = '' OR o.no_order LIKE ? OR p.nama LIKE ?)
		AND (? = '' OR o.status = ?)
		AND (? = '' OR o.tgl_masuk >= ?)
		AND (? = '' OR o.tgl_masuk <= ?)
		ORDER BY o.tgl_masuk DESC, o.id_order DESC`
	rows, err := r.db.QueryContext(ctx, query, customerID, customerID,
		search, "%"+search+"%", "%"+search+"%", status, status, from, from, to, to)
	if err != nil {
		return nil, fmt.Errorf("ambil daftar order: %w", err)
	}
	defer rows.Close()
	var result []model.Order
	for rows.Next() {
		var item model.Order
		var finished sql.NullTime
		var services string
		if err := rows.Scan(&item.ID, &item.Number, &item.CustomerID, &item.CustomerName, &item.CustomerPhone,
			&item.CustomerAddr, &item.CreatedBy, &item.CreatedAt, &item.EstimatedAt, &finished, &item.Delivery,
			&item.DeliveryAddr, &item.Status, &item.Note, &item.Total, &item.Paid, &services); err != nil {
			return nil, fmt.Errorf("baca daftar order: %w", err)
		}
		if finished.Valid {
			item.FinishedAt = &finished.Time
		}
		if services != "" {
			item.Items = []model.OrderItem{{ServiceName: services}}
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Orders) Detail(ctx context.Context, id int64) (model.Order, error) {
	var item model.Order
	var finished sql.NullTime
	err := r.db.QueryRowContext(ctx, `SELECT o.id_order, o.no_order, o.id_pelanggan, p.nama, p.no_telepon,
		COALESCE(p.alamat, ''), u.nama, o.tgl_masuk, o.tgl_estimasi, o.tgl_selesai, o.metode_serah,
		COALESCE(o.alamat_antar, ''), o.status, COALESCE(o.catatan, ''), o.total_tagihan,
		COALESCE((SELECT SUM(b.jumlah_bayar) FROM pembayaran b WHERE b.id_order = o.id_order), 0)
		FROM laundry_order o
		JOIN pelanggan p ON p.id_pelanggan = o.id_pelanggan
		JOIN pengguna u ON u.id_pengguna = o.id_pengguna
		WHERE o.id_order = ?`, id).Scan(&item.ID, &item.Number, &item.CustomerID, &item.CustomerName,
		&item.CustomerPhone, &item.CustomerAddr, &item.CreatedBy, &item.CreatedAt, &item.EstimatedAt,
		&finished, &item.Delivery, &item.DeliveryAddr, &item.Status, &item.Note, &item.Total, &item.Paid)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Order{}, ErrNotFound
		}
		return model.Order{}, err
	}
	if finished.Valid {
		item.FinishedAt = &finished.Time
	}
	rows, err := r.db.QueryContext(ctx, `SELECT l.nama_layanan, l.satuan, d.jumlah, d.harga_satuan, d.subtotal
		FROM detail_order d JOIN layanan l ON l.id_layanan = d.id_layanan
		WHERE d.id_order = ? ORDER BY d.id_detail`, id)
	if err != nil {
		return model.Order{}, fmt.Errorf("ambil rincian order: %w", err)
	}
	for rows.Next() {
		var detail model.OrderItem
		if err := rows.Scan(&detail.ServiceName, &detail.Unit, &detail.Quantity, &detail.Price, &detail.Subtotal); err != nil {
			rows.Close()
			return model.Order{}, fmt.Errorf("baca rincian order: %w", err)
		}
		item.Items = append(item.Items, detail)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return model.Order{}, err
	}
	rows.Close()
	payments, err := r.db.QueryContext(ctx, `SELECT b.tgl_bayar, b.metode, b.jumlah_bayar,
		COALESCE(b.catatan, ''), u.nama FROM pembayaran b
		JOIN pengguna u ON u.id_pengguna = b.id_pengguna
		WHERE b.id_order = ? ORDER BY b.tgl_bayar, b.id_pembayaran`, id)
	if err != nil {
		return model.Order{}, fmt.Errorf("ambil riwayat pembayaran: %w", err)
	}
	for payments.Next() {
		var payment model.Payment
		if err := payments.Scan(&payment.PaidAt, &payment.Method, &payment.Amount,
			&payment.Note, &payment.Recorder); err != nil {
			payments.Close()
			return model.Order{}, fmt.Errorf("baca riwayat pembayaran: %w", err)
		}
		item.Payments = append(item.Payments, payment)
	}
	if err := payments.Err(); err != nil {
		payments.Close()
		return model.Order{}, err
	}
	payments.Close()
	history, err := r.db.QueryContext(ctx, `SELECT h.status, h.waktu, u.nama
		FROM riwayat_status h JOIN pengguna u ON u.id_pengguna = h.id_pengguna
		WHERE h.id_order = ? ORDER BY h.id_riwayat`, id)
	if err != nil {
		return model.Order{}, fmt.Errorf("ambil riwayat status: %w", err)
	}
	defer history.Close()
	for history.Next() {
		var event model.StatusEvent
		if err := history.Scan(&event.Status, &event.At, &event.User); err != nil {
			return model.Order{}, fmt.Errorf("baca riwayat status: %w", err)
		}
		item.History = append(item.History, event)
	}
	return item, history.Err()
}

func (r *Orders) Create(ctx context.Context, input CreateOrderInput) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("mulai transaksi order: %w", err)
	}
	defer tx.Rollback()

	customerID := input.CustomerID
	if input.NewCustomer != nil {
		result, err := tx.ExecContext(ctx, `INSERT INTO pelanggan(nama, no_telepon, alamat, catatan, tgl_daftar)
			VALUES (?, ?, ?, ?, ?)`, input.NewCustomer.Name, input.NewCustomer.Phone,
			input.NewCustomer.Address, input.NewCustomer.Note,
			helper.BusinessDate(time.Now()).Format("2006-01-02"))
		if err != nil {
			return 0, fmt.Errorf("buat pelanggan baru: %w", err)
		}
		customerID, err = result.LastInsertId()
		if err != nil {
			return 0, fmt.Errorf("baca id pelanggan baru: %w", err)
		}
	}

	today := helper.BusinessDate(time.Now())
	maxDuration := 0
	var total int64
	type preparedItem struct {
		serviceID int64
		quantity  float64
		price     int64
		subtotal  int64
		duration  int
	}
	prepared := make([]preparedItem, 0, len(input.Items))
	selectedItems := append([]SelectedItem(nil), input.Items...)
	sort.Slice(selectedItems, func(i, j int) bool {
		return selectedItems[i].ServiceID < selectedItems[j].ServiceID
	})
	for _, selected := range selectedItems {
		var price int64
		var duration int
		var active bool
		err := tx.QueryRowContext(ctx, `SELECT harga_satuan, durasi_hari, aktif FROM layanan
			WHERE id_layanan = ? FOR UPDATE`, selected.ServiceID).Scan(&price, &duration, &active)
		if err != nil {
			return 0, fmt.Errorf("layanan %d tidak ditemukan: %w", selected.ServiceID, err)
		}
		if !active {
			return 0, fmt.Errorf("%w: %d", ErrInactiveService, selected.ServiceID)
		}
		subtotal, err := helper.CalculateSubtotal(selected.QuantityHundredths, price)
		if err != nil {
			return 0, fmt.Errorf("%w: subtotal layanan %d tidak valid: %v", ErrInvalidOrder, selected.ServiceID, err)
		}
		if total > helper.MaxOrderAmount-subtotal {
			return 0, fmt.Errorf("%w: total order melebihi batas tagihan", ErrInvalidOrder)
		}
		total += subtotal
		if duration > maxDuration {
			maxDuration = duration
		}
		prepared = append(prepared, preparedItem{
			selected.ServiceID, float64(selected.QuantityHundredths) / 100, price, subtotal, duration,
		})
	}
	estimated := helper.AddServiceDays(today, maxDuration)

	dateKey := today.Format("060102")
	var sequence int
	_, err = tx.ExecContext(ctx, `INSERT INTO order_sequences(order_date, last_sequence)
		VALUES (?, 1)
		ON DUPLICATE KEY UPDATE last_sequence = last_sequence + 1`,
		today.Format("2006-01-02"))
	if err != nil {
		return 0, fmt.Errorf("buat nomor urut order: %w", err)
	}
	if err := tx.QueryRowContext(ctx, `SELECT last_sequence FROM order_sequences
		WHERE order_date = ? FOR UPDATE`, today.Format("2006-01-02")).Scan(&sequence); err != nil {
		return 0, fmt.Errorf("ambil nomor urut order: %w", err)
	}
	if sequence > 999 {
		return 0, ErrOrderNumberExhausted
	}
	number := fmt.Sprintf("VL-%s-%03d", dateKey, sequence)
	result, err := tx.ExecContext(ctx, `INSERT INTO laundry_order
		(no_order, id_pelanggan, id_pengguna, tgl_masuk, tgl_estimasi, metode_serah, alamat_antar, status, total_tagihan, catatan)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'Diterima', ?, ?)`,
		number, customerID, input.UserID, today.Format("2006-01-02"), estimated.Format("2006-01-02"),
		input.Delivery, nullable(input.DeliveryAddr), total, input.Note)
	if err != nil {
		return 0, fmt.Errorf("simpan order: %w", err)
	}
	orderID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("baca id order: %w", err)
	}
	for _, detail := range prepared {
		if _, err := tx.ExecContext(ctx, `INSERT INTO detail_order
			(id_order, id_layanan, jumlah, harga_satuan, subtotal) VALUES (?, ?, ?, ?, ?)`,
			orderID, detail.serviceID, detail.quantity, detail.price, detail.subtotal); err != nil {
			return 0, fmt.Errorf("simpan detail order: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO riwayat_status(id_order, id_pengguna, status, waktu)
		VALUES (?, ?, 'Diterima', ?)`, orderID, input.UserID, helper.BusinessTimestamp(time.Now())); err != nil {
		return 0, fmt.Errorf("simpan status awal order: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("simpan transaksi order: %w", err)
	}
	return orderID, nil
}

func (r *Orders) AdvanceStatus(ctx context.Context, id, userID int64, next string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("mulai transaksi status: %w", err)
	}
	defer tx.Rollback()
	var current string
	if err := tx.QueryRowContext(ctx, "SELECT status FROM laundry_order WHERE id_order = ? FOR UPDATE", id).Scan(&current); err != nil {
		return err
	}
	expected, err := helper.NextOrderStatus(current)
	if err != nil || expected != next {
		return fmt.Errorf("%w: %s → %s", ErrInvalidTransition, current, next)
	}
	if next == "Selesai" {
		finished := helper.BusinessDate(time.Now()).Format("2006-01-02")
		_, err = tx.ExecContext(ctx, `UPDATE laundry_order SET status = ?, tgl_selesai = ? WHERE id_order = ?`, next, finished, id)
	} else {
		_, err = tx.ExecContext(ctx, `UPDATE laundry_order SET status = ? WHERE id_order = ?`, next, id)
	}
	if err != nil {
		return fmt.Errorf("perbarui status order: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO riwayat_status(id_order, id_pengguna, status, waktu)
		VALUES (?, ?, ?, ?)`, id, userID, next, helper.BusinessTimestamp(time.Now())); err != nil {
		return fmt.Errorf("simpan riwayat status: %w", err)
	}
	return tx.Commit()
}

func nullable(value string) any {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}
