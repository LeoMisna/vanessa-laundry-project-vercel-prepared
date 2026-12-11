package service

import (
	"errors"
	"testing"
	"time"

	"github.com/caesar-john/vanessa-laundry-project/internal/model"
	"github.com/caesar-john/vanessa-laundry-project/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

func TestValidateOrderRequiresDeliveryAddressAndExclusiveCustomer(t *testing.T) {
	customer := &model.Customer{Name: "Pelanggan", Phone: "08123456789"}
	items := []repository.SelectedItem{{ServiceID: 1, QuantityHundredths: 200}}
	if err := ValidateOrder(0, customer, "Antar", "", "", items); err == nil {
		t.Fatal("alamat antar kosong harus ditolak")
	}
	if err := ValidateOrder(1, customer, "Ambil", "", "", items); err == nil {
		t.Fatal("pelanggan terdaftar dan pelanggan baru sekaligus harus ditolak")
	}
	if err := ValidateOrder(1, nil, "Ambil", "", "", items); err != nil {
		t.Fatalf("order pelanggan terdaftar valid: %v", err)
	}
}

func TestValidatePaymentSupportsPartialAndRejectsOverpayment(t *testing.T) {
	today := time.Date(2026, time.November, 28, 0, 0, 0, 0, time.FixedZone("WIB", 7*60*60))
	tests := []struct {
		name    string
		date    string
		method  string
		amount  int64
		note    string
		balance int64
		wantErr error
	}{
		{"pembayaran sebagian", "2026-11-28", "Tunai", 4000, "", 10000, nil},
		{"pelunasan tepat sesuai sisa", "2026-11-28", "Transfer", 10000, "Lunas", 10000, nil},
		{"nominal maksimum yang valid", "2026-11-28", "Tunai", 999_999_999_999, "", 999_999_999_999, nil},
		{"kelebihan bayar", "2026-11-28", "Transfer", 10001, "", 10000, ErrPaymentExceedsBalance},
		{"saldo sudah lunas", "2026-11-28", "Tunai", 1, "", 0, ErrPaymentExceedsBalance},
		{"tanggal masa depan", "2026-11-29", "Tunai", 1, "", 10000, ErrInvalidPayment},
		{"tanggal kalender tidak valid", "2026-02-30", "Tunai", 1, "", 10000, ErrInvalidPayment},
		{"metode tidak didukung", "2026-11-28", "QRIS", 1, "", 10000, ErrInvalidPayment},
		{"nominal nol", "2026-11-28", "Tunai", 0, "", 10000, ErrInvalidPayment},
		{"nominal melebihi batas database", "2026-11-28", "Tunai", 1_000_000_000_000, "", 1_000_000_000_000, ErrInvalidPayment},
		{"saldo negatif", "2026-11-28", "Tunai", 1, "", -1, ErrInvalidPayment},
		{"catatan terlalu panjang", "2026-11-28", "Tunai", 1, string(make([]byte, 101)), 10000, ErrInvalidPayment},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidatePayment(test.date, test.method, test.amount, test.note, test.balance, today)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("ValidatePayment() = %v; want error %v", err, test.wantErr)
			}
		})
	}
}

func TestValidateExpenseRequiresMachineForServiceCategory(t *testing.T) {
	today := time.Date(2026, time.November, 28, 0, 0, 0, 0, time.FixedZone("WIB", 7*60*60))
	tests := []struct {
		name        string
		date        string
		categoryID  int64
		machineID   int64
		amount      int64
		description string
		category    string
		valid       bool
	}{
		{"servis dengan mesin", "2026-11-28", 4, 1, 50000, "Servis", "Servis Mesin", true},
		{"kategori lain tanpa mesin", "2026-11-28", 1, 0, 50000, "Beli bahan", "Bahan", true},
		{"servis tanpa mesin", "2026-11-28", 4, 0, 50000, "Servis", "Servis Mesin", false},
		{"kategori lain dengan mesin", "2026-11-28", 1, 1, 50000, "Beli bahan", "Bahan", false},
		{"tanggal masa depan", "2026-11-29", 1, 0, 50000, "Beli bahan", "Bahan", false},
		{"tanggal tidak valid", "2026-02-30", 1, 0, 50000, "Beli bahan", "Bahan", false},
		{"kategori tidak terdaftar", "2026-11-28", 99, 0, 50000, "Pengeluaran", "", false},
		{"id kategori tidak valid", "2026-11-28", 0, 0, 50000, "Pengeluaran", "Bahan", false},
		{"nominal maksimum", "2026-11-28", 1, 0, 999_999_999_999, "Beli bahan", "Bahan", true},
		{"nominal nol", "2026-11-28", 1, 0, 0, "Beli bahan", "Bahan", false},
		{"nominal negatif", "2026-11-28", 1, 0, -1, "Beli bahan", "Bahan", false},
		{"nominal melebihi batas database", "2026-11-28", 1, 0, 1_000_000_000_000, "Beli bahan", "Bahan", false},
		{"deskripsi kosong", "2026-11-28", 1, 0, 50000, " ", "Bahan", false},
		{"deskripsi terlalu panjang", "2026-11-28", 1, 0, 50000, string(make([]byte, 121)), "Bahan", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := ValidateExpense(test.date, test.categoryID, test.machineID, test.amount,
				test.description, test.category, today)
			if (err == nil) != test.valid {
				t.Fatalf("ValidateExpense() = %v; valid = %t", err, test.valid)
			}
		})
	}
}

func TestValidateOrderRejectsInvalidQuantity(t *testing.T) {
	tests := []int64{0, -1, 1000000}
	for _, quantity := range tests {
		err := ValidateOrder(1, nil, "Ambil", "", "",
			[]repository.SelectedItem{{ServiceID: 1, QuantityHundredths: quantity}})
		if err == nil {
			t.Errorf("jumlah %v seharusnya ditolak", quantity)
		}
	}
}

func TestHashPasswordStoresOnlyBcryptHash(t *testing.T) {
	password := "password-lokal-yang-kuat"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if hash == password {
		t.Fatal("password tersimpan tanpa hash")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		t.Fatalf("hash tidak dapat diverifikasi: %v", err)
	}
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("password pendek harus ditolak")
	}
}
