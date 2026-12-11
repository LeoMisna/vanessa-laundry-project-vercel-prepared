package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/caesar-john/vanessa-laundry-project/internal/helper"
	"github.com/caesar-john/vanessa-laundry-project/internal/model"
)

type Master struct {
	db *sql.DB
}

func NewMaster(db *sql.DB) *Master { return &Master{db: db} }

func (r *Master) Customers(ctx context.Context, search string) ([]model.Customer, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id_pelanggan, nama, no_telepon, COALESCE(alamat, ''),
		COALESCE(catatan, ''), tgl_daftar FROM pelanggan
		WHERE ? = '' OR nama LIKE ? OR no_telepon LIKE ?
		ORDER BY nama, id_pelanggan`, search, "%"+search+"%", "%"+search+"%")
	if err != nil {
		return nil, fmt.Errorf("ambil pelanggan: %w", err)
	}
	defer rows.Close()
	var result []model.Customer
	for rows.Next() {
		var item model.Customer
		if err := rows.Scan(&item.ID, &item.Name, &item.Phone, &item.Address, &item.Note, &item.CreatedAt); err != nil {
			return nil, fmt.Errorf("baca pelanggan: %w", err)
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Master) Customer(ctx context.Context, id int64) (model.Customer, error) {
	var item model.Customer
	err := r.db.QueryRowContext(ctx, `SELECT id_pelanggan, nama, no_telepon, COALESCE(alamat, ''),
		COALESCE(catatan, ''), tgl_daftar FROM pelanggan WHERE id_pelanggan = ?`, id).
		Scan(&item.ID, &item.Name, &item.Phone, &item.Address, &item.Note, &item.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Customer{}, ErrNotFound
	}
	return item, err
}

func (r *Master) SaveCustomer(ctx context.Context, item model.Customer) (int64, error) {
	if item.ID == 0 {
		result, err := r.db.ExecContext(ctx, `INSERT INTO pelanggan(nama, no_telepon, alamat, catatan, tgl_daftar)
			VALUES (?, ?, ?, ?, ?)`, item.Name, item.Phone, item.Address, item.Note,
			helper.BusinessDate(time.Now()).Format("2006-01-02"))
		if err != nil {
			return 0, fmt.Errorf("buat pelanggan: %w", err)
		}
		return result.LastInsertId()
	}
	result, err := r.db.ExecContext(ctx, `UPDATE pelanggan SET nama = ?, no_telepon = ?, alamat = ?, catatan = ?
		WHERE id_pelanggan = ?`, item.Name, item.Phone, item.Address, item.Note, item.ID)
	if err != nil {
		return 0, fmt.Errorf("ubah pelanggan: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if affected == 0 {
		var exists bool
		if err := r.db.QueryRowContext(ctx, `SELECT EXISTS(
			SELECT 1 FROM pelanggan WHERE id_pelanggan = ?)`, item.ID).Scan(&exists); err != nil {
			return 0, err
		}
		if !exists {
			return 0, ErrNotFound
		}
	}
	return item.ID, err
}

func (r *Master) Services(ctx context.Context, includeInactive bool) ([]model.Service, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id_layanan, nama_layanan, kategori, kecepatan, satuan,
		harga_satuan, durasi_hari, aktif FROM layanan WHERE ? OR aktif = 1 ORDER BY nama_layanan`,
		includeInactive)
	if err != nil {
		return nil, fmt.Errorf("ambil layanan: %w", err)
	}
	defer rows.Close()
	var result []model.Service
	for rows.Next() {
		var item model.Service
		if err := rows.Scan(&item.ID, &item.Name, &item.Category, &item.Speed, &item.Unit,
			&item.Price, &item.Duration, &item.Active); err != nil {
			return nil, fmt.Errorf("baca layanan: %w", err)
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Master) Service(ctx context.Context, id int64) (model.Service, error) {
	var item model.Service
	err := r.db.QueryRowContext(ctx, `SELECT id_layanan, nama_layanan, kategori, kecepatan, satuan,
		harga_satuan, durasi_hari, aktif FROM layanan WHERE id_layanan = ?`, id).
		Scan(&item.ID, &item.Name, &item.Category, &item.Speed, &item.Unit, &item.Price, &item.Duration, &item.Active)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Service{}, ErrNotFound
	}
	return item, err
}

