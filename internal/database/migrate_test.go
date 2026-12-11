package database

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSplitSQLHandlesQuotedSemicolons(t *testing.T) {
	statements, err := splitSQL(`INSERT INTO t(value) VALUES ('one;two'); UPDATE t SET value = "three;four";`)
	if err != nil {
		t.Fatal(err)
	}
	if len(statements) != 2 {
		t.Fatalf("jumlah statement = %d; ingin 2", len(statements))
	}
}

func TestSplitSQLRejectsUnclosedQuote(t *testing.T) {
	if _, err := splitSQL(`INSERT INTO t(value) VALUES ('unfinished);`); err == nil {
		t.Fatal("kutip SQL yang tidak ditutup harus gagal")
	}
}

func TestValidateDatabaseVersion(t *testing.T) {
	for _, version := range []string{
		"8.0.13", "8.0.36-commercial", "8.4.2",
		"10.2.1-MariaDB", "10.11.4-MariaDB", "11.4.4-MariaDB",
	} {
		if err := validateDatabaseVersion(version); err != nil {
			t.Errorf("versi %s seharusnya didukung: %v", version, err)
		}
	}
	for _, version := range []string{
		"5.7.44", "8.0.12", "10.2.0-MariaDB", "10.1.48-MariaDB", "unknown",
	} {
		if err := validateDatabaseVersion(version); err == nil {
			t.Errorf("versi %s seharusnya ditolak", version)
		}
	}
}

func TestProjectMigrationFilesCanBeSplitIntoStatements(t *testing.T) {
	for _, name := range []string{"001_schema.sql", "002_order_number_sequence.sql", "003_reporting_indexes.sql"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join("..", "..", "migrations", name)
			content, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			statements, err := splitSQL(string(content))
			if err != nil {
				t.Fatal(err)
			}
			if len(statements) == 0 {
				t.Fatal("migration tidak berisi statement")
			}
		})
	}
}
