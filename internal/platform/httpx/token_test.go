package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireToken(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	h := RequireToken("segredo", ok)
	for _, c := range []struct {
		path, auth string
		want       int
	}{
		{"/api/v1/listings", "", http.StatusUnauthorized},
		{"/api/v1/listings", "Bearer errado", http.StatusUnauthorized},
		{"/api/v1/listings", "Bearer segredo", http.StatusNoContent},
		{"/api/v1/events", "segredo", http.StatusUnauthorized},
		{"/api/v1/health", "", http.StatusNoContent},
		{"/api/v1/openapi.json", "", http.StatusNoContent},
		{"/api/v1/docs", "", http.StatusNoContent},
		{"/api/v1/schemas/Listing.json", "", http.StatusNoContent},
		{"/api/v1/healthcheck-falso", "", http.StatusUnauthorized},
		{"/robo", "", http.StatusNoContent},
		{"/readyz", "", http.StatusNoContent},
	} {
		req := httptest.NewRequest(http.MethodGet, c.path, nil)
		if c.auth != "" {
			req.Header.Set("Authorization", c.auth)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s com %q: %d, esperado %d", c.path, c.auth, rec.Code, c.want)
		}
	}

	open := RequireToken("", ok)
	rec := httptest.NewRecorder()
	open.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/listings", nil))
	if rec.Code != http.StatusNoContent {
		t.Errorf("sem token configurado: %d", rec.Code)
	}
}
