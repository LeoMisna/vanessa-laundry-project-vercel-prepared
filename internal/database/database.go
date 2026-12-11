package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	mysql "github.com/go-sql-driver/mysql"
)

func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse DB_DSN: %w", err)
	}
	if cfg.DBName == "" {
		return nil, errors.New("DB_DSN harus menyebutkan nama database")
	}
	cfg.ParseTime = true
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("buka koneksi database: %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("hubungkan ke database: %w", err)
	}
	return db, nil
}

func OpenForMigration(ctx context.Context, dsn string) (*sql.DB, error) {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse DB_DSN: %w", err)
	}
	name := cfg.DBName
	if name == "" || strings.ContainsAny(name, "`\\; \t\r\n") {
		return nil, errors.New("nama database pada DB_DSN tidak valid")
	}
	version := cfg.Clone()
	version.DBName = ""
	adminDB, err := sql.Open("mysql", version.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("buka koneksi admin database: %w", err)
	}
	defer adminDB.Close()
	if err := adminDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("hubungkan ke database: %w", err)
	}
	if _, err := adminDB.ExecContext(ctx, "CREATE DATABASE IF NOT EXISTS `"+name+"` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		return nil, fmt.Errorf("siapkan database %s: %w", name, err)
	}
	return Open(ctx, dsn)
}
