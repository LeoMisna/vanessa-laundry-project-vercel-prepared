package handler

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/caesar-john/vanessa-laundry-project/internal/middleware"
	"github.com/caesar-john/vanessa-laundry-project/internal/model"
	"github.com/caesar-john/vanessa-laundry-project/internal/repository"
	"github.com/caesar-john/vanessa-laundry-project/internal/service"
	"golang.org/x/crypto/bcrypt"
)

var authTestDriverID atomic.Uint64

type authTestDriver struct {
	username string
	hash     string
}

func (d authTestDriver) Open(string) (driver.Conn, error) {
	return authTestConn{authTestDriver: d}, nil
}

type authTestConn struct {
	authTestDriver
}

func (authTestConn) Prepare(string) (driver.Stmt, error) {
	return nil, fmt.Errorf("Prepare tidak digunakan dalam tes autentikasi")
}

func (authTestConn) Close() error { return nil }

func (authTestConn) Begin() (driver.Tx, error) {
	return nil, fmt.Errorf("Begin tidak digunakan dalam tes autentikasi")
}

func (c authTestConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	switch {
	case strings.Contains(query, "FROM pengguna WHERE username = ?"):
		if len(args) != 1 {
			return nil, fmt.Errorf("argumen query akun tidak valid")
		}
		username, _ := args[0].Value.(string)
		if username != c.username {
			return &authTestRows{columns: []string{"id", "name", "username", "password_hash"}}, nil
		}
		return &authTestRows{
			columns: []string{"id", "name", "username", "password_hash"},
			values:  []driver.Value{int64(7), "Pemilik", c.username, c.hash},
		}, nil
	case strings.Contains(query, "COALESCE((SELECT SUM(jumlah_bayar) FROM pembayaran WHERE tgl_bayar = ?), 0)"):
		return &authTestRows{
			columns: []string{"income", "expenses", "unfinished", "ready", "unpaid"},
			values:  []driver.Value{int64(0), int64(0), int64(0), int64(0), int64(0)},
		}, nil
	case strings.Contains(query, "FROM laundry_order o"):
		return &authTestRows{columns: make([]string, 17)}, nil
	default:
		return nil, fmt.Errorf("query autentikasi tidak dikenal: %s", query)
	}
}

type authTestRows struct {
	columns []string
	values  []driver.Value
	done    bool
}

func (r *authTestRows) Columns() []string { return r.columns }
func (r *authTestRows) Close() error      { return nil }

func (r *authTestRows) Next(destination []driver.Value) error {
	if r.done || r.values == nil {
		return io.EOF
	}
	copy(destination, r.values)
	r.done = true
	return nil
}

func newAuthFlowApp(t *testing.T) (*App, *middleware.SessionManager) {
	t.Helper()
	password := "local-owner-password"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("vanessa_auth_test_%d", authTestDriverID.Add(1))
	sql.Register(name, authTestDriver{username: "pemilik", hash: string(hash)})
	db, err := sql.Open(name, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	sessions := middleware.NewSessionManager([]byte(strings.Repeat("x", 32)), false)
	app, err := New(service.NewAuth(repository.NewAuth(db)), nil, nil, nil,
		repository.NewInsights(db), sessions, "../../templates", "../../static", "")
	if err != nil {
		t.Fatal(err)
	}
	return app, sessions
}

func loginRequest(app *App, username, password string) *httptest.ResponseRecorder {
	form := url.Values{"username": {username}, "password": {password}}
	request := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	app.Handler().ServeHTTP(response, request)
	return response
}

func TestOwnerCanLoginAndKeepSessionOnDashboard(t *testing.T) {
	app, sessions := newAuthFlowApp(t)
	response := loginRequest(app, "pemilik", "local-owner-password")
	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/" {
		t.Fatalf("login pemilik menghasilkan status %d dan Location %q", response.Code, response.Header().Get("Location"))
	}

	var sessionCookie *http.Cookie
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == "vanessa_session" {
			sessionCookie = cookie
		}
	}
	if sessionCookie == nil {
		t.Fatal("login berhasil tidak membuat cookie session")
	}
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(sessionCookie)
	session, ok := sessions.Get(request)
	if !ok || session.User.Name != "Pemilik" || session.User.Username != "pemilik" {
		t.Fatalf("session pemilik tidak bertahan setelah login: %+v, %t", session, ok)
	}

	dashboardResponse := httptest.NewRecorder()
	app.Handler().ServeHTTP(dashboardResponse, request)
	if dashboardResponse.Code != http.StatusOK || !strings.Contains(dashboardResponse.Body.String(), "Dasbor") {
		t.Fatalf("dashboard dengan session pemilik menghasilkan status %d", dashboardResponse.Code)
	}
}

