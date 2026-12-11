package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/caesar-john/vanessa-laundry-project/internal/model"
)

type Auth struct {
	db *sql.DB
}

func NewAuth(db *sql.DB) *Auth { return &Auth{db: db} }

func (r *Auth) UserByUsername(ctx context.Context, username string) (model.User, string, error) {
	var user model.User
	var hash string
	err := r.db.QueryRowContext(ctx, `SELECT id_pengguna, nama, username, password_hash
		FROM pengguna WHERE username = ?`, username).Scan(&user.ID, &user.Name, &user.Username, &hash)
	if err != nil {
		return model.User{}, "", err
	}
	return user, hash, nil
}

type OwnerCredential struct {
	Name     string
	Username string
	Hash     string
}

func (r *Auth) UpsertOwners(ctx context.Context, owners []OwnerCredential) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("mulai transaksi akun pemilik: %w", err)
	}
	defer tx.Rollback()
	for _, owner := range owners {
		if _, err := tx.ExecContext(ctx, `INSERT INTO pengguna(nama, username, password_hash, peran)
			VALUES (?, ?, ?, 'Pemilik')
			ON DUPLICATE KEY UPDATE nama = VALUES(nama), password_hash = VALUES(password_hash), peran = 'Pemilik'`,
			owner.Name, owner.Username, owner.Hash); err != nil {
			return fmt.Errorf("simpan akun pemilik %q: %w", owner.Username, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("simpan transaksi akun pemilik: %w", err)
	}
	return nil
}
