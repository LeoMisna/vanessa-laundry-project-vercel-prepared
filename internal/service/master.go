package service

import (
	"errors"
	"strings"
	"time"

	"github.com/caesar-john/vanessa-laundry-project/internal/model"
)

var serviceCategories = map[string]bool{
	"Cuci Setrika": true, "Cuci Kering": true, "Satuan": true, "Sepatu": true,
}

func ValidateCustomer(item model.Customer) error {
	if strings.TrimSpace(item.Name) == "" || len(item.Name) > 80 {
		return errors.New("nama pelanggan wajib diisi (maksimal 80 karakter)")
	}
	if strings.TrimSpace(item.Phone) == "" || len(item.Phone) > 16 {
		return errors.New("nomor telepon wajib diisi (maksimal 16 karakter)")
	}
	if len(item.Note) > 150 {
		return errors.New("catatan pelanggan maksimal 150 karakter")
	}
	if len(item.Address) > 65535 {
		return errors.New("alamat pelanggan terlalu panjang")
	}
	return nil
}

func ValidateService(item model.Service) error {
	if strings.TrimSpace(item.Name) == "" || len(item.Name) > 60 {
		return errors.New("nama layanan wajib diisi (maksimal 60 karakter)")
	}
	if !serviceCategories[item.Category] {
		return errors.New("kategori layanan tidak valid")
	}
	if item.Speed != "Reguler" && item.Speed != "Kilat" {
		return errors.New("kecepatan layanan harus Reguler atau Kilat")
	}
	if item.Unit != "kg" && item.Unit != "pcs" && item.Unit != "pasang" {
		return errors.New("satuan harus kg, pcs, atau pasang")
	}
	if item.Price < 0 || item.Price > 9_999_999_999 || item.Duration < 1 || item.Duration > 365 {
		return errors.New("harga berada di luar batas dan durasi harus 1–365 hari")
	}
	return nil
}

func ValidateMachine(item model.Machine) error {
	if strings.TrimSpace(item.Name) == "" || len(item.Name) > 50 {
		return errors.New("nama mesin wajib diisi (maksimal 50 karakter)")
	}
	if item.Price < 0 || item.Price > 999_999_999_999 {
		return errors.New("harga beli berada di luar batas")
	}
	if item.Status != "Aktif" && item.Status != "Rusak" && item.Status != "Diganti" {
		return errors.New("status mesin tidak valid")
	}
	if !item.Purchased.IsZero() && item.Purchased.After(time.Now()) {
		return errors.New("tanggal pembelian mesin tidak boleh di masa depan")
	}
	return nil
}
