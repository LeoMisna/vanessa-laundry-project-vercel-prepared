package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/caesar-john/vanessa-laundry-project/internal/helper"
	"github.com/caesar-john/vanessa-laundry-project/internal/model"
	"github.com/caesar-john/vanessa-laundry-project/internal/repository"
	"github.com/caesar-john/vanessa-laundry-project/internal/service"
)

type orderListPage struct {
	Orders []model.Order
	Search string
	Status string
	From   string
	To     string
}

type newOrderPage struct {
	Customers []model.Customer
	Services  []model.Service
}

func (a *App) orderList(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	search, status, from, to := strings.TrimSpace(query.Get("q")), query.Get("status"), query.Get("from"), query.Get("to")
	if status != "" && !validOrderStatus(status) {
		a.render(w, r, "orders", "Daftar Order", orderListPage{
			Search: search, Status: status, From: from, To: to,
		}, "Status filter tidak valid.", http.StatusBadRequest)
		return
	}
	for _, value := range []string{from, to} {
		if value != "" {
			if _, err := time.Parse("2006-01-02", value); err != nil {
				a.render(w, r, "orders", "Daftar Order", orderListPage{
					Search: search, Status: status, From: from, To: to,
				}, "Rentang tanggal tidak valid.", http.StatusBadRequest)
				return
			}
		}
	}
	orders, err := a.orders.List(r.Context(), search, status, from, to)
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	a.render(w, r, "orders", "Daftar Order", orderListPage{
		Orders: orders, Search: search, Status: status, From: from, To: to,
	}, "", http.StatusOK)
}

func (a *App) newOrderForm(w http.ResponseWriter, r *http.Request) {
	customers, err := a.master.Customers(r.Context(), "")
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	services, err := a.master.Services(r.Context(), false)
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	a.render(w, r, "order_form", "Order Baru", newOrderPage{
		Customers: customers, Services: services,
	}, "", http.StatusOK)
}

