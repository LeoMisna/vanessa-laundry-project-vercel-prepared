package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/caesar-john/vanessa-laundry-project/internal/model"
)

type Expenses struct {
	db *sql.DB
}

type ExpenseInput struct {
	CategoryID  int64
	MachineID   int64
	UserID      int64
	Date        string
	Description string
	Amount      int64
}

func NewExpenses(db *sql.DB) *Expenses { return &Expenses{db: db} }

func (r *Expenses) Categories(ctx context.Context) ([]model.ExpenseCategory, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id_kategori, nama_kategori
		FROM kategori_pengeluaran ORDER BY id_kategori`)
	if err != nil {
		return nil, fmt.Errorf("ambil kategori pengeluaran: %w", err)
	}
	defer rows.Close()
	var categories []model.ExpenseCategory
	for rows.Next() {
		var item model.ExpenseCategory
		if err := rows.Scan(&item.ID, &item.Name); err != nil {
			return nil, fmt.Errorf("baca kategori pengeluaran: %w", err)
		}
		categories = append(categories, item)
	}
	return categories, rows.Err()
}

func (r *Expenses) Create(ctx context.Context, input ExpenseInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("mulai transaksi pengeluaran: %w", err)
	}
	defer tx.Rollback()

	var categoryName string
	if err := tx.QueryRowContext(ctx, `SELECT nama_kategori FROM kategori_pengeluaran
		WHERE id_kategori = ? FOR UPDATE`, input.CategoryID).Scan(&categoryName); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("periksa kategori pengeluaran: %w", err)
	}
	if categoryName == "Servis Mesin" && input.MachineID <= 0 {
		return errors.New("pengeluaran Servis Mesin wajib memilih mesin")
	}
	if categoryName != "Servis Mesin" && input.MachineID != 0 {
		return errors.New("mesin hanya dapat dipilih untuk pengeluaran Servis Mesin")
	}
	var machineValue any
	if input.MachineID > 0 {
		var exists bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(
			SELECT 1 FROM mesin WHERE id_mesin = ?)`, input.MachineID).Scan(&exists); err != nil {
			return fmt.Errorf("periksa mesin pengeluaran: %w", err)
		}
		if !exists {
			return ErrNotFound
		}
		machineValue = input.MachineID
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO pengeluaran
		(id_kategori, id_mesin, id_pengguna, tgl_pengeluaran, deskripsi, nominal)
		VALUES (?, ?, ?, ?, ?, ?)`, input.CategoryID, machineValue, input.UserID,
		input.Date, input.Description, input.Amount); err != nil {
		return fmt.Errorf("simpan pengeluaran: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("simpan transaksi pengeluaran: %w", err)
	}
	return nil
}

func (r *Expenses) List(ctx context.Context, from, to string) ([]model.Expense, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT e.id_pengeluaran, e.id_kategori, k.nama_kategori,
		COALESCE(e.id_mesin, 0), COALESCE(m.nama_mesin, ''), u.nama, e.tgl_pengeluaran,
		e.deskripsi, e.nominal
		FROM pengeluaran e
		JOIN kategori_pengeluaran k ON k.id_kategori = e.id_kategori
		JOIN pengguna u ON u.id_pengguna = e.id_pengguna
		LEFT JOIN mesin m ON m.id_mesin = e.id_mesin
		WHERE e.tgl_pengeluaran >= ? AND e.tgl_pengeluaran <= ?
		ORDER BY e.tgl_pengeluaran DESC, e.id_pengeluaran DESC`, from, to)
	if err != nil {
		return nil, fmt.Errorf("ambil daftar pengeluaran: %w", err)
	}
	defer rows.Close()
	var expenses []model.Expense
	for rows.Next() {
		var item model.Expense
		if err := rows.Scan(&item.ID, &item.CategoryID, &item.Category, &item.MachineID,
			&item.MachineName, &item.Recorder, &item.Date, &item.Description, &item.Amount); err != nil {
			return nil, fmt.Errorf("baca pengeluaran: %w", err)
		}
		expenses = append(expenses, item)
	}
	return expenses, rows.Err()
}
