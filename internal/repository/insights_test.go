package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var testDriverSequence uint64

type dashboardTestDriver struct {
	t     *testing.T
	today string
}

func (d *dashboardTestDriver) Open(string) (driver.Conn, error) {
	return &dashboardTestConn{driver: d}, nil
}

type dashboardTestConn struct {
	driver *dashboardTestDriver
}

func (c *dashboardTestConn) Prepare(string) (driver.Stmt, error) {
	return nil, fmt.Errorf("prepared statements are not supported")
}

func (c *dashboardTestConn) Close() error { return nil }

func (c *dashboardTestConn) Begin() (driver.Tx, error) {
	return nil, fmt.Errorf("transactions are not supported")
}

func (c *dashboardTestConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	switch {
	case strings.Contains(query, "COALESCE((SELECT SUM(jumlah_bayar) FROM pembayaran"):
		for _, required := range []string{
			"FROM pembayaran WHERE tgl_bayar = ?",
			"FROM pengeluaran WHERE tgl_pengeluaran = ?",
			"FROM laundry_order WHERE status <> 'Selesai'",
			"FROM laundry_order WHERE status = 'Siap Diambil/Diantar'",
			"o.total_tagihan >",
		} {
			if !strings.Contains(query, required) {
				c.driver.t.Errorf("kueri ringkasan dasbor tidak memuat %q", required)
			}
		}
		if len(args) != 2 || args[0].Value != c.driver.today || args[1].Value != c.driver.today {
			c.driver.t.Errorf("parameter tanggal dasbor = %#v; ingin tanggal %q untuk pemasukan dan pengeluaran", args, c.driver.today)
		}
		return &dashboardTestRows{
			columns: []string{"income", "expenses", "unfinished", "ready", "unpaid"},
			values:  [][]driver.Value{{int64(12500), int64(3000), int64(4), int64(2), int64(3)}},
		}, nil
	case strings.Contains(query, "FROM laundry_order o"):
		if !strings.Contains(query, "ORDER BY o.tgl_masuk DESC, o.id_order DESC LIMIT 5") {
			c.driver.t.Errorf("kueri order terbaru tidak mengurutkan terbaru dan membatasi lima baris")
		}
		if len(args) != 0 {
			c.driver.t.Errorf("kueri order terbaru menerima parameter tak terduga: %#v", args)
		}
		now := time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC)
		values := make([][]driver.Value, 5)
		for i := range values {
			values[i] = []driver.Value{
				int64(5 - i), fmt.Sprintf("VL-261128-%03d", 5-i), int64(10 + i),
				fmt.Sprintf("Pelanggan %d", i+1), "08123456789", "Alamat", "Pemilik",
				now.AddDate(0, 0, -i), now.AddDate(0, 0, 3-i), nil, "Ambil", "",
				"Diterima", "", int64(10000), int64(2500), "Cuci Setrika",
			}
		}
		return &dashboardTestRows{
			columns: []string{
				"id_order", "no_order", "id_pelanggan", "nama", "no_telepon", "alamat",
				"pembuat", "tgl_masuk", "tgl_estimasi", "tgl_selesai", "metode_serah",
				"alamat_antar", "status", "catatan", "total_tagihan", "dibayar", "layanan",
			},
			values: values,
		}, nil
	default:
		return nil, fmt.Errorf("kueri dasbor tidak dikenal: %s", query)
	}
}

type dashboardTestRows struct {
	columns []string
	values  [][]driver.Value
	index   int
}

func (r *dashboardTestRows) Columns() []string { return r.columns }

func (r *dashboardTestRows) Close() error { return nil }

func (r *dashboardTestRows) Next(destination []driver.Value) error {
	if r.index >= len(r.values) {
		return io.EOF
	}
	copy(destination, r.values[r.index])
	r.index++
	return nil
}