func (a *App) createOrder(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		a.renderOrderForm(w, r, "Form order tidak dapat dibaca.", http.StatusBadRequest)
		return
	}
	customerID, err := strconv.ParseInt(r.FormValue("customer_id"), 10, 64)
	if err != nil {
		customerID = 0
	}
	var customer *model.Customer
	if customerID == 0 && strings.TrimSpace(r.FormValue("customer_name")) != "" {
		customer = &model.Customer{
			Name:    strings.TrimSpace(r.FormValue("customer_name")),
			Phone:   strings.TrimSpace(r.FormValue("customer_phone")),
			Address: strings.TrimSpace(r.FormValue("customer_address")),
			Note:    strings.TrimSpace(r.FormValue("customer_note")),
		}
	}
	serviceIDs, quantities := r.Form["service_id"], r.Form["quantity"]
	items := make([]repository.SelectedItem, 0, len(serviceIDs))
	for i, serviceID := range serviceIDs {
		if strings.TrimSpace(serviceID) == "" && (i >= len(quantities) || strings.TrimSpace(quantities[i]) == "") {
			continue
		}
		id, parseErr := strconv.ParseInt(serviceID, 10, 64)
		if parseErr != nil || i >= len(quantities) {
			err = errors.New("pilihan layanan atau jumlah tidak valid")
			break
		}
		quantity, parseErr := parseQuantity(quantities[i])
		if parseErr != nil {
			err = parseErr
			break
		}
		items = append(items, repository.SelectedItem{ServiceID: id, QuantityHundredths: quantity})
	}
	delivery, deliveryAddress, note := r.FormValue("delivery"), strings.TrimSpace(r.FormValue("delivery_address")), strings.TrimSpace(r.FormValue("note"))
	if err == nil {
		err = service.ValidateOrder(customerID, customer, delivery, deliveryAddress, note, items)
	}
	if err != nil {
		a.renderOrderForm(w, r, err.Error(), http.StatusBadRequest)
		return
	}

	input := repository.CreateOrderInput{
		CustomerID: customerID, NewCustomer: customer, UserID: userFromRequest(r).ID,
		Delivery: delivery, DeliveryAddr: deliveryAddress, Note: note, Items: items,
	}
	id, err := a.orders.Create(r.Context(), input)
	if err != nil {
		if errors.Is(err, repository.ErrInvalidOrder) || errors.Is(err, repository.ErrInactiveService) {
			a.renderOrderForm(w, r, err.Error(), http.StatusBadRequest)
			return
		}
		if errors.Is(err, repository.ErrOrderNumberExhausted) {
			a.renderOrderForm(w, r, err.Error(), http.StatusConflict)
			return
		}
		a.pageError(w, r, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/orders/%d?success=order", id), http.StatusSeeOther)
}

func (a *App) renderOrderForm(w http.ResponseWriter, r *http.Request, message string, status int) {
	customers, customerErr := a.master.Customers(r.Context(), "")
	services, serviceErr := a.master.Services(r.Context(), false)
	if customerErr != nil || serviceErr != nil {
		a.pageError(w, r, errors.Join(customerErr, serviceErr))
		return
	}
	a.render(w, r, "order_form", "Order Baru", newOrderPage{
		Customers: customers, Services: services,
	}, message, status)
}

func (a *App) orderDetail(w http.ResponseWriter, r *http.Request) {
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
	a.render(w, r, "order_detail", "Detail Order", order, "", http.StatusOK)
}

func (a *App) receipt(w http.ResponseWriter, r *http.Request) {
	a.orderDocument(w, r, "receipt", "Nota")
}

func (a *App) label(w http.ResponseWriter, r *http.Request) {
	a.orderDocument(w, r, "label", "Label Cucian")
}

func (a *App) orderDocument(w http.ResponseWriter, r *http.Request, page, title string) {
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
	a.render(w, r, page, title+" "+order.Number, order, "", http.StatusOK)
}

func (a *App) advanceOrder(w http.ResponseWriter, r *http.Request) {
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
	next, err := helper.NextOrderStatus(order.Status)
	if err != nil {
		a.render(w, r, "order_detail", "Detail Order", order, err.Error(), http.StatusConflict)
		return
	}
	if r.FormValue("next_status") != next {
		http.Error(w, "Transisi status tidak valid.", http.StatusBadRequest)
		return
	}
	if err := a.orders.AdvanceStatus(r.Context(), id, userFromRequest(r).ID, next); err != nil {
		if errors.Is(err, repository.ErrInvalidTransition) {
			latest, loadErr := a.orders.Detail(r.Context(), id)
			if loadErr != nil {
				a.pageError(w, r, loadErr)
				return
			}
			a.render(w, r, "order_detail", "Detail Order", latest,
				"Status order telah berubah. Periksa riwayat terbaru sebelum melanjutkan.", http.StatusConflict)
			return
		}
		a.pageError(w, r, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/orders/%d?success=status", id), http.StatusSeeOther)
}

func parseQuantity(value string) (int64, error) {
	value = strings.TrimSpace(strings.ReplaceAll(value, ",", "."))
	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" {
		return 0, errors.New("jumlah layanan harus berupa angka dengan maksimal dua desimal")
	}
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || whole > 9999 {
		return 0, errors.New("jumlah layanan berada di luar batas")
	}
	fraction := ""
	if len(parts) == 2 {
		fraction = parts[1]
		if len(fraction) == 0 || len(fraction) > 2 {
			return 0, errors.New("jumlah layanan harus memakai maksimal dua angka desimal")
		}
	}
	if len(fraction) == 1 {
		fraction += "0"
	}
	var decimal int64
	if fraction != "" {
		decimal, err = strconv.ParseInt(fraction, 10, 64)
		if err != nil {
			return 0, errors.New("jumlah layanan tidak valid")
		}
	}
	return whole*100 + decimal, nil
}

func validOrderStatus(status string) bool {
	switch status {
	case "Diterima", "Dicuci", "Dijemur/Disetrika", "Siap Diambil/Diantar", "Selesai":
		return true
	default:
		return false
	}
}
