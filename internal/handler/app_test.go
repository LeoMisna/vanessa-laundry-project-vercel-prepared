package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/caesar-john/vanessa-laundry-project/internal/helper"
	"github.com/caesar-john/vanessa-laundry-project/internal/middleware"
	"github.com/caesar-john/vanessa-laundry-project/internal/model"
)

func TestTemplatesLoadAndProtectedRoutesRequireSession(t *testing.T) {
	app, err := newTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	response := httptest.NewRecorder()
	app.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/login" {
		t.Fatalf("akses dashboard tanpa login = %d, Location %q", response.Code, response.Header().Get("Location"))
	}
	cookieResponse := httptest.NewRecorder()
	if _, err := app.sessions.Set(cookieResponse, model.User{ID: 1, Name: "Pemilik"}); err != nil {
		t.Fatal(err)
	}
	request = httptest.NewRequest(http.MethodGet, "/route-tidak-ada", nil)
	request.AddCookie(cookieResponse.Result().Cookies()[0])
	response = httptest.NewRecorder()
	app.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("route yang tidak dikenal menghasilkan %d; ingin 404", response.Code)
	}
}

func TestParseQuantityUsesHundredths(t *testing.T) {
	tests := map[string]int64{"2.50": 250, "0,25": 25, "1": 100}
	for raw, want := range tests {
		got, err := parseQuantity(raw)
		if err != nil || got != want {
			t.Errorf("parseQuantity(%q) = %d, %v; want %d", raw, got, err, want)
		}
	}
	for _, raw := range []string{"", "1.001", "10000", "1..2"} {
		if _, err := parseQuantity(raw); err == nil {
			t.Errorf("parseQuantity(%q) harus ditolak", raw)
		}
	}
}

func TestFormatMoneyGroupsNegativeAndPositiveRupiah(t *testing.T) {
	tests := map[int64]string{
		0:      "Rp0",
		500:    "Rp500",
		10000:  "Rp10.000",
		-500:   "Rp-500",
		-10000: "Rp-10.000",
	}
	for amount, want := range tests {
		if got := formatMoney(amount); got != want {
			t.Errorf("formatMoney(%d) = %q; want %q", amount, got, want)
		}
	}
}

func TestPageTemplatesRenderWithExpectedViewData(t *testing.T) {
	app, err := newTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	customerOrders := struct {
		Customer model.Customer
		Orders   []model.Order
	}{}
	data := map[string]any{
		"login":           struct{ CSRF string }{CSRF: "token"},
		"error":           nil,
		"dashboard":       model.Dashboard{},
		"reports":         reportPage{Period: "weekly", Reports: model.Reports{}},
		"expenses":        expensePage{From: "2026-11-01", To: "2026-11-28", DateInput: "2026-11-28"},
		"orders":          orderListPage{},
		"order_form":      newOrderPage{},
		"order_detail":    model.Order{},
		"receipt":         model.Order{},
		"label":           model.Order{},
		"customers":       customerPage{},
		"customer_form":   customerForm{},
		"customer_orders": customerOrders,
		"services":        servicePage{},
		"service_form":    serviceForm{Service: model.Service{}},
		"machines":        machinePage{},
		"machine_form":    machineForm{Machine: model.Machine{}},
	}
	for name, pageData := range data {
		t.Run(name, func(t *testing.T) {
			var output bytes.Buffer
			err := app.templates[name].ExecuteTemplate(&output, "base", PageData{
				Title: name, User: model.User{ID: 1}, Data: pageData, Today: "2026-11-28",
			})
			if err != nil {
				t.Fatal(err)
			}
			if output.Len() == 0 {
				t.Fatal("template menghasilkan response kosong")
			}
		})
	}
}