func (r *Master) SaveService(ctx context.Context, item model.Service) (int64, error) {
	if item.ID == 0 {
		result, err := r.db.ExecContext(ctx, `INSERT INTO layanan
			(nama_layanan, kategori, kecepatan, satuan, harga_satuan, durasi_hari, aktif)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, item.Name, item.Category, item.Speed, item.Unit,
			item.Price, item.Duration, item.Active)
		if err != nil {
			return 0, fmt.Errorf("buat layanan: %w", err)
		}
		return result.LastInsertId()
	}
	result, err := r.db.ExecContext(ctx, `UPDATE layanan SET nama_layanan = ?, kategori = ?, kecepatan = ?,
		satuan = ?, harga_satuan = ?, durasi_hari = ?, aktif = ? WHERE id_layanan = ?`,
		item.Name, item.Category, item.Speed, item.Unit, item.Price, item.Duration, item.Active, item.ID)
	if err != nil {
		return 0, fmt.Errorf("ubah layanan: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if affected == 0 {
		var exists bool
		if err := r.db.QueryRowContext(ctx, `SELECT EXISTS(
			SELECT 1 FROM layanan WHERE id_layanan = ?)`, item.ID).Scan(&exists); err != nil {
			return 0, err
		}
		if !exists {
			return 0, ErrNotFound
		}
	}
	return item.ID, err
}

func (r *Master) Machines(ctx context.Context) ([]model.Machine, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id_mesin, nama_mesin, tgl_beli, harga_beli, status
		FROM mesin ORDER BY nama_mesin`)
	if err != nil {
		return nil, fmt.Errorf("ambil mesin: %w", err)
	}
	defer rows.Close()
	var result []model.Machine
	for rows.Next() {
		var item model.Machine
		var purchased sql.NullTime
		if err := rows.Scan(&item.ID, &item.Name, &purchased, &item.Price, &item.Status); err != nil {
			return nil, fmt.Errorf("baca mesin: %w", err)
		}
		if purchased.Valid {
			item.Purchased = purchased.Time
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Master) Machine(ctx context.Context, id int64) (model.Machine, error) {
	var item model.Machine
	var purchased sql.NullTime
	err := r.db.QueryRowContext(ctx, `SELECT id_mesin, nama_mesin, tgl_beli, harga_beli, status
		FROM mesin WHERE id_mesin = ?`, id).Scan(&item.ID, &item.Name, &purchased, &item.Price, &item.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Machine{}, ErrNotFound
	}
	if purchased.Valid {
		item.Purchased = purchased.Time
	}
	return item, err
}

func (r *Master) SaveMachine(ctx context.Context, item model.Machine) (int64, error) {
	var purchased any
	if !item.Purchased.IsZero() {
		purchased = item.Purchased.Format("2006-01-02")
	}
	if item.ID == 0 {
		result, err := r.db.ExecContext(ctx, `INSERT INTO mesin(nama_mesin, tgl_beli, harga_beli, status)
			VALUES (?, ?, ?, ?)`, item.Name, purchased, item.Price, item.Status)
		if err != nil {
			return 0, fmt.Errorf("buat mesin: %w", err)
		}
		return result.LastInsertId()
	}
	result, err := r.db.ExecContext(ctx, `UPDATE mesin SET nama_mesin = ?, tgl_beli = ?, harga_beli = ?, status = ?
		WHERE id_mesin = ?`, item.Name, purchased, item.Price, item.Status, item.ID)
	if err != nil {
		return 0, fmt.Errorf("ubah mesin: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if affected == 0 {
		var exists bool
		if err := r.db.QueryRowContext(ctx, `SELECT EXISTS(
			SELECT 1 FROM mesin WHERE id_mesin = ?)`, item.ID).Scan(&exists); err != nil {
			return 0, err
		}
		if !exists {
			return 0, ErrNotFound
		}
	}
	return item.ID, err
}

func (r *Master) CustomerOrders(ctx context.Context, customerID int64) ([]model.Order, error) {
	return NewOrders(r.db).orderList(ctx, customerID, "", "", "", "")
}
