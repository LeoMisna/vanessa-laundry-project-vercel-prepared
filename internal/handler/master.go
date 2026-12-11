package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/caesar-john/vanessa-laundry-project/internal/model"
	"github.com/caesar-john/vanessa-laundry-project/internal/service"
)

type customerPage struct {
	Customers []model.Customer
	Search    string
}

type customerForm struct {
	Customer model.Customer
	Editing  bool
}

type servicePage struct {
	Services []model.Service
}

type serviceForm struct {
	Service    model.Service
	Editing    bool
	Categories []string
}

type machinePage struct {
	Machines []model.Machine
}

type machineForm struct {
	Machine model.Machine
	Editing bool
}

func (a *App) customerList(w http.ResponseWriter, r *http.Request) {
	search := strings.TrimSpace(r.URL.Query().Get("q"))
	customers, err := a.master.Customers(r.Context(), search)
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	a.render(w, r, "customers", "Pelanggan", customerPage{Customers: customers, Search: search}, "", http.StatusOK)
}

func (a *App) customerNewForm(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, "customer_form", "Pelanggan Baru", customerForm{}, "", http.StatusOK)
}

func (a *App) customerEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	customer, err := a.master.Customer(r.Context(), id)
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	a.render(w, r, "customer_form", "Ubah Pelanggan", customerForm{Customer: customer, Editing: true}, "", http.StatusOK)
}

