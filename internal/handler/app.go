package handler

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/caesar-john/vanessa-laundry-project/internal/helper"
	"github.com/caesar-john/vanessa-laundry-project/internal/middleware"
	"github.com/caesar-john/vanessa-laundry-project/internal/model"
	"github.com/caesar-john/vanessa-laundry-project/internal/repository"
	"github.com/caesar-john/vanessa-laundry-project/internal/service"
)

type App struct {
	auth          *service.Auth
	master        *repository.Master
	orders        *repository.Orders
	expenses      *repository.Expenses
	insights      *repository.Insights
	sessions      *middleware.SessionManager
	templates     map[string]*template.Template
	staticDir     string
	businessPhone string
}

type PageData struct {
	Title         string
	User          model.User
	CSRF          string
	Error         string
	Success       string
	Data          any
	BusinessPhone string
	Path          string
	Today         string
}

func New(auth *service.Auth, master *repository.Master, orders *repository.Orders,
	expenses *repository.Expenses, insights *repository.Insights,
	sessions *middleware.SessionManager, templateDir, staticDir, businessPhone string) (*App, error) {
	base, err := template.New("base").Funcs(template.FuncMap{
		"money": formatMoney,
		"date": func(value time.Time) string {
			if value.IsZero() {
				return "-"
			}
			return value.Format("02-01-2006")
		},
		"dateString": func(value string) string {
			parsed, err := time.Parse("2006-01-02", value)
			if err != nil {
				return value
			}
			return parsed.Format("02-01-2006")
		},
		"add": func(left, right int) int {
			return left + right
		},
		"paymentStatus": func(order model.Order) string {
			return helper.PaymentStatus(order.Total, order.Paid)
		},
		"paymentStatusClass": func(order model.Order) string {
			switch helper.PaymentStatus(order.Total, order.Paid) {
			case "Belum Bayar":
				return "status-unpaid"
			case "Sebagian":
				return "status-partial"
			default:
				return "status-paid"
			}
		},
		"orderStatusClass": func(status string) string {
			switch status {
			case "Diterima":
				return "status-received"
			case "Dicuci":
				return "status-washing"
			case "Dijemur/Disetrika":
				return "status-finishing"
			case "Siap Diambil/Diantar":
				return "status-ready"
			case "Selesai":
				return "status-complete"
			default:
				return ""
			}
		},
		"nextStatus": func(status string) string {
			next, err := nextOrderStatus(status)
			if err != nil {
				return ""
			}
			return next
		},
		"remaining": func(order model.Order) int64 {
			return helper.RemainingBalance(order.Total, order.Paid)
		},
		"navCurrent": func(path, target string) bool {
			if target == "/" {
				return path == target
			}
			return strings.HasPrefix(path, target)
		},
	}).ParseFiles(filepath.Join(templateDir, "layouts", "base.html"))
	if err != nil {
		return nil, fmt.Errorf("muat layout: %w", err)
	}
	pages := []string{"login", "error", "dashboard", "reports", "expenses", "orders", "order_form",
		"order_detail", "receipt", "label", "customers", "customer_form", "customer_orders",
		"services", "service_form", "machines", "machine_form"}
	templates := make(map[string]*template.Template, len(pages))
	for _, name := range pages {
		page, err := base.Clone()
		if err != nil {
			return nil, fmt.Errorf("siapkan template %s: %w", name, err)
		}
		if _, err := page.ParseFiles(filepath.Join(templateDir, "pages", name+".html")); err != nil {
			return nil, fmt.Errorf("muat template %s: %w", name, err)
		}
		templates[name] = page
	}
	return &App{
		auth: auth, master: master, orders: orders, expenses: expenses, insights: insights, sessions: sessions,
		templates: templates, staticDir: staticDir, businessPhone: businessPhone,
	}, nil
}

