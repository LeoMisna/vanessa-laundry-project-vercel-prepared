package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/caesar-john/vanessa-laundry-project/internal/model"
)

func TestSignedSessionRoundTripAndTamperRejection(t *testing.T) {
	manager := NewSessionManager([]byte(strings.Repeat("x", 32)), false)
	response := httptest.NewRecorder()
	if _, err := manager.Set(response, model.User{ID: 7, Name: "Pemilik", Username: "owner"}); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest("GET", "/", nil)
	for _, cookie := range response.Result().Cookies() {
		if cookie.Name == sessionCookie {
			request.AddCookie(cookie)
		}
	}
	session, ok := manager.Get(request)
	if !ok || session.User.ID != 7 || session.User.Username != "owner" {
		t.Fatalf("session valid tidak dapat dibaca: %+v, %v", session, ok)
	}
	tampered := httptest.NewRequest("GET", "/", nil)
	tampered.AddCookie(&http.Cookie{Name: sessionCookie, Value: "tampered"})
	if _, ok := manager.Get(tampered); ok {
		t.Fatal("session yang diubah harus ditolak")
	}
}

func TestRequireCSRFProtectsAuthenticatedPost(t *testing.T) {
	manager := NewSessionManager([]byte(strings.Repeat("x", 32)), false)
	response := httptest.NewRecorder()
	token, err := manager.Set(response, model.User{ID: 7, Name: "Pemilik", Username: "owner"})
	if err != nil {
		t.Fatal(err)
	}
	var called bool
	protected := manager.RequireAuthentication(manager.RequireCSRF(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})))

	request := httptest.NewRequest(http.MethodPost, "/logout", nil)
	sessionCookie := response.Result().Cookies()[0]
	request.AddCookie(sessionCookie)
	rejected := httptest.NewRecorder()
	protected.ServeHTTP(rejected, request)
	if rejected.Code != http.StatusForbidden || called {
		t.Fatalf("POST tanpa CSRF menghasilkan %d dan called=%t", rejected.Code, called)
	}

	request = httptest.NewRequest(http.MethodPost, "/logout", strings.NewReader("csrf="+token))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(sessionCookie)
	accepted := httptest.NewRecorder()
	protected.ServeHTTP(accepted, request)
	if accepted.Code != http.StatusNoContent || !called {
		t.Fatalf("POST dengan CSRF valid menghasilkan %d dan called=%t", accepted.Code, called)
	}
}