func (a *App) customerCreate(w http.ResponseWriter, r *http.Request) {
	var item model.Customer
	item.Name, item.Phone = strings.TrimSpace(r.FormValue("name")), strings.TrimSpace(r.FormValue("phone"))
	item.Address, item.Note = strings.TrimSpace(r.FormValue("address")), strings.TrimSpace(r.FormValue("note"))
	if err := service.ValidateCustomer(item); err != nil {
		a.render(w, r, "customer_form", "Pelanggan Baru", customerForm{Customer: item}, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := a.master.SaveCustomer(r.Context(), item); err != nil {
		a.pageError(w, r, err)
		return
	}
	http.Redirect(w, r, "/customers?success=customer", http.StatusSeeOther)
}

func (a *App) customerUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	item := model.Customer{ID: id, Name: strings.TrimSpace(r.FormValue("name")),
		Phone: strings.TrimSpace(r.FormValue("phone")), Address: strings.TrimSpace(r.FormValue("address")),
		Note: strings.TrimSpace(r.FormValue("note"))}
	if err := service.ValidateCustomer(item); err != nil {
		a.render(w, r, "customer_form", "Ubah Pelanggan", customerForm{Customer: item, Editing: true}, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := a.master.SaveCustomer(r.Context(), item); err != nil {
		a.pageError(w, r, err)
		return
	}
	http.Redirect(w, r, "/customers?success=customer", http.StatusSeeOther)
}

func (a *App) customerOrders(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	customer, err := a.master.Customer(r.Context(), id)
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	orders, err := a.master.CustomerOrders(r.Context(), id)
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	a.render(w, r, "customer_orders", "Riwayat Order Pelanggan", struct {
		Customer model.Customer
		Orders   []model.Order
	}{customer, orders}, "", http.StatusOK)
}

func (a *App) serviceList(w http.ResponseWriter, r *http.Request) {
	services, err := a.master.Services(r.Context(), true)
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	a.render(w, r, "services", "Layanan", servicePage{Services: services}, "", http.StatusOK)
}

func (a *App) serviceNewForm(w http.ResponseWriter, r *http.Request) {
	item := model.Service{Speed: "Reguler", Unit: "kg", Duration: 3, Active: true}
	a.render(w, r, "service_form", "Layanan Baru", serviceForm{
		Service: item, Categories: []string{"Cuci Setrika", "Cuci Kering", "Satuan", "Sepatu"},
	}, "", http.StatusOK)
}

func (a *App) serviceEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	item, err := a.master.Service(r.Context(), id)
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	a.render(w, r, "service_form", "Ubah Layanan", serviceForm{
		Service: item, Editing: true, Categories: []string{"Cuci Setrika", "Cuci Kering", "Satuan", "Sepatu"},
	}, "", http.StatusOK)
}

func (a *App) serviceCreate(w http.ResponseWriter, r *http.Request) {
	item, err := parseServiceForm(r)
	if err == nil {
		err = service.ValidateService(item)
	}
	if err != nil {
		a.render(w, r, "service_form", "Layanan Baru", serviceForm{
			Service: item, Categories: []string{"Cuci Setrika", "Cuci Kering", "Satuan", "Sepatu"},
		}, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := a.master.SaveService(r.Context(), item); err != nil {
		a.pageError(w, r, err)
		return
	}
	http.Redirect(w, r, "/services?success=service", http.StatusSeeOther)
}

func (a *App) serviceUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	item, err := parseServiceForm(r)
	item.ID = id
	if err == nil {
		err = service.ValidateService(item)
	}
	if err != nil {
		a.render(w, r, "service_form", "Ubah Layanan", serviceForm{
			Service: item, Editing: true, Categories: []string{"Cuci Setrika", "Cuci Kering", "Satuan", "Sepatu"},
		}, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := a.master.SaveService(r.Context(), item); err != nil {
		a.pageError(w, r, err)
		return
	}
	http.Redirect(w, r, "/services?success=service", http.StatusSeeOther)
}

func parseServiceForm(r *http.Request) (model.Service, error) {
	price, err := parseMoney(r.FormValue("price"))
	if err != nil {
		return model.Service{}, err
	}
	duration, err := strconv.Atoi(r.FormValue("duration"))
	if err != nil {
		return model.Service{}, errors.New("durasi harus berupa angka hari")
	}
	return model.Service{
		Name: strings.TrimSpace(r.FormValue("name")), Category: r.FormValue("category"),
		Speed: r.FormValue("speed"), Unit: r.FormValue("unit"),
		Price: price, Duration: duration, Active: r.FormValue("active") == "on",
	}, nil
}

func (a *App) machineList(w http.ResponseWriter, r *http.Request) {
	items, err := a.master.Machines(r.Context())
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	a.render(w, r, "machines", "Mesin", machinePage{Machines: items}, "", http.StatusOK)
}

func (a *App) machineNewForm(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, "machine_form", "Mesin Baru", machineForm{Machine: model.Machine{Status: "Aktif"}}, "", http.StatusOK)
}

func (a *App) machineEditForm(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	item, err := a.master.Machine(r.Context(), id)
	if err != nil {
		a.pageError(w, r, err)
		return
	}
	a.render(w, r, "machine_form", "Ubah Mesin", machineForm{Machine: item, Editing: true}, "", http.StatusOK)
}

func (a *App) machineCreate(w http.ResponseWriter, r *http.Request) {
	item, err := parseMachineForm(r)
	if err == nil {
		err = service.ValidateMachine(item)
	}
	if err != nil {
		a.render(w, r, "machine_form", "Mesin Baru", machineForm{Machine: item}, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := a.master.SaveMachine(r.Context(), item); err != nil {
		a.pageError(w, r, err)
		return
	}
	http.Redirect(w, r, "/machines?success=machine", http.StatusSeeOther)
}

func (a *App) machineUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	item, err := parseMachineForm(r)
	item.ID = id
	if err == nil {
		err = service.ValidateMachine(item)
	}
	if err != nil {
		a.render(w, r, "machine_form", "Ubah Mesin", machineForm{Machine: item, Editing: true}, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := a.master.SaveMachine(r.Context(), item); err != nil {
		a.pageError(w, r, err)
		return
	}
	http.Redirect(w, r, "/machines?success=machine", http.StatusSeeOther)
}

func parseMachineForm(r *http.Request) (model.Machine, error) {
	price, err := parseMoney(r.FormValue("price"))
	if err != nil {
		return model.Machine{}, err
	}
	var purchased time.Time
	if value := r.FormValue("purchased"); value != "" {
		purchased, err = time.Parse("2006-01-02", value)
		if err != nil {
			return model.Machine{}, errors.New("tanggal pembelian tidak valid")
		}
	}
	return model.Machine{
		Name: strings.TrimSpace(r.FormValue("name")), Purchased: purchased,
		Price: price, Status: r.FormValue("status"),
	}, nil
}
