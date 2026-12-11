package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/caesar-john/vanessa-laundry-project/internal/helper"
	"github.com/caesar-john/vanessa-laundry-project/internal/model"
	"github.com/caesar-john/vanessa-laundry-project/internal/repository"
	"github.com/caesar-john/vanessa-laundry-project/internal/service"
)

type expensePage struct {
	Categories []model.ExpenseCategory
	Machines   []model.Machine
	Expenses   []model.Expense
	From       string
	To         string
	DateInput  string
	Form       model.Expense
}

type reportPage struct {
	Period    string
	Threshold int64
	Reports   model.Reports
}

func (a *App) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	today := helper.BusinessDate(time.Now())
	dashboard, err := a.insights.Dashboard(r.Context(), today.Format("2006-01-02"))
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	a.render(w, r, "dashboard", "Dasbor", dashboard, "", http.StatusOK)
}

func (a *App) recordPayment(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	order, err := a.orders.Detail(r.Context(), id)
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	if err := r.ParseForm(); err != nil {
		a.render(w, r, "order_detail", "Detail Order", order, "Form pembayaran tidak dapat dibaca.", http.StatusBadRequest)
		return
	}
	amount, err := parseMoney(r.FormValue("amount"))
	if err != nil {
		a.render(w, r, "order_detail", "Detail Order", order, "Jumlah pembayaran tidak valid.", http.StatusBadRequest)
		return
	}
	note := strings.TrimSpace(r.FormValue("note"))
	today := helper.BusinessDate(time.Now())
	date, method := r.FormValue("date"), r.FormValue("method")
	balance := helper.RemainingBalance(order.Total, order.Paid)
	if err := service.ValidatePayment(date, method, amount, note, balance, today); err != nil {
		a.render(w, r, "order_detail", "Detail Order", order, paymentValidationMessage(err), http.StatusBadRequest)
		return
	}
	err = a.orders.RecordPayment(r.Context(), repository.PaymentInput{
		OrderID: id, UserID: userFromRequest(r).ID, Date: date, Method: method, Amount: amount, Note: note,
	})
	if errors.Is(err, repository.ErrPaymentExceedsBalance) {
		latest, loadErr := a.orders.Detail(r.Context(), id)
		if loadErr != nil {
			a.pageError(w, r, loadErr)
			return
		}
		a.render(w, r, "order_detail", "Detail Order", latest,
			"Tagihan telah berubah; pembayaran tidak boleh melebihi sisa tagihan terbaru.", http.StatusConflict)
		return
	}
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	http.Redirect(w, r, "/orders/"+strconv.FormatInt(id, 10)+"?success=payment", http.StatusSeeOther)
}

func paymentValidationMessage(err error) string {
	switch {
	case errors.Is(err, service.ErrPaymentExceedsBalance):
		return "Jumlah pembayaran tidak boleh melebihi sisa tagihan."
	case errors.Is(err, service.ErrInvalidPayment):
		return "Tanggal, metode, jumlah, atau catatan pembayaran tidak valid."
	default:
		return err.Error()
	}
}

func (a *App) expensePage(w http.ResponseWriter, r *http.Request) {
	from, to, err := expenseDateRange(r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		defaultFrom, defaultTo, _ := expenseDateRange("", "")
		data, loadErr := a.loadExpensePage(r, defaultFrom, defaultTo, model.Expense{})
		if loadErr != nil {
			a.pageError(w, r, loadErr)
			return
		}
		a.render(w, r, "expenses", "Pengeluaran", data, err.Error(), http.StatusBadRequest)
		return
	}
	data, err := a.loadExpensePage(r, from, to, model.Expense{})
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	a.render(w, r, "expenses", "Pengeluaran", data, "", http.StatusOK)
}

func (a *App) createExpense(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.render(w, r, "expenses", "Pengeluaran", expensePage{}, "Form pengeluaran tidak dapat dibaca.", http.StatusBadRequest)
		return
	}
	dateValue := r.FormValue("date")
	form := model.Expense{
		Description: strings.TrimSpace(r.FormValue("description")),
	}
	form.Date, _ = time.Parse("2006-01-02", dateValue)
	categoryID, categoryErr := strconv.ParseInt(r.FormValue("category_id"), 10, 64)
	machineID := int64(0)
	machineErr := error(nil)
	if rawMachineID := strings.TrimSpace(r.FormValue("machine_id")); rawMachineID != "" {
		machineID, machineErr = strconv.ParseInt(rawMachineID, 10, 64)
	}
	amount, amountErr := parseMoney(r.FormValue("amount"))
	form.CategoryID, form.MachineID, form.Amount = categoryID, machineID, amount
	from, to, rangeErr := expenseDateRange(r.FormValue("from"), r.FormValue("to"))
	if rangeErr != nil {
		defaultFrom, defaultTo, _ := expenseDateRange("", "")
		a.renderExpenseError(w, r, defaultFrom, defaultTo, form, rangeErr.Error(), dateValue)
		return
	}
	if categoryErr != nil || machineErr != nil || amountErr != nil {
		a.renderExpenseError(w, r, from, to, form,
			"Kategori, mesin, atau nominal pengeluaran tidak valid.", dateValue)
		return
	}
	categories, err := a.expenses.Categories(r.Context())
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	categoryName := ""
	for _, category := range categories {
		if category.ID == categoryID {
			categoryName = category.Name
			break
		}
	}
	today := helper.BusinessDate(time.Now())
	if err := service.ValidateExpense(dateValue, categoryID, machineID, amount,
		form.Description, categoryName, today); err != nil {
		a.renderExpenseError(w, r, from, to, form, err.Error(), dateValue)
		return
	}
	if err := a.expenses.Create(r.Context(), repository.ExpenseInput{
		CategoryID: categoryID, MachineID: machineID, UserID: userFromRequest(r).ID,
		Date: dateValue, Description: form.Description, Amount: amount,
	}); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			a.renderExpenseError(w, r, from, to, form, "Kategori atau mesin tidak ditemukan.", dateValue)
			return
		}
		a.pageError(w, r, err)
		return
	}
	http.Redirect(w, r, "/expenses?from="+from+"&to="+to+"&success=expense", http.StatusSeeOther)
}