func (a *App) Handler() http.Handler {
	public := http.NewServeMux()
	public.HandleFunc("GET /login", a.loginForm)
	public.HandleFunc("POST /login", a.login)
	public.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir(a.staticDir))))

	protected := http.NewServeMux()
	protected.HandleFunc("GET /", a.home)
	protected.HandleFunc("POST /logout", a.logout)
	protected.HandleFunc("GET /reports", a.reportPage)
	protected.HandleFunc("GET /expenses", a.expensePage)
	protected.HandleFunc("POST /expenses", a.createExpense)
	protected.HandleFunc("GET /orders", a.orderList)
	protected.HandleFunc("GET /orders/new", a.newOrderForm)
	protected.HandleFunc("POST /orders", a.createOrder)
	protected.HandleFunc("GET /orders/{id}", a.orderDetail)
	protected.HandleFunc("GET /orders/{id}/receipt", a.receipt)
	protected.HandleFunc("GET /orders/{id}/label", a.label)
	protected.HandleFunc("POST /orders/{id}/status", a.advanceOrder)
	protected.HandleFunc("POST /orders/{id}/payments", a.recordPayment)
	protected.HandleFunc("GET /customers", a.customerList)
	protected.HandleFunc("GET /customers/new", a.customerNewForm)
	protected.HandleFunc("POST /customers", a.customerCreate)
	protected.HandleFunc("GET /customers/{id}/edit", a.customerEditForm)
	protected.HandleFunc("POST /customers/{id}", a.customerUpdate)
	protected.HandleFunc("GET /customers/{id}/orders", a.customerOrders)
	protected.HandleFunc("GET /services", a.serviceList)
	protected.HandleFunc("GET /services/new", a.serviceNewForm)
	protected.HandleFunc("POST /services", a.serviceCreate)
	protected.HandleFunc("GET /services/{id}/edit", a.serviceEditForm)
	protected.HandleFunc("POST /services/{id}", a.serviceUpdate)
	protected.HandleFunc("GET /machines", a.machineList)
	protected.HandleFunc("GET /machines/new", a.machineNewForm)
	protected.HandleFunc("POST /machines", a.machineCreate)
	protected.HandleFunc("GET /machines/{id}/edit", a.machineEditForm)
	protected.HandleFunc("POST /machines/{id}", a.machineUpdate)

	authenticated := a.sessions.RequireAuthentication(a.sessions.RequireCSRF(protected))
	mux := http.NewServeMux()
	mux.Handle("/login", public)
	mux.Handle("/static/", public)
	mux.Handle("/", authenticated)
	return securityHeaders(mux)
}

func (a *App) render(w http.ResponseWriter, r *http.Request, page, title string, data any, errMsg string, status int) {
	session, _ := middleware.SessionFromContext(r.Context())
	successMessages := map[string]string{
		"payment":  "Pembayaran berhasil dicatat.",
		"expense":  "Pengeluaran berhasil dicatat.",
		"status":   "Status order berhasil diperbarui.",
		"order":    "Order berhasil dibuat.",
		"customer": "Data pelanggan berhasil disimpan.",
		"service":  "Data layanan berhasil disimpan.",
		"machine":  "Data mesin berhasil disimpan.",
	}
	view := PageData{
		Title: title, User: session.User, CSRF: session.CSRF,
		Error: errMsg, Success: successMessages[r.URL.Query().Get("success")],
		Data: data, BusinessPhone: a.businessPhone, Path: r.URL.Path,
		Today: helper.BusinessDate(time.Now()).Format("2006-01-02"),
	}
	var output bytes.Buffer
	if err := a.templates[page].ExecuteTemplate(&output, "base", view); err != nil {
		log.Printf("render template %s: %v", page, err)
		http.Error(w, "Gagal menampilkan halaman.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if _, err := output.WriteTo(w); err != nil {
		log.Printf("write response %s: %v", page, err)
	}
}

func formatMoney(amount int64) string {
	raw := strconv.FormatInt(amount, 10)
	negative := strings.HasPrefix(raw, "-")
	if negative {
		raw = raw[1:]
	}
	for i := len(raw) - 3; i > 0; i -= 3 {
		raw = raw[:i] + "." + raw[i:]
	}
	if negative {
		raw = "-" + raw
	}
	return "Rp" + raw
}

func (a *App) renderLogin(w http.ResponseWriter, r *http.Request, errorMessage string) {
	data := struct {
		Error string
	}{Error: errorMessage}
	var output bytes.Buffer
	if err := a.templates["login"].ExecuteTemplate(&output, "base", PageData{
		Title: "Masuk", Data: data, Error: errorMessage,
	}); err != nil {
		log.Printf("render login: %v", err)
		http.Error(w, "Gagal menampilkan halaman login.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	if _, err := output.WriteTo(w); err != nil {
		log.Printf("write login response: %v", err)
	}
}

func (a *App) pageError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound), errors.Is(err, sql.ErrNoRows):
		http.NotFound(w, r)
	default:
		log.Printf("request %s %s: %v", r.Method, r.URL.Path, err)
		a.render(w, r, "error", "Terjadi kesalahan", nil,
			"Permintaan tidak dapat diproses. Silakan coba kembali.", http.StatusInternalServerError)
	}
}

func parseID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("id tidak valid")
	}
	return id, nil
}

func userFromRequest(r *http.Request) model.User {
	session, _ := middleware.SessionFromContext(r.Context())
	return session.User
}

func nextOrderStatus(status string) (string, error) {
	return helper.NextOrderStatus(status)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self'; script-src 'self'; img-src 'self' data:; form-action 'self'; frame-ancestors 'none'; base-uri 'self'")
		next.ServeHTTP(w, r)
	})
}

func parseMoney(value string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, errors.New("angka wajib diisi")
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return 0, errors.New("angka tidak valid")
		}
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, errors.New("angka berada di luar batas")
	}
	return parsed, nil
}
