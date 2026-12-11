package middleware

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/caesar-john/vanessa-laundry-project/internal/model"
)

const sessionCookie = "vanessa_session"
const sessionDuration = 8 * time.Hour

type SessionManager struct {
	secret []byte
	secure bool
}

type Session struct {
	User   model.User
	CSRF   string
	Expiry time.Time
}

type claims struct {
	UserID   int64  `json:"uid"`
	Name     string `json:"name"`
	Username string `json:"username"`
	CSRF     string `json:"csrf"`
	Expiry   int64  `json:"exp"`
}

type contextKey struct{}

func NewSessionManager(secret []byte, secure bool) *SessionManager {
	return &SessionManager{secret: append([]byte(nil), secret...), secure: secure}
}

func (m *SessionManager) Set(w http.ResponseWriter, user model.User) (string, error) {
	expiry := time.Now().Add(sessionDuration)
	csrf, err := randomToken()
	if err != nil {
		return "", err
	}
	payload := claims{UserID: user.ID, Name: user.Name, Username: user.Username, CSRF: csrf, Expiry: expiry.Unix()}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("encode sesi: %w", err)
	}
	encoded := base64.RawURLEncoding.EncodeToString(raw)
	value := encoded + "." + m.signature(encoded)
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: value, Path: "/", Expires: expiry,
		MaxAge: int(sessionDuration.Seconds()), HttpOnly: true, Secure: m.secure,
		SameSite: http.SameSiteLaxMode,
	})
	return payload.CSRF, nil
}

func (m *SessionManager) Get(r *http.Request) (Session, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return Session{}, false
	}
	parts := strings.Split(cookie.Value, ".")
	if len(parts) != 2 || !hmac.Equal([]byte(parts[1]), []byte(m.signature(parts[0]))) {
		return Session{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Session{}, false
	}
	var value claims
	if err := json.Unmarshal(raw, &value); err != nil || value.UserID <= 0 ||
		value.CSRF == "" || time.Now().Unix() >= value.Expiry {
		return Session{}, false
	}
	return Session{
		User: model.User{ID: value.UserID, Name: value.Name, Username: value.Username},
		CSRF: value.CSRF, Expiry: time.Unix(value.Expiry, 0),
	}, true
}

func (m *SessionManager) Clear(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: m.secure, SameSite: http.SameSiteLaxMode,
	})
}

func (m *SessionManager) RequireAuthentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session, ok := m.Get(r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		ctx := context.WithValue(r.Context(), contextKey{}, session)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *SessionManager) RequireCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		session, ok := SessionFromContext(r.Context())
		if !ok || r.FormValue("csrf") == "" ||
			subtle.ConstantTimeCompare([]byte(session.CSRF), []byte(r.FormValue("csrf"))) != 1 {
			http.Error(w, "Permintaan tidak valid. Muat ulang halaman dan coba lagi.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func SessionFromContext(ctx context.Context) (Session, bool) {
	session, ok := ctx.Value(contextKey{}).(Session)
	return session, ok
}

func (m *SessionManager) signature(value string) string {
	mac := hmac.New(sha256.New, m.secret)
	mac.Write([]byte(value))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func randomToken() (string, error) {
	value := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, value); err != nil {
		return "", fmt.Errorf("buat token aman: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(value), nil
}