func (a *App) renderExpenseError(w http.ResponseWriter, r *http.Request, from, to string,
	form model.Expense, message string, dateInput ...string) {
	data, err := a.loadExpensePage(r, from, to, form)
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	if len(dateInput) > 0 {
		data.DateInput = dateInput[0]
	}
	a.render(w, r, "expenses", "Pengeluaran", data, message, http.StatusBadRequest)
}

func (a *App) loadExpensePage(r *http.Request, from, to string, form model.Expense) (expensePage, error) {
	categories, err := a.expenses.Categories(r.Context())
	if err != nil {
		return expensePage{}, err
	}
	machines, err := a.master.Machines(r.Context())
	if err != nil {
		return expensePage{}, err
	}
	expenses, err := a.expenses.List(r.Context(), from, to)
	if err != nil {
		return expensePage{}, err
	}
	dateInput := helper.BusinessDate(time.Now()).Format("2006-01-02")
	if !form.Date.IsZero() {
		dateInput = form.Date.Format("2006-01-02")
	}
	return expensePage{Categories: categories, Machines: machines, Expenses: expenses,
		From: from, To: to, DateInput: dateInput, Form: form}, nil
}

func expenseDateRange(from, to string) (string, string, error) {
	today := helper.BusinessDate(time.Now())
	if from == "" && to == "" {
		start := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
		return start.Format("2006-01-02"), today.Format("2006-01-02"), nil
	}
	if !validISODate(from) {
		return from, to, errors.New("tanggal awal periode tidak valid")
	}
	if !validISODate(to) {
		return from, to, errors.New("tanggal akhir periode tidak valid")
	}
	if from > to {
		return from, to, errors.New("tanggal awal periode tidak boleh setelah tanggal akhir")
	}
	return from, to, nil
}

func (a *App) reportPage(w http.ResponseWriter, r *http.Request) {
	period := r.URL.Query().Get("period")
	if period == "" {
		period = "weekly"
	}
	threshold := helper.DefaultMachineServiceThreshold
	if rawThreshold := r.URL.Query().Get("threshold"); rawThreshold != "" {
		parsed, err := strconv.ParseInt(rawThreshold, 10, 64)
		if err != nil {
			a.render(w, r, "reports", "Laporan",
				reportPage{Period: period, Threshold: threshold},
				"Ambang biaya servis tidak valid.", http.StatusBadRequest)
			return
		}
		threshold = parsed
	}
	if err := service.ValidateMachineServiceThreshold(threshold); err != nil {
		a.render(w, r, "reports", "Laporan",
			reportPage{Period: period, Threshold: threshold}, err.Error(), http.StatusBadRequest)
		return
	}
	from, to, err := reportDateRange(period, r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		a.render(w, r, "reports", "Laporan", reportPage{Period: period, Threshold: threshold},
			err.Error(), http.StatusBadRequest)
		return
	}
	reports, err := a.insights.Reports(r.Context(), from, to, threshold)
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	a.render(w, r, "reports", "Laporan",
		reportPage{Period: period, Threshold: threshold, Reports: reports}, "", http.StatusOK)
}

func reportDateRange(period, from, to string) (string, string, error) {
	today := helper.BusinessDate(time.Now())
	if period == "custom" {
		if !validISODate(from) {
			return from, to, errors.New("tanggal awal laporan tidak valid")
		}
		if !validISODate(to) {
			return from, to, errors.New("tanggal akhir laporan tidak valid")
		}
		if from > to {
			return from, to, errors.New("tanggal awal laporan tidak boleh setelah tanggal akhir")
		}
		return from, to, nil
	}
	switch period {
	case "daily":
		return today.Format("2006-01-02"), today.Format("2006-01-02"), nil
	case "weekly":
		start := today.AddDate(0, 0, -(int(today.Weekday())+6)%7)
		end := start.AddDate(0, 0, 6)
		return start.Format("2006-01-02"), end.Format("2006-01-02"), nil
	case "monthly":
		start := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
		end := start.AddDate(0, 1, -1)
		return start.Format("2006-01-02"), end.Format("2006-01-02"), nil
	default:
		return "", "", errors.New("periode laporan tidak valid")
	}
}

func validISODate(value string) bool {
	parsed, err := time.Parse("2006-01-02", value)
	return err == nil && parsed.Format("2006-01-02") == value
}
