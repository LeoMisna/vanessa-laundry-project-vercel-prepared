package helper

import (
	"testing"
	"time"
)

func TestNextOrderStatusAdvancesSequentially(t *testing.T) {
	tests := []struct {
		current string
		want    string
	}{
		{"Diterima", "Dicuci"},
		{"Dicuci", "Dijemur/Disetrika"},
		{"Dijemur/Disetrika", "Siap Diambil/Diantar"},
		{"Siap Diambil/Diantar", "Selesai"},
	}
	for _, test := range tests {
		got, err := NextOrderStatus(test.current)
		if err != nil || got != test.want {
			t.Errorf("NextOrderStatus(%q) = %q, %v; want %q", test.current, got, err, test.want)
		}
	}
	if _, err := NextOrderStatus("Selesai"); err == nil {
		t.Fatal("status selesai tidak boleh memiliki tahap berikutnya")
	}
	if _, err := NextOrderStatus("Dibatalkan"); err == nil {
		t.Fatal("status yang tidak dikenal harus ditolak")
	}
}

func TestAddServiceDaysUsesCalendarDays(t *testing.T) {
	date := time.Date(2026, time.January, 30, 17, 45, 0, 0, time.FixedZone("test", 7*60*60))
	got := AddServiceDays(date, 3)
	want := time.Date(2026, time.February, 2, 0, 0, 0, 0, date.Location())
	if !got.Equal(want) {
		t.Fatalf("AddServiceDays() = %v; want %v", got, want)
	}
}

func TestBusinessDateUsesSemarangTime(t *testing.T) {
	value := time.Date(2026, time.January, 1, 20, 0, 0, 0, time.UTC)
	got := BusinessDate(value)
	if got.Format("2006-01-02") != "2026-01-02" {
		t.Fatalf("BusinessDate() = %s; want 2026-01-02 WIB", got.Format("2006-01-02"))
	}
	if got := BusinessTimestamp(value); got != "2026-01-02 03:00:00" {
		t.Fatalf("BusinessTimestamp() = %s; want WIB timestamp", got)
	}
}

func TestCalculateSubtotalUsesHundredthsAndRoundsToRupiah(t *testing.T) {
	tests := []struct {
		quantity int64
		price    int64
		want     int64
	}{
		{125, 4000, 5000},
		{1, 50, 1},
		{1, 49, 0},
	}
	for _, test := range tests {
		got, err := CalculateSubtotal(test.quantity, test.price)
		if err != nil || got != test.want {
			t.Errorf("CalculateSubtotal(%d, %d) = %d, %v; want %d", test.quantity, test.price, got, err, test.want)
		}
	}
	if _, err := CalculateSubtotal(1, int64(^uint64(0)>>1)); err == nil {
		t.Fatal("overflow subtotal harus ditolak")
	}
}

func TestPaymentStatusAndRemainingBalance(t *testing.T) {
	tests := []struct {
		total int64
		paid  int64
		want  string
		left  int64
	}{
		{10000, 0, "Belum Bayar", 10000},
		{10000, 4000, "Sebagian", 6000},
		{10000, 10000, "Lunas", 0},
		{0, 0, "Lunas", 0},
		{10000, 12000, "Lunas", 0},
	}
	for _, test := range tests {
		if got := PaymentStatus(test.total, test.paid); got != test.want {
			t.Errorf("PaymentStatus(%d, %d) = %q; want %q", test.total, test.paid, got, test.want)
		}
		if got := RemainingBalance(test.total, test.paid); got != test.left {
			t.Errorf("RemainingBalance(%d, %d) = %d; want %d", test.total, test.paid, got, test.left)
		}
	}
}

func TestMachineServiceRecommendationThreshold(t *testing.T) {
	tests := []struct {
		cost      int64
		price     int64
		threshold int64
		want      string
		ok        bool
	}{
		{5000, 10000, DefaultMachineServiceThreshold, "Layak diservis", true},
		{5001, 10000, DefaultMachineServiceThreshold, "Pertimbangkan beli baru", true},
		{6000, 10000, 60, "Layak diservis", true},
		{6001, 10000, 60, "Pertimbangkan beli baru", true},
		{0, 0, DefaultMachineServiceThreshold, "Belum dapat dinilai: harga beli belum dicatat", false},
	}
	for _, test := range tests {
		_, got, ok := MachineServiceRecommendation(test.cost, test.price, test.threshold)
		if got != test.want || ok != test.ok {
			t.Errorf("MachineServiceRecommendation(%d, %d, %d) = %q, %t; want %q, %t",
				test.cost, test.price, test.threshold, got, ok, test.want, test.ok)
		}
	}
}
