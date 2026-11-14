package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"imob/internal/health"
	"imob/internal/platform/clock"
	"imob/internal/platform/config"
	applog "imob/internal/platform/log"
	"imob/internal/search"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

func testRouter(t *testing.T, pingErr error) http.Handler {
	t.Helper()
	cfg, err := config.Load(noEnv)
	if err != nil {
		t.Fatal(err)
	}
	handler, _ := newRouter(cfg, applog.Discard(), services{
		health: health.NewService(fakePinger{pingErr}, clock.System{}),
		search: search.NewService(nil),
	})
	return handler
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestRouterServesHealth(t *testing.T) {
	h := testRouter(t, nil)
	rec := get(h, "/api/v1/health")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Errorf("/api/v1/health = %d %s", rec.Code, rec.Body.String())
	}
	for _, path := range []string{"/healthz", "/readyz", "/api/v1/openapi.json", "/robo"} {
		if rec := get(h, path); rec.Code != http.StatusOK {
			t.Errorf("%s = %d, esperado 200", path, rec.Code)
		}
	}
}

func TestRouterReadinessFollowsDatabase(t *testing.T) {
	h := testRouter(t, errors.New("banco fora"))
	if rec := get(h, "/readyz"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("/readyz com banco fora = %d, esperado 503", rec.Code)
	}
	if rec := get(h, "/healthz"); rec.Code != http.StatusOK {
		t.Errorf("/healthz com banco fora = %d, esperado 200", rec.Code)
	}
	if rec := get(h, "/api/v1/health"); !strings.Contains(rec.Body.String(), `"database":"down"`) {
		t.Errorf("/api/v1/health com banco fora = %s", rec.Body.String())
	}
}

func TestOpenAPICommand(t *testing.T) {
	var out bytes.Buffer
	if code := run(context.Background(), []string{"openapi"}, noEnv, &out, &bytes.Buffer{}); code != exitOK {
		t.Fatalf("código = %d", code)
	}
	var spec struct {
		OpenAPI string                     `json:"openapi"`
		Paths   map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(out.Bytes(), &spec); err != nil {
		t.Fatalf("saída não é JSON: %v", err)
	}
	if !strings.HasPrefix(spec.OpenAPI, "3.1") {
		t.Errorf("versão = %q, esperado 3.1", spec.OpenAPI)
	}
	for _, path := range []string{"/api/v1/health", "/api/v1/listings", "/api/v1/tiles/listings/{z}/{x}/{y}", "/api/v1/places"} {
		if _, ok := spec.Paths[path]; !ok {
			t.Errorf("o contrato não traz %s", path)
		}
	}
}

// O contrato é commitado e o cliente TypeScript sai dele; gerar duas vezes tem de dar
// o mesmo resultado, ou o make generate-check acusaria diferença à toa.
func TestOpenAPIIsDeterministic(t *testing.T) {
	var a, b bytes.Buffer
	run(context.Background(), []string{"openapi"}, noEnv, &a, &bytes.Buffer{})
	run(context.Background(), []string{"openapi"}, noEnv, &b, &bytes.Buffer{})
	if a.String() != b.String() {
		t.Error("o OpenAPI gerado muda de uma execução para outra")
	}
}

func TestRouterRequiresServiceToken(t *testing.T) {
	cfg, err := config.Load(func(name string) string {
		if name == "API_TOKEN" {
			return "token-de-teste"
		}
		return ""
	})
	if err != nil {
		t.Fatal(err)
	}
	h, _ := newRouter(cfg, applog.Discard(), services{
		health:  health.NewService(fakePinger{}, clock.System{}),
		search:  search.NewService(nil),
		details: search.NewDetails(nil),
	})
	for _, path := range []string{"/api/v1/listings", "/api/v1/listings/batch?ids=a", "/api/v1/listings/x/history", "/api/v1/events", "/api/v1/places?q=rio"} {
		if rec := get(h, path); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s sem token: %d, esperado 401", path, rec.Code)
		}
	}
	for _, path := range []string{"/api/v1/health", "/api/v1/openapi.json", "/healthz", "/robo"} {
		if rec := get(h, path); rec.Code != http.StatusOK {
			t.Errorf("%s: %d, esperado 200 sem token", path, rec.Code)
		}
	}
}
