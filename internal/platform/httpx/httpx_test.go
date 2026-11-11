package httpx

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

func TestNewAPIServesOpenAPIUnderPrefix(t *testing.T) {
	mux := http.NewServeMux()
	_, v1 := NewAPI(mux, APIOptions{})
	huma.Get(v1, "/ping", func(ctx context.Context, _ *struct{}) (*struct{ Body string }, error) {
		return &struct{ Body string }{Body: "pong"}, nil
	})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/ping", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "pong") {
		t.Errorf("GET /api/v1/ping = %d %q", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "$schema") {
		t.Error("a resposta não deveria trazer o campo $schema")
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/openapi.json", nil))
	var spec struct {
		OpenAPI string                     `json:"openapi"`
		Paths   map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &spec); err != nil {
		t.Fatalf("OpenAPI ilegível: %v", err)
	}
	if !strings.HasPrefix(spec.OpenAPI, "3.1") {
		t.Errorf("versão do OpenAPI = %q, esperado 3.1", spec.OpenAPI)
	}
	if _, ok := spec.Paths["/api/v1/ping"]; !ok {
		t.Errorf("o OpenAPI não lista /api/v1/ping com o prefixo: %v", spec.Paths)
	}

	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/docs", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("documentação interativa ligada sem pedir: %d", rec.Code)
	}
}

func TestMiddlewareRecoversAndLogs(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelInfo}))
	h := Middleware(logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/panico" {
			panic("falha de propósito")
		}
		w.WriteHeader(http.StatusTeapot)
	}))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panico", nil))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("pânico respondeu %d, esperado 500", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
	if rec.Code != http.StatusTeapot || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("resposta = %d, cabeçalhos %v", rec.Code, rec.Header())
	}
	if !strings.Contains(logs.String(), `"status":418`) || !strings.Contains(logs.String(), "falha de propósito") {
		t.Errorf("log incompleto:\n%s", logs.String())
	}

	logs.Reset()
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/readyz", nil))
	if logs.Len() != 0 {
		t.Errorf("sonda de prontidão não deveria aparecer no nível info:\n%s", logs.String())
	}
}

func TestServeShutsDownOnCancel(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- Serve(ctx, slog.New(slog.DiscardHandler), ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, "ok")
		}))
	}()

	resp, err := http.Get("http://" + ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Serve devolveu %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("o servidor não encerrou depois do cancelamento")
	}
}
