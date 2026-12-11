package helper

import (
	"errors"
	"math"
	"time"
)

var orderStatuses = []string{
	"Diterima",
	"Dicuci",
	"Dijemur/Disetrika",
	"Siap Diambil/Diantar",
	"Selesai",
}

const MaxOrderAmount int64 = 999_999_999_999
const DefaultMachineServiceThreshold int64 = 50
const businessUTCOffset = 7 * 60 * 60

func NextOrderStatus(current string) (string, error) {
	for i, status := range orderStatuses {
		if status == current {
			if i+1 == len(orderStatuses) {
				return "", errors.New("order sudah selesai")
			}
			return orderStatuses[i+1], nil
		}
	}
	return "", errors.New("status order tidak dikenal")
}

func AddServiceDays(date time.Time, days int) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day()+days, 0, 0, 0, 0, date.Location())
}

func BusinessDate(value time.Time) time.Time {
	location := time.FixedZone("WIB", businessUTCOffset)
	local := value.In(location)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, location)
}

func BusinessTimestamp(value time.Time) string {
	location := time.FixedZone("WIB", businessUTCOffset)
	return value.In(location).Format("2006-01-02 15:04:05")
}

func CalculateSubtotal(quantityHundredths, unitPrice int64) (int64, error) {
	if quantityHundredths <= 0 || quantityHundredths > 999999 || unitPrice < 0 {
		return 0, errors.New("jumlah atau harga tidak valid")
	}
	if unitPrice != 0 && quantityHundredths > (math.MaxInt64-50)/unitPrice {
		return 0, errors.New("subtotal melebihi batas")
	}
	subtotal := (quantityHundredths*unitPrice + 50) / 100
	if subtotal > MaxOrderAmount {
		return 0, errors.New("subtotal melebihi batas tagihan")
	}
	return subtotal, nil
}

func PaymentStatus(total, paid int64) string {
	if paid >= total {
		return "Lunas"
	}
	if paid <= 0 {
		return "Belum Bayar"
	}
	return "Sebagian"
}

func RemainingBalance(total, paid int64) int64 {
	if paid >= total {
		return 0
	}
	return total - paid
}

func MachineServiceRecommendation(serviceCost, purchasePrice, thresholdPercent int64) (float64, string, bool) {
	if purchasePrice <= 0 {
		return 0, "Belum dapat dinilai: harga beli belum dicatat", false
	}
	ratio := float64(serviceCost) * 100 / float64(purchasePrice)
	if ratio > float64(thresholdPercent) {
		return ratio, "Pertimbangkan beli baru", true
	}
	return ratio, "Layak diservis", true
}
