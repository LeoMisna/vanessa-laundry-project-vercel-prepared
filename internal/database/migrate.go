package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func Migrate(ctx context.Context, db *sql.DB, directory string) error {
	var serverVersion string
	if err := db.QueryRowContext(ctx, "SELECT VERSION()").Scan(&serverVersion); err != nil {
		return fmt.Errorf("periksa versi database: %w", err)
	}

	if err := validateDatabaseVersion(serverVersion); err != nil {
		return err
	}

	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version VARCHAR(255) PRIMARY KEY,
		applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB`); err != nil {
		return fmt.Errorf("buat tabel schema_migrations: %w", err)
	}

	files, err := filepath.Glob(filepath.Join(directory, "*.sql"))
	if err != nil {
		return fmt.Errorf("daftar file migration: %w", err)
	}

	sort.Strings(files)

	for _, file := range files {
		version := filepath.Base(file)

		var applied int
		if err := db.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM schema_migrations WHERE version = ?",
			version,
		).Scan(&applied); err != nil {
			return fmt.Errorf("periksa migration %s: %w", version, err)
		}

		if applied > 0 {
			continue
		}

		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("baca migration %s: %w", version, err)
		}

		conn, err := db.Conn(ctx)
		if err != nil {
			return fmt.Errorf("ambil koneksi migration %s: %w", version, err)
		}

		statements, err := splitSQL(string(content))

		if err == nil {
			for _, statement := range statements {
				if strings.HasPrefix(
					strings.ToUpper(strings.TrimSpace(statement)),
					"USE ",
				) {
					continue
				}

				if _, err = conn.ExecContext(ctx, statement); err != nil {
					err = fmt.Errorf("jalankan %s: %w", version, err)
					break
				}
			}
		}

		conn.Close()

		if err != nil {
			return err
		}

		if _, err := db.ExecContext(ctx,
			"INSERT INTO schema_migrations(version) VALUES (?)",
			version,
		); err != nil {
			return fmt.Errorf("catat migration %s: %w", version, err)
		}
	}

	return nil
}

// validateDatabaseVersion memeriksa versi MySQL dan MariaDB.
func validateDatabaseVersion(version string) error {
	lowerVersion := strings.ToLower(version)

	isMariaDB := strings.Contains(lowerVersion, "mariadb")

	parts := strings.SplitN(version, ".", 3)
	if len(parts) != 3 {
		return fmt.Errorf("format versi database tidak dikenali: %s", version)
	}

	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("format versi database tidak dikenali: %s", version)
	}

	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return fmt.Errorf("format versi database tidak dikenali: %s", version)
	}

	patchDigits := parts[2]

	if end := strings.IndexFunc(patchDigits, func(r rune) bool {
		return r < '0' || r > '9'
	}); end >= 0 {
		patchDigits = patchDigits[:end]
	}

	patch, err := strconv.Atoi(patchDigits)
	if err != nil {
		return fmt.Errorf("format versi database tidak dikenali: %s", version)
	}

	// Validasi MariaDB.
	if isMariaDB {
		if major < 10 ||
			(major == 10 && minor < 2) ||
			(major == 10 && minor == 2 && patch < 1) {
			return fmt.Errorf(
				"MariaDB 10.2.1 atau lebih baru diperlukan; versi terdeteksi %s",
				version,
			)
		}

		return nil
	}

	// Validasi MySQL.
	if major < 8 ||
		(major == 8 && minor == 0 && patch < 11) {
		return fmt.Errorf(
			"MySQL 8.0.11 atau lebih baru diperlukan; versi terdeteksi %s",
			version,
		)
	}

	return nil
}

func splitSQL(source string) ([]string, error) {
	var statements []string
	var current strings.Builder
	var quote rune
	escaped := false

	for _, char := range source {
		if quote != 0 {
			current.WriteRune(char)

			if escaped {
				escaped = false
			} else if char == '\\' {
				escaped = true
			} else if char == quote {
				quote = 0
			}

			continue
		}

		switch char {
		case '\'', '"', '`':
			quote = char
			current.WriteRune(char)

		case ';':
			if statement := strings.TrimSpace(current.String()); statement != "" {
				statements = append(statements, statement)
			}
			current.Reset()

		default:
			current.WriteRune(char)
		}
	}

	if quote != 0 {
		return nil, fmt.Errorf("kutip SQL tidak ditutup")
	}

	if statement := strings.TrimSpace(current.String()); statement != "" {
		statements = append(statements, statement)
	}

	return statements, nil
}
