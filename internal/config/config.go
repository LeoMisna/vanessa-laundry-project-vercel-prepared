package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Address       string
	Environment   string
	DatabaseDSN   string
	AppSecret     []byte
	SecureCookies bool
	TemplateDir   string
	StaticDir     string
	MigrationDir  string
	BusinessPhone string
}

func Load() (Config, error) {
	environment := value("APP_ENV", "development")
	secret := os.Getenv("APP_SECRET")

	dsn := strings.TrimSpace(os.Getenv("DB_DSN"))
	if dsn == "" {
		return Config{}, errors.New("DB_DSN wajib diisi")
	}

	secureCookies := environment != "development" && environment != "test"
	if configured := os.Getenv("APP_SECURE_COOKIE"); configured != "" {
		parsed, err := strconv.ParseBool(configured)
		if err != nil {
			return Config{}, errors.New("APP_SECURE_COOKIE harus true atau false")
		}
		secureCookies = parsed
	}
	if environment != "development" && environment != "test" && !secureCookies {
		return Config{}, errors.New("APP_SECURE_COOKIE harus true di luar development/test")
	}

	return Config{
		Address:       listenAddress(),
		Environment:   environment,
		DatabaseDSN:   dsn,
		AppSecret:     []byte(secret),
		SecureCookies: secureCookies,
		TemplateDir:   value("TEMPLATE_DIR", "templates"),
		StaticDir:     value("STATIC_DIR", "static"),
		MigrationDir:  value("MIGRATION_DIR", "migrations"),
		BusinessPhone: strings.TrimSpace(os.Getenv("BUSINESS_PHONE")),
	}, nil
}

func listenAddress() string {
	// Prioritaskan PORT dari platform hosting agar APP_ADDR lama tidak menimpa port Vercel.
	if p := strings.TrimSpace(os.Getenv("PORT")); p != "" {
		if strings.HasPrefix(p, ":") {
			return p
		}
		return ":" + p
	}
	if v := strings.TrimSpace(os.Getenv("APP_ADDR")); v != "" {
		return v
	}
	return ":8080"
}

func value(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func (c Config) Validate() error {
	if c.Address == "" || c.DatabaseDSN == "" {
		return errors.New("konfigurasi aplikasi tidak lengkap")
	}
	if len(c.AppSecret) < 32 {
		return errors.New("APP_SECRET wajib diisi dengan minimal 32 karakter")
	}
	return nil
}
