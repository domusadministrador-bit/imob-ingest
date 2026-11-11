package healthhttp

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/mock"

	"imob/internal/health"
	applog "imob/internal/platform/log"
)

var at = time.Date(2026, 11, 11, 12, 0, 0, 0, time.UTC)

func okReport() health.Report {
	return health.Report{Status: health.StatusOK, Database: health.StatusOK, CheckedAt: at}
}

func downReport() health.Report {
	return health.Report{Status: health.StatusDown, Database: health.StatusDown, CheckedAt: at, Err: errors.New("sem banco")}
}

func TestGetHealth(t *testing.T) {
	cases := map[string]struct {
		report health.Report
		want   HealthBody
	}{
		"pronto":    {okReport(), HealthBody{Status: "ok", Database: "ok", CheckedAt: at}},
		"sem banco": {downReport(), HealthBody{Status: "down", Database: "down", CheckedAt: at}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			svc := newMockchecker(t)
			svc.EXPECT().Check(mock.Anything).Return(c.report).Once()
			_, api := humatest.New(t)
			New(svc, applog.Discard()).Register(api)

			resp := api.Get("/health")
			if resp.Code != http.StatusOK {
				t.Fatalf("status = %d, esperado 200", resp.Code)
			}
			var body HealthBody
			if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body != c.want {
				t.Errorf("corpo = %+v, esperado %+v", body, c.want)
			}
			if got := resp.Body.String(); json.Valid([]byte(got)) && containsKey(got, "error") {
				t.Errorf("o motivo da falha não pode vazar na resposta: %s", got)
			}
		})
	}
}

func TestProbes(t *testing.T) {
	cases := map[string]struct {
		report    health.Report
		wantReady int
	}{
		"pronto":    {okReport(), http.StatusOK},
		"sem banco": {downReport(), http.StatusServiceUnavailable},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			svc := newMockchecker(t)
			svc.EXPECT().Check(mock.Anything).Return(c.report).Once()
			mux := http.NewServeMux()
			New(svc, applog.Discard()).Probes(mux)

			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
			if rec.Code != c.wantReady {
				t.Errorf("/readyz = %d, esperado %d", rec.Code, c.wantReady)
			}

			// /healthz não consulta o banco: o processo vivo responde 200.
			rec = httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
			if rec.Code != http.StatusOK {
				t.Errorf("/healthz = %d, esperado 200", rec.Code)
			}
		})
	}
}

func containsKey(raw, key string) bool {
	var m map[string]any
	if json.Unmarshal([]byte(raw), &m) != nil {
		return false
	}
	_, ok := m[key]
	return ok
}
