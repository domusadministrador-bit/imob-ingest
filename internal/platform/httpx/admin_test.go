package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAdminAuth(t *testing.T) {
	h := AdminAuth("segredo", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	for _, c := range []struct {
		pass string
		want int
	}{{"", http.StatusUnauthorized}, {"errada", http.StatusUnauthorized}, {"segredo", http.StatusNoContent}} {
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		if c.pass != "" {
			req.SetBasicAuth("qualquer", c.pass)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("senha %q: %d, esperado %d", c.pass, rec.Code, c.want)
		}
		if c.want == http.StatusUnauthorized && rec.Header().Get("WWW-Authenticate") == "" {
			t.Errorf("senha %q: sem WWW-Authenticate", c.pass)
		}
	}
}