func TestLoginRejectsInvalidPasswordAndInput(t *testing.T) {
	app, _ := newAuthFlowApp(t)
	for _, test := range []struct {
		name     string
		username string
		password string
	}{
		{name: "password salah", username: "pemilik", password: "password-salah"},
		{name: "username kosong", username: " ", password: "local-owner-password"},
		{name: "username terlalu panjang", username: strings.Repeat("u", 31), password: "local-owner-password"},
		{name: "password terlalu panjang", username: "pemilik", password: strings.Repeat("p", 73)},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := loginRequest(app, test.username, test.password)
			if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Username atau password tidak sesuai.") {
				t.Fatalf("login tidak valid menghasilkan status %d dan body %q", response.Code, response.Body.String())
			}
			for _, cookie := range response.Result().Cookies() {
				if cookie.Name == "vanessa_session" {
					t.Fatal("login gagal tidak boleh membuat session")
				}
			}
		})
	}
}

func TestLogoutClearsSessionCookieAndRequiresCSRF(t *testing.T) {
	app, sessions := newAuthFlowApp(t)
	response := httptest.NewRecorder()
	csrf, err := sessions.Set(response, model.User{ID: 7, Name: "Pemilik", Username: "pemilik"})
	if err != nil {
		t.Fatal(err)
	}
	sessionCookie := response.Result().Cookies()[0]

	request := httptest.NewRequest(http.MethodPost, "/logout", nil)
	request.AddCookie(sessionCookie)
	rejected := httptest.NewRecorder()
	app.Handler().ServeHTTP(rejected, request)
	if rejected.Code != http.StatusForbidden {
		t.Fatalf("logout tanpa CSRF menghasilkan status %d", rejected.Code)
	}

	form := url.Values{"csrf": {csrf}}
	request = httptest.NewRequest(http.MethodPost, "/logout", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)
	logout := httptest.NewRecorder()
	app.Handler().ServeHTTP(logout, request)
	if logout.Code != http.StatusSeeOther || logout.Header().Get("Location") != "/login" {
		t.Fatalf("logout menghasilkan status %d dan Location %q", logout.Code, logout.Header().Get("Location"))
	}
	cleared := false
	for _, cookie := range logout.Result().Cookies() {
		if cookie.Name == "vanessa_session" && cookie.MaxAge < 0 {
			cleared = true
		}
	}
	if !cleared {
		t.Fatal("logout tidak menghapus cookie session")
	}
}

func TestProtectedDataMutationRequiresSessionCSRF(t *testing.T) {
	app, sessions := newAuthFlowApp(t)
	response := httptest.NewRecorder()
	_, err := sessions.Set(response, model.User{ID: 7, Name: "Pemilik", Username: "pemilik"})
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/customers", strings.NewReader("name=Test"))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(response.Result().Cookies()[0])
	rejected := httptest.NewRecorder()
	app.Handler().ServeHTTP(rejected, request)
	if rejected.Code != http.StatusForbidden {
		t.Fatalf("POST data tanpa CSRF menghasilkan status %d", rejected.Code)
	}
}
