package webui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

var site = fstest.MapFS{
	"index.html":       {Data: []byte("<div id=root></div>")},
	"assets/app-1a.js": {Data: []byte("console.log(1)")},
}

func serve(path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	Handler(site).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestHandler(t *testing.T) {
	cases := []struct {
		path      string
		status    int
		body      string
		cacheHint string
	}{
		{"/", 200, "id=root", "no-cache"},
		{"/assets/app-1a.js", 200, "console.log", "immutable"},
		{"/imoveis/123", 200, "id=root", "no-cache"}, // rota do front: devolve o index
		{"/assets/sumiu.js", 404, "", ""},            // arquivo inexistente não vira index
		{"/api/v1/nao-existe", 404, "", ""},          // API desconhecida nunca cai na SPA
	}
	for _, c := range cases {
		rec := serve(c.path)
		if rec.Code != c.status {
			t.Errorf("%s: status %d, esperado %d", c.path, rec.Code, c.status)
			continue
		}
		if c.body != "" && !strings.Contains(rec.Body.String(), c.body) {
			t.Errorf("%s: corpo %q", c.path, rec.Body.String())
		}
		if c.cacheHint != "" && !strings.Contains(rec.Header().Get("Cache-Control"), c.cacheHint) {
			t.Errorf("%s: Cache-Control %q, esperado %q", c.path, rec.Header().Get("Cache-Control"), c.cacheHint)
		}
	}
}

func TestPlaceholderWithoutEmbed(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler(FS()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Imob") {
		t.Errorf("página sem a SPA = %d %q", rec.Code, rec.Body.String())
	}
}
