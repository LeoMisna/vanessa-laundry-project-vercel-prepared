package service

import (
	"errors"
	"strings"
	"time"

	"github.com/caesar-john/vanessa-laundry-project/internal/model"
	"github.com/caesar-john/vanessa-laundry-project/internal/repository"
)

var (
	ErrInvalidPayment        = errors.New("pembayaran tidak valid")
	ErrPaymentExceedsBalance = errors.New("jumlah pembayaran melebihi sisa tagihan")
	ErrInvalidExpense        = errors.New("pengeluaran tidak valid")
)

func ValidateOrder(customerID int64, customer *model.Customer, delivery, deliveryAddress, note string, items []repository.SelectedItem) error {
	if customerID <= 0 {
		if customer == nil {
			return errors.New("pilih pelanggan terdaftar atau isi data pelanggan baru")
		}
		if err := ValidateCustomer(*customer); err != nil {
			return err
		}
	} else if customer != nil {
		return errors.New("pilih pelanggan terdaftar atau isi pelanggan baru, bukan keduanya")
	}
	if delivery != "Ambil" && delivery != "Antar" {
		return errors.New("metode serah harus Ambil atau Antar")
	}
	if delivery == "Antar" && strings.TrimSpace(deliveryAddress) == "" {
		return errors.New("alamat antar wajib diisi")
	}
	if len(deliveryAddress) > 65535 || len(note) > 200 {
		return errors.New("alamat antar atau catatan terlalu panjang")
	}
	if len(items) == 0 || len(items) > 20 {
		return errors.New("order harus memiliki 1–20 layanan")
	}
	for _, item := range items {
		if item.ServiceID <= 0 || item.QuantityHundredths <= 0 || item.QuantityHundredths > 999999 {
			return errors.New("layanan dan jumlah harus valid (maksimal dua angka desimal)")
		}
	}
	return nil
}

func ValidatePayment(date, method string, amount int64, note string, balance int64, today time.Time) error {
	paidAt, err := time.Parse("2006-01-02", date)
	if err != nil || paidAt.Format("2006-01-02") != date || date > today.Format("2006-01-02") {
		return ErrInvalidPayment
	}
	if method != "Tunai" && method != "Transfer" {
		return ErrInvalidPayment
	}
	if amount <= 0 || amount > 999_999_999_999 || len(note) > 100 || balance < 0 {
		return ErrInvalidPayment
	}
	if amount > balance {
		return ErrPaymentExceedsBalance
	}
	return nil
}

func ValidateExpense(date string, categoryID, machineID, amount int64, description string, categoryName string, today time.Time) error {
	expenseDate, err := time.Parse("2006-01-02", date)
	if err != nil || expenseDate.Format("2006-01-02") != date || date > today.Format("2006-01-02") {
		return ErrInvalidExpense
	}
	if categoryID <= 0 || categoryName == "" || amount <= 0 || amount > 999_999_999_999 ||
		strings.TrimSpace(description) == "" || len(description) > 120 {
		return ErrInvalidExpense
	}
	if categoryName == "Servis Mesin" && machineID <= 0 {
		return errors.New("pengeluaran Servis Mesin wajib memilih mesin")
	}
	if categoryName != "Servis Mesin" && machineID != 0 {
		return errors.New("mesin hanya dapat dipilih untuk pengeluaran Servis Mesin")
	}
	return nil
}

func ValidateMachineServiceThreshold(percent int64) error {
	if percent < 1 || percent > 100 {
		return errors.New("ambang biaya servis harus 1–100 persen")
	}
	return nil
}