func TestOperationalTemplatesRenderWithPopulatedData(t *testing.T) {
	app, err := newTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.November, 28, 0, 0, 0, 0, time.UTC)
	order := model.Order{
		ID: 1, Number: "VL-261128-001", CustomerID: 2, CustomerName: "Pelanggan",
		CreatedAt: now, EstimatedAt: now.AddDate(0, 0, 3), Total: 10000, Paid: 4000,
		Status: "Dicuci", Items: []model.OrderItem{{ServiceName: "Cuci Setrika", Unit: "kg", Quantity: 2, Price: 5000, Subtotal: 10000}},
		Payments: []model.Payment{{PaidAt: now, Method: "Tunai", Amount: 4000}},
	}
	paidDate := now
	cases := map[string]any{
		"dashboard": model.Dashboard{IncomeToday: 4000, Unfinished: 1, RecentOrders: []model.Order{order}},
		"reports": reportPage{Period: "custom", Reports: model.Reports{
			From: "2026-11-01", To: "2026-11-28",
			Summary:           model.ReportSummary{Income: 4000, CashIncome: 4000, Net: 4000},
			Payments:          []model.PaymentReport{{Date: paidDate, OrderNumber: order.Number, CustomerName: order.CustomerName, Method: "Tunai", Amount: 4000}},
			ExpenseCategories: []model.ExpenseCategoryReport{{Category: "Servis Mesin", Count: 1, Total: 1000}},
			Services:          []model.ServiceReport{{Name: "Cuci Setrika", Unit: "kg", Quantity: 2, Revenue: 10000}},
			Outstanding:       []model.OutstandingReport{{Order: order, Services: "Cuci Setrika"}},
			Customers:         []model.CustomerReport{{Name: "Pelanggan", OrderCount: 1, Spent: 10000, LastOrder: now}},
			Machines:          []model.MachineReport{{Name: "Mesin 1", PurchasePrice: 10000, ServiceCount: 1, ServiceTotal: 1000, CanEvaluate: true, ServiceRatio: 10, Recommendation: "Layak diservis"}},
		}},
		"expenses": expensePage{
			Categories: []model.ExpenseCategory{{ID: 4, Name: "Servis Mesin"}},
			Machines:   []model.Machine{{ID: 1, Name: "Mesin 1"}},
			Expenses:   []model.Expense{{Category: "Servis Mesin", MachineName: "Mesin 1", Date: now, Description: "Servis", Amount: 1000}},
			From:       "2026-11-01", To: "2026-11-28", DateInput: "2026-11-28",
			Form: model.Expense{CategoryID: 4, MachineID: 1},
		},
		"order_detail": order,
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			var output bytes.Buffer
			if err := app.templates[name].ExecuteTemplate(&output, "base", PageData{
				Title: name, User: model.User{ID: 1}, Data: data, Today: "2026-11-28",
			}); err != nil {
				t.Fatal(err)
			}
			if output.Len() == 0 {
				t.Fatal("template menghasilkan response kosong")
			}
		})
	}
	var detail bytes.Buffer
	if err := app.templates["order_detail"].ExecuteTemplate(&detail, "base", PageData{
		Title: "Detail", User: model.User{ID: 1}, Data: order, Today: "2026-11-28",
	}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(detail.String(), `value="6000"`) {
		t.Fatal("nilai pembayaran awal harus sama dengan sisa tagihan")
	}
	if !strings.Contains(detail.String(), `class="status status-washing"`) ||
		!strings.Contains(detail.String(), `class="status status-partial"`) {
		t.Fatal("status order dan pembayaran harus memiliki penanda visual berbeda")
	}
}

func TestReportDateRange(t *testing.T) {
	today := helper.BusinessDate(time.Now())
	for _, period := range []string{"daily", "weekly", "monthly"} {
		from, to, err := reportDateRange(period, "", "")
		if err != nil || from == "" || to == "" || from > to {
			t.Errorf("reportDateRange(%q) = %q, %q, %v", period, from, to, err)
		}
	}
	expectedWeekStart := today.AddDate(0, 0, -(int(today.Weekday())+6)%7).Format("2006-01-02")
	if from, _, _ := reportDateRange("weekly", "", ""); from != expectedWeekStart {
		t.Errorf("awal minggu = %s; want %s", from, expectedWeekStart)
	}
	if _, _, err := reportDateRange("custom", "2026-11-29", "2026-11-28"); err == nil {
		t.Fatal("rentang khusus terbalik harus ditolak")
	}
	if _, _, err := reportDateRange("unknown", "", ""); err == nil {
		t.Fatal("periode tidak dikenal harus ditolak")
	}
}

func TestExpenseDateRange(t *testing.T) {
	today := helper.BusinessDate(time.Now())
	from, to, err := expenseDateRange("", "")
	if err != nil {
		t.Fatalf("rentang pengeluaran default: %v", err)
	}
	expectedFrom := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location()).Format("2006-01-02")
	if from != expectedFrom || to != today.Format("2006-01-02") {
		t.Fatalf("rentang default = %q sampai %q; ingin %q sampai %q", from, to, expectedFrom, today.Format("2006-01-02"))
	}
	from, to, err = expenseDateRange("2026-11-01", "2026-11-28")
	if err != nil || from != "2026-11-01" || to != "2026-11-28" {
		t.Fatalf("rentang khusus = %q sampai %q, %v", from, to, err)
	}
	for _, test := range []struct {
		from string
		to   string
	}{
		{"2026-02-30", "2026-03-01"},
		{"2026-11-29", "2026-11-28"},
		{"", "2026-11-28"},
	} {
		if _, _, err := expenseDateRange(test.from, test.to); err == nil {
			t.Errorf("rentang %q sampai %q harus ditolak", test.from, test.to)
		}
	}
}

func TestLoginPageRendersCredentialFieldsWithoutLoginCSRF(t *testing.T) {
	app, err := newTestApp(t)
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	app.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/login", nil))
	if response.Code != http.StatusOK ||
		!strings.Contains(response.Body.String(), `name="username"`) ||
		!strings.Contains(response.Body.String(), `name="password"`) ||
		strings.Contains(response.Body.String(), `name="csrf"`) {
		t.Fatalf("halaman login gagal dirender: status %d, body %s", response.Code, response.Body.String())
	}
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == "vanessa_login_csrf" {
			t.Fatal("form login tidak seharusnya membuat cookie CSRF terpisah")
		}
	}
}

func newTestApp(t *testing.T) (*App, error) {
	t.Helper()
	return New(nil, nil, nil, nil, nil, middleware.NewSessionManager([]byte(strings.Repeat("x", 32)), false),
		"../../templates", "../../static", "")
}