func TestDashboardQueriesCurrentDayAggregatesAndLatestFiveOrders(t *testing.T) {
	const today = "2026-11-28"
	driverName := fmt.Sprintf("vanessa_dashboard_test_%d", atomic.AddUint64(&testDriverSequence, 1))
	sql.Register(driverName, &dashboardTestDriver{t: t, today: today})
	db, err := sql.Open(driverName, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	dashboard, err := NewInsights(db).Dashboard(context.Background(), today)
	if err != nil {
		t.Fatal(err)
	}
	if dashboard.IncomeToday != 12500 || dashboard.ExpensesToday != 3000 ||
		dashboard.Unfinished != 4 || dashboard.Ready != 2 || dashboard.Unpaid != 3 {
		t.Fatalf("ringkasan dasbor tidak sesuai agregat: %+v", dashboard)
	}
	if len(dashboard.RecentOrders) != 5 {
		t.Fatalf("jumlah order terbaru = %d; ingin 5", len(dashboard.RecentOrders))
	}
	if dashboard.RecentOrders[0].Number != "VL-261128-005" ||
		dashboard.RecentOrders[4].Number != "VL-261128-001" {
		t.Fatalf("urutan order terbaru tidak benar: %+v", dashboard.RecentOrders)
	}
	if dashboard.RecentOrders[0].Paid != 2500 ||
		len(dashboard.RecentOrders[0].Items) != 1 ||
		dashboard.RecentOrders[0].Items[0].ServiceName != "Cuci Setrika" {
		t.Fatalf("data order terbaru tidak dipetakan lengkap: %+v", dashboard.RecentOrders[0])
	}
}

type scriptedQuery struct {
	contains []string
	args     []driver.Value
	columns  []string
	values   [][]driver.Value
}

type scriptedQueryDriver struct {
	t       *testing.T
	queries []scriptedQuery
	next    int
}

func (d *scriptedQueryDriver) Open(string) (driver.Conn, error) {
	return &scriptedQueryConn{driver: d}, nil
}

type scriptedQueryConn struct {
	driver *scriptedQueryDriver
}

func (c *scriptedQueryConn) Prepare(string) (driver.Stmt, error) {
	return nil, fmt.Errorf("prepared statements are not supported")
}

func (c *scriptedQueryConn) Close() error { return nil }

func (c *scriptedQueryConn) Begin() (driver.Tx, error) {
	return nil, fmt.Errorf("transactions are not supported")
}

func (c *scriptedQueryConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if c.driver.next >= len(c.driver.queries) {
		return nil, fmt.Errorf("unexpected query %d: %s", c.driver.next+1, query)
	}
	expected := c.driver.queries[c.driver.next]
	c.driver.next++
	for _, fragment := range expected.contains {
		if !strings.Contains(query, fragment) {
			c.driver.t.Errorf("kueri laporan tidak memuat %q", fragment)
		}
	}
	if len(args) != len(expected.args) {
		c.driver.t.Errorf("jumlah parameter kueri laporan = %d; ingin %d", len(args), len(expected.args))
	} else {
		for i, arg := range args {
			if arg.Value != expected.args[i] {
				c.driver.t.Errorf("parameter kueri laporan ke-%d = %#v; ingin %#v", i+1, arg.Value, expected.args[i])
			}
		}
	}
	return &dashboardTestRows{columns: expected.columns, values: expected.values}, nil
}

func TestReportsMapPeriodAggregatesAndBusinessMetrics(t *testing.T) {
	const from, to = "2026-11-01", "2026-11-30"
	paidAt := time.Date(2026, time.November, 15, 0, 0, 0, 0, time.UTC)
	orderDate := time.Date(2026, time.November, 10, 0, 0, 0, 0, time.UTC)
	purchasedAt := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	driverName := fmt.Sprintf("vanessa_reports_test_%d", atomic.AddUint64(&testDriverSequence, 1))
	driverInstance := &scriptedQueryDriver{t: t, queries: []scriptedQuery{
		{
			contains: []string{"FROM pembayaran WHERE tgl_bayar BETWEEN ? AND ?", "metode = 'Tunai'", "metode = 'Transfer'"},
			args:     []driver.Value{from, to},
			columns:  []string{"income", "cash", "transfer"},
			values:   [][]driver.Value{{int64(10000), int64(4000), int64(6000)}},
		},
		{
			contains: []string{"FROM pengeluaran WHERE tgl_pengeluaran BETWEEN ? AND ?"},
			args:     []driver.Value{from, to},
			columns:  []string{"expenses"},
			values:   [][]driver.Value{{int64(3000)}},
		},
		{
			contains: []string{"FROM pembayaran b JOIN laundry_order", "WHERE b.tgl_bayar BETWEEN ? AND ?"},
			args:     []driver.Value{from, to},
			columns:  []string{"date", "order", "customer", "method", "amount"},
			values:   [][]driver.Value{{paidAt, "VL-261115-001", "Pelanggan", "Tunai", int64(4000)}},
		},
		{
			contains: []string{"FROM pengeluaran e JOIN kategori_pengeluaran", "GROUP BY k.id_kategori"},
			args:     []driver.Value{from, to},
			columns:  []string{"category", "count", "total"},
			values:   [][]driver.Value{{"Bahan", int64(2), int64(3000)}},
		},
		{
			contains: []string{"FROM detail_order d JOIN layanan l", "o.tgl_masuk BETWEEN ? AND ?"},
			args:     []driver.Value{from, to},
			columns:  []string{"service", "unit", "quantity", "revenue"},
			values:   [][]driver.Value{{"Cuci Setrika", "kg", float64(2.5), int64(10000)}},
		},
		{
			contains: []string{"o.status <> 'Selesai'", "o.tgl_masuk <= ?"},
			args:     []driver.Value{to},
			columns: []string{
				"id_order", "no_order", "id_pelanggan", "nama", "no_telepon", "alamat",
				"pembuat", "tgl_masuk", "tgl_estimasi", "tgl_selesai", "metode_serah",
				"alamat_antar", "status", "catatan", "total_tagihan", "dibayar", "layanan",
			},
			values: [][]driver.Value{{
				int64(1), "VL-261110-001", int64(2), "Pelanggan", "08123456789", "Alamat",
				"Pemilik", orderDate, orderDate.AddDate(0, 0, 3), nil, "Ambil", "", "Dicuci",
				"", int64(10000), int64(4000), "Cuci Setrika",
			}},
		},
		{
			contains: []string{"COUNT(o.id_order)", "MAX(o.tgl_masuk)", "o.tgl_masuk BETWEEN ? AND ?"},
			args:     []driver.Value{from, to},
			columns:  []string{"customer", "orders", "spent", "last_order"},
			values:   [][]driver.Value{{"Pelanggan", int64(2), int64(20000), orderDate}},
		},
		{
			contains: []string{"SELECT m.nama_mesin", "k.nama_kategori = 'Servis Mesin'", "e.tgl_pengeluaran BETWEEN ? AND ?"},
			args:     []driver.Value{from, to},
			columns:  []string{"machine", "status", "purchased", "price", "service_count", "service_total"},
			values:   [][]driver.Value{{"Mesin 1", "Aktif", purchasedAt, int64(20000), int64(2), int64(10001)}},
		},
	}}
	sql.Register(driverName, driverInstance)
	db, err := sql.Open(driverName, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	reports, err := NewInsights(db).Reports(context.Background(), from, to, 50)
	if err != nil {
		t.Fatal(err)
	}
	if driverInstance.next != len(driverInstance.queries) {
		t.Fatalf("jumlah kueri laporan = %d; ingin %d", driverInstance.next, len(driverInstance.queries))
	}
	if reports.Summary.Income != 10000 || reports.Summary.CashIncome != 4000 ||
		reports.Summary.TransferIncome != 6000 || reports.Summary.Expenses != 3000 ||
		reports.Summary.Net != 7000 {
		t.Fatalf("ringkasan keuangan tidak sesuai agregat: %+v", reports.Summary)
	}
	if len(reports.Payments) != 1 || reports.Payments[0].Date != paidAt ||
		len(reports.ExpenseCategories) != 1 || reports.ExpenseCategories[0].Count != 2 ||
		len(reports.Services) != 1 || reports.Services[0].Quantity != 2.5 ||
		len(reports.Outstanding) != 1 || reports.Outstanding[0].Paid != 4000 ||
		len(reports.Customers) != 1 || reports.Customers[0].OrderCount != 2 ||
		len(reports.Machines) != 1 || reports.Machines[0].ServiceCount != 2 {
		t.Fatalf("data rincian laporan tidak dipetakan sesuai hasil kueri: %+v", reports)
	}
	machine := reports.Machines[0]
	if machine.Recommendation != "Pertimbangkan beli baru" || machine.ServiceRatio <= 50 {
		t.Fatalf("rekomendasi mesin tidak sesuai ambang: %+v", machine)
	}
}
