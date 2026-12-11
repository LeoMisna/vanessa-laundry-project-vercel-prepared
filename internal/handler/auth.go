package handler

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/caesar-john/vanessa-laundry-project/internal/service"
)

func (a *App) loginForm(w http.ResponseWriter, r *http.Request) {
	a.renderLogin(w, r, "")
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Form login tidak valid.", http.StatusBadRequest)
		return
	}
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	if username == "" || len(username) > 30 || password == "" || len(password) > 72 {
		a.renderLogin(w, r, "Username atau password tidak sesuai.")
		return
	}
	user, err := a.auth.Authenticate(r.Context(), username, password)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) || errors.Is(err, sql.ErrNoRows) {
			a.renderLogin(w, r, "Username atau password tidak sesuai.")
			return
		}
		log.Printf("autentikasi gagal: %v", err)
		http.Error(w, "Autentikasi sedang tidak tersedia.", http.StatusInternalServerError)
		return
	}
	if _, err := a.sessions.Set(w, user); err != nil {
		http.Error(w, "Gagal membuat sesi login.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	a.sessions.Clear(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
