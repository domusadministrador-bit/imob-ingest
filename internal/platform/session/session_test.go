package session

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLoginIdentityLogout(t *testing.T) {
	m := NewMemory()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/entrar", func(w http.ResponseWriter, r *http.Request) {
		if err := m.Login(r.Context(), "u1", "o1"); err != nil {
			t.Fatal(err)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /api/quem", func(w http.ResponseWriter, r *http.Request) {
		user, org, ok := m.Identity(r.Context())
		if !ok {
			http.Error(w, "sem login", http.StatusUnauthorized)
			return
		}
		w.Write([]byte(user + "|" + org))
	})
	mux.HandleFunc("POST /api/sair", func(w http.ResponseWriter, r *http.Request) {
		if err := m.Logout(r.Context()); err != nil {
			t.Fatal(err)
		}
	})
	mux.HandleFunc("GET /app.js", func(w http.ResponseWriter, r *http.Request) {})
	h := m.Middleware(mux)

	do := func(method, path string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	if rec := do("GET", "/api/quem", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem cookie: %d", rec.Code)
	}
	rec := do("POST", "/api/entrar", nil)
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "imob_sessao" || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatalf("cookie = %+v", cookies)
	}
	session := cookies[0]
	if rec := do("GET", "/api/quem", session); rec.Body.String() != "u1|o1" {
		t.Fatalf("com cookie: %d %q", rec.Code, rec.Body.String())
	}
	if rec := do("GET", "/app.js", session); len(rec.Result().Cookies()) != 0 {
		t.Error("arquivo da SPA não deveria mexer na sessão")
	}
	do("POST", "/api/sair", session)
	if rec := do("GET", "/api/quem", session); rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "sem login") {
		t.Errorf("depois de sair: %d", rec.Code)
	}
}
