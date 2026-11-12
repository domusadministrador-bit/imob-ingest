package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	caixahttp "imob/internal/caixa/http"
	"imob/internal/platform/config"
	"imob/internal/platform/db/dbtest"
	applog "imob/internal/platform/log"
	"imob/internal/probe"
)

// A ponte traduz cada tipo de resposta da Caixa para o resultado do probe.
func TestCaixaFetcherMapsOutcomes(t *testing.T) {
	sample, err := os.ReadFile("../../internal/caixa/testdata/Lista_imoveis_RJ_amostra.csv")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		handler http.HandlerFunc
		want    probe.Outcome
	}{
		{"amostra real do RJ", func(w http.ResponseWriter, r *http.Request) { w.Write(sample) }, probe.OutcomeValid},
		{"página de desafio", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("<html>captcha</html>")) }, probe.OutcomeBlocked},
		{"HTML genérico", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("<html><p>aguarde</p></html>")) }, probe.OutcomeBlocked},
		{"redirecionamento", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/outro", http.StatusFound) }, probe.OutcomeBlocked},
		{"erro do servidor", func(w http.ResponseWriter, r *http.Request) { http.Error(w, "x", http.StatusBadGateway) }, probe.OutcomeFailed},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			server := httptest.NewServer(c.handler)
			defer server.Close()
			f := caixaFetcher{client: caixahttp.NewHTTPClient(), baseURL: server.URL, userAgent: "ImobBot/teste", log: applog.Discard()}

			got := f.Fetch(context.Background(), "RJ")
			if got.Outcome != c.want {
				t.Errorf("resultado = %s, esperado %s (erro %v)", got.Outcome, c.want, got.Err)
			}
			if c.want == probe.OutcomeValid && (got.Bytes != int64(len(sample)) || got.HTTPStatus != 200) {
				t.Errorf("resposta válida = %+v", got)
			}
		})
	}
}

func probeEnv(t *testing.T, vars map[string]string) (env, *bytes.Buffer) {
	t.Helper()
	cfg, err := config.Load(envWith(vars))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	return env{cfg: cfg, log: applog.Discard(), stdout: &out, stderr: &bytes.Buffer{}}, &out
}

func countingServer(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.Error(w, "x", http.StatusBadGateway)
	}))
	t.Cleanup(server.Close)
	return server, &requests
}

func TestProbeRunRequiresContact(t *testing.T) {
	server, requests := countingServer(t)
	e, _ := probeEnv(t, nil)
	if code := runProbe(context.Background(), e, []string{"run"}, server.URL); code != exitError {
		t.Errorf("código = %d, esperado %d", code, exitError)
	}
	if requests.Load() != 0 {
		t.Error("sem contato do robô, nenhuma requisição pode sair")
	}
}

func TestProbeRunRefusesWhileSuspended(t *testing.T) {
	pool := dbtest.New(t)
	_, err := pool.Exec(context.Background(), `
		INSERT INTO probe_requests (requested_at, uf, url, http_status, blocked, valid, latency_ms, error)
		VALUES ($1, 'AC', 'http://x', 302, true, false, 10, 'bloqueio')`, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	server, requests := countingServer(t)
	e, _ := probeEnv(t, map[string]string{"DATABASE_URL": dbtest.URL(pool), "BOT_CONTACT": "equipe@exemplo.com"})

	if code := runProbe(context.Background(), e, []string{"run"}, server.URL); code != exitBlocked {
		t.Errorf("código = %d, esperado %d", code, exitBlocked)
	}
	if requests.Load() != 0 {
		t.Errorf("%d requisições durante a suspensão", requests.Load())
	}
}

func TestProbeReport(t *testing.T) {
	pool := dbtest.New(t)
	e, out := probeEnv(t, map[string]string{"DATABASE_URL": dbtest.URL(pool)})
	if code := runProbe(context.Background(), e, []string{"report"}, "http://nunca-usado"); code != exitOK {
		t.Fatalf("código = %d", code)
	}
	if !strings.Contains(out.String(), "Nenhuma tentativa registrada ainda.") {
		t.Errorf("relatório = %q", out.String())
	}
}

func TestProbeUsage(t *testing.T) {
	e, _ := probeEnv(t, nil)
	for _, args := range [][]string{nil, {"forcar"}, {"run", "extra"}} {
		if code := runProbe(context.Background(), e, args, ""); code != exitUsage {
			t.Errorf("args %v: código = %d, esperado %d", args, code, exitUsage)
		}
	}
}
