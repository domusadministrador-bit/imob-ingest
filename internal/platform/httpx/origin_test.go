package httpx

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSameOriginWrites(t *testing.T) {
	h := SameOriginWrites(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	for _, c := range []struct {
		method, path, origin string
		want                 int
	}{
		{"POST", "/api/v1/saved", "https://imob.local", http.StatusNoContent},
		{"POST", "/api/v1/saved", "", http.StatusNoContent},
		{"POST", "/api/v1/saved", "https://outro.site", http.StatusForbidden},
		{"DELETE", "/api/v1/saved/x", "https://outro.site", http.StatusForbidden},
		{"GET", "/api/v1/saved", "https://outro.site", http.StatusNoContent},
		{"POST", "/admin/x", "https://outro.site", http.StatusNoContent}, // o admin tem conferência própria
	} {
		req := httptest.NewRequest(c.method, c.path, nil)
		req.Host = "imob.local"
		if c.origin != "" {
			req.Header.Set("Origin", c.origin)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s %s de %q: %d, esperado %d", c.method, c.path, c.origin, rec.Code, c.want)
		}
	}
}
