package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/caesar-john/vanessa-laundry-project/internal/helper"
	"github.com/caesar-john/vanessa-laundry-project/internal/model"
)

type Insights struct {
	db *sql.DB
}

func NewInsights(db *sql.DB) *Insights { return &Insights{db: db} }

func (r *Insights) Dashboard(ctx context.Context, today string) (model.Dashboard, error) {
	var result model.Dashboard
	err := r.db.QueryRowContext(ctx, `SELECT
		COALESCE((SELECT SUM(jumlah_bayar) FROM pembayaran WHERE tgl_bayar = ?), 0),
		COALESCE((SELECT SUM(nominal) FROM pengeluaran WHERE tgl_pengeluaran = ?), 0),
		(SELECT COUNT(*) FROM laundry_order WHERE status <> 'Selesai'),
		(SELECT COUNT(*) FROM laundry_order WHERE status = 'Siap Diambil/Diantar'),
		(SELECT COUNT(*) FROM laundry_order o WHERE o.total_tagihan >
			COALESCE((SELECT SUM(p.jumlah_bayar) FROM pembayaran p WHERE p.id_order = o.id_order), 0))`,
		today, today).Scan(&result.IncomeToday, &result.ExpensesToday,
		&result.Unfinished, &result.Ready, &result.Unpaid)
	if err != nil {
		return model.Dashboard{}, fmt.Errorf("hitung ringkasan dasbor: %w", err)
	}

	rows, err := r.db.QueryContext(ctx, `SELECT o.id_order, o.no_order, o.id_pelanggan, p.nama,
		p.no_telepon, COALESCE(p.alamat, ''), u.nama, o.tgl_masuk, o.tgl_estimasi,
		o.tgl_selesai, o.metode_serah, COALESCE(o.alamat_antar, ''), o.status,
		COALESCE(o.catatan, ''), o.total_tagihan,
		COALESCE((SELECT SUM(b.jumlah_bayar) FROM pembayaran b WHERE b.id_order = o.id_order), 0),
		COALESCE((SELECT GROUP_CONCAT(DISTINCT l.nama_layanan ORDER BY l.nama_layanan SEPARATOR ', ')
			FROM detail_order d JOIN layanan l ON l.id_layanan = d.id_layanan
			WHERE d.id_order = o.id_order), '')
		FROM laundry_order o
		JOIN pelanggan p ON p.id_pelanggan = o.id_pelanggan
		JOIN pengguna u ON u.id_pengguna = o.id_pengguna
		ORDER BY o.tgl_masuk DESC, o.id_order DESC LIMIT 5`)
	if err != nil {
		return model.Dashboard{}, fmt.Errorf("ambil order terbaru dasbor: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item model.Order
		var finished sql.NullTime
		var services string
		if err := rows.Scan(&item.ID, &item.Number, &item.CustomerID, &item.CustomerName,
			&item.CustomerPhone, &item.CustomerAddr, &item.CreatedBy, &item.CreatedAt,
			&item.EstimatedAt, &finished, &item.Delivery, &item.DeliveryAddr, &item.Status,
			&item.Note, &item.Total, &item.Paid, &services); err != nil {
			return model.Dashboard{}, fmt.Errorf("baca order terbaru dasbor: %w", err)
		}
		if finished.Valid {
			item.FinishedAt = &finished.Time
		}
		if services != "" {
			item.Items = []model.OrderItem{{ServiceName: services}}
		}
		result.RecentOrders = append(result.RecentOrders, item)
	}
	if err := rows.Err(); err != nil {
		return model.Dashboard{}, fmt.Errorf("baca order terbaru dasbor: %w", err)
	}
	return result, nil
}

func (r *Insights) Reports(ctx context.Context, from, to string, machineThreshold int64) (model.Reports, error) {
	result := model.Reports{From: from, To: to, MachineThreshold: machineThreshold}
	if err := r.reportSummary(ctx, from, to, &result); err != nil {
		return model.Reports{}, err
	}
	if err := r.reportPayments(ctx, from, to, &result); err != nil {
		return model.Reports{}, err
	}
	if err := r.reportExpenses(ctx, from, to, &result); err != nil {
		return model.Reports{}, err
	}
	if err := r.reportServices(ctx, from, to, &result); err != nil {
		return model.Reports{}, err
	}
	if err := r.reportOutstanding(ctx, to, &result); err != nil {
		return model.Reports{}, err
	}
	if err := r.reportCustomers(ctx, from, to, &result); err != nil {
		return model.Reports{}, err
	}
	if err := r.reportMachines(ctx, from, to, machineThreshold, &result); err != nil {
		return model.Reports{}, err
	}
	return result, nil
}

func (r *Insights) reportSummary(ctx context.Context, from, to string, result *model.Reports) error {
	err := r.db.QueryRowContext(ctx, `SELECT
		COALESCE(SUM(jumlah_bayar), 0),
		COALESCE(SUM(CASE WHEN metode = 'Tunai' THEN jumlah_bayar ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN metode = 'Transfer' THEN jumlah_bayar ELSE 0 END), 0)
		FROM pembayaran WHERE tgl_bayar BETWEEN ? AND ?`, from, to).Scan(
		&result.Summary.Income, &result.Summary.CashIncome, &result.Summary.TransferIncome)
	if err != nil {
		return fmt.Errorf("hitung pemasukan laporan: %w", err)
	}
	if err := r.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(nominal), 0)
		FROM pengeluaran WHERE tgl_pengeluaran BETWEEN ? AND ?`, from, to).
		Scan(&result.Summary.Expenses); err != nil {
		return fmt.Errorf("hitung pengeluaran laporan: %w", err)
	}
	result.Summary.Net = result.Summary.Income - result.Summary.Expenses
	return nil
}

func (r *Insights) reportPayments(ctx context.Context, from, to string, result *model.Reports) error {
	rows, err := r.db.QueryContext(ctx, `SELECT b.tgl_bayar, o.no_order, p.nama, b.metode, b.jumlah_bayar
		FROM pembayaran b JOIN laundry_order o ON o.id_order = b.id_order
		JOIN pelanggan p ON p.id_pelanggan = o.id_pelanggan
		WHERE b.tgl_bayar BETWEEN ? AND ?
		ORDER BY b.tgl_bayar DESC, b.id_pembayaran DESC`, from, to)
	if err != nil {
		return fmt.Errorf("ambil rincian pemasukan laporan: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item model.PaymentReport
		if err := rows.Scan(&item.Date, &item.OrderNumber, &item.CustomerName, &item.Method, &item.Amount); err != nil {
			return fmt.Errorf("baca rincian pemasukan laporan: %w", err)
		}
		result.Payments = append(result.Payments, item)
	}
	return rows.Err()
}

func (r *Insights) reportExpenses(ctx context.Context, from, to string, result *model.Reports) error {
	rows, err := r.db.QueryContext(ctx, `SELECT k.nama_kategori, COUNT(*), SUM(e.nominal)
		FROM pengeluaran e JOIN kategori_pengeluaran k ON k.id_kategori = e.id_kategori
		WHERE e.tgl_pengeluaran BETWEEN ? AND ?
		GROUP BY k.id_kategori, k.nama_kategori ORDER BY SUM(e.nominal) DESC, k.nama_kategori`, from, to)
	if err != nil {
		return fmt.Errorf("ambil ringkasan kategori pengeluaran: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item model.ExpenseCategoryReport
		if err := rows.Scan(&item.Category, &item.Count, &item.Total); err != nil {
			return fmt.Errorf("baca ringkasan kategori pengeluaran: %w", err)
		}
		result.ExpenseCategories = append(result.ExpenseCategories, item)
	}
	return rows.Err()
}

func (r *Insights) reportServices(ctx context.Context, from, to string, result *model.Reports) error {
	rows, err := r.db.QueryContext(ctx, `SELECT l.nama_layanan, l.satuan,
		COALESCE(SUM(d.jumlah), 0), COALESCE(SUM(d.subtotal), 0)
		FROM detail_order d JOIN layanan l ON l.id_layanan = d.id_layanan
		JOIN laundry_order o ON o.id_order = d.id_order
		WHERE o.tgl_masuk BETWEEN ? AND ?
		GROUP BY l.id_layanan, l.nama_layanan, l.satuan
		ORDER BY SUM(d.subtotal) DESC, l.nama_layanan`, from, to)
	if err != nil {
		return fmt.Errorf("ambil pendapatan per layanan: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item model.ServiceReport
		if err := rows.Scan(&item.Name, &item.Unit, &item.Quantity, &item.Revenue); err != nil {
			return fmt.Errorf("baca pendapatan per layanan: %w", err)
		}
		result.Services = append(result.Services, item)
	}
	return rows.Err()
}

func (r *Insights) reportOutstanding(ctx context.Context, through string, result *model.Reports) error {
	rows, err := r.db.QueryContext(ctx, `SELECT o.id_order, o.no_order, o.id_pelanggan, p.nama,
		p.no_telepon, COALESCE(p.alamat, ''), u.nama, o.tgl_masuk, o.tgl_estimasi,
		o.tgl_selesai, o.metode_serah, COALESCE(o.alamat_antar, ''), o.status,
		COALESCE(o.catatan, ''), o.total_tagihan,
		COALESCE((SELECT SUM(b.jumlah_bayar) FROM pembayaran b WHERE b.id_order = o.id_order), 0),
		COALESCE((SELECT GROUP_CONCAT(DISTINCT l.nama_layanan ORDER BY l.nama_layanan SEPARATOR ', ')
			FROM detail_order d JOIN layanan l ON l.id_layanan = d.id_layanan
			WHERE d.id_order = o.id_order), '')
		FROM laundry_order o
		JOIN pelanggan p ON p.id_pelanggan = o.id_pelanggan
		JOIN pengguna u ON u.id_pengguna = o.id_pengguna
		WHERE o.status <> 'Selesai' AND o.tgl_masuk <= ?
		ORDER BY o.tgl_estimasi, o.id_order`, through)
	if err != nil {
		return fmt.Errorf("ambil cucian belum selesai: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item model.OutstandingReport
		var finished sql.NullTime
		if err := rows.Scan(&item.ID, &item.Number, &item.CustomerID, &item.CustomerName,
			&item.CustomerPhone, &item.CustomerAddr, &item.CreatedBy, &item.CreatedAt,
			&item.EstimatedAt, &finished, &item.Delivery, &item.DeliveryAddr, &item.Status,
			&item.Note, &item.Total, &item.Paid, &item.Services); err != nil {
			return fmt.Errorf("baca cucian belum selesai: %w", err)
		}
		if finished.Valid {
			item.FinishedAt = &finished.Time
		}
		result.Outstanding = append(result.Outstanding, item)
	}
	return rows.Err()
}

func (r *Insights) reportCustomers(ctx context.Context, from, to string, result *model.Reports) error {
	rows, err := r.db.QueryContext(ctx, `SELECT p.nama, COUNT(o.id_order),
		COALESCE(SUM(o.total_tagihan), 0), MAX(o.tgl_masuk)
		FROM laundry_order o JOIN pelanggan p ON p.id_pelanggan = o.id_pelanggan
		WHERE o.tgl_masuk BETWEEN ? AND ?
		GROUP BY p.id_pelanggan, p.nama
		ORDER BY SUM(o.total_tagihan) DESC, COUNT(o.id_order) DESC, p.nama`, from, to)
	if err != nil {
		return fmt.Errorf("ambil pelanggan langganan: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item model.CustomerReport
		if err := rows.Scan(&item.Name, &item.OrderCount, &item.Spent, &item.LastOrder); err != nil {
			return fmt.Errorf("baca pelanggan langganan: %w", err)
		}
		result.Customers = append(result.Customers, item)
	}
	return rows.Err()
}

func (r *Insights) reportMachines(ctx context.Context, from, to string, machineThreshold int64, result *model.Reports) error {
	rows, err := r.db.QueryContext(ctx, `SELECT m.nama_mesin, m.status, m.tgl_beli, m.harga_beli,
		COALESCE(s.jumlah_servis, 0), COALESCE(s.total_servis, 0)
		FROM mesin m
		LEFT JOIN (
			SELECT e.id_mesin, COUNT(*) AS jumlah_servis, SUM(e.nominal) AS total_servis
			FROM pengeluaran e JOIN kategori_pengeluaran k ON k.id_kategori = e.id_kategori
			WHERE k.nama_kategori = 'Servis Mesin' AND e.tgl_pengeluaran BETWEEN ? AND ?
			GROUP BY e.id_mesin
		) s ON s.id_mesin = m.id_mesin
		ORDER BY m.nama_mesin`, from, to)
	if err != nil {
		return fmt.Errorf("ambil biaya servis mesin: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item model.MachineReport
		var purchased sql.NullTime
		if err := rows.Scan(&item.Name, &item.Status, &purchased, &item.PurchasePrice,
			&item.ServiceCount, &item.ServiceTotal); err != nil {
			return fmt.Errorf("baca biaya servis mesin: %w", err)
		}
		if purchased.Valid {
			item.Purchased = &purchased.Time
		}
		item.ServiceRatio, item.Recommendation, item.CanEvaluate =
			helper.MachineServiceRecommendation(item.ServiceTotal, item.PurchasePrice, machineThreshold)
		result.Machines = append(result.Machines, item)
	}
	return rows.Err()
}
