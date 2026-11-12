package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"imob/internal/catalog"
	"imob/internal/platform/db/dbtest"
)

// A cadeia inteira da coleta contra um servidor local: requisição, arquivo guardado no
// formato do coletor, registro, aplicação ao catálogo e tentativa em collection_runs.
func TestCollectorEndToEnd(t *testing.T) {
	sample, err := os.ReadFile("../../internal/caixa/testdata/Lista_imoveis_RJ_amostra.csv")
	if err != nil {
		t.Fatal(err)
	}
	var agent string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		agent = r.Header.Get("User-Agent")
		w.Write(sample)
	}))
	defer server.Close()

	pool := dbtest.New(t)
	dataDir := t.TempDir()
	e, _ := probeEnv(t, map[string]string{"DATABASE_URL": dbtest.URL(pool), "BOT_CONTACT": "equipe@exemplo.com", "DATA_DIR": dataDir})
	collector, err := newCollector(e, pool, server.URL+"/listaweb/")
	if err != nil {
		t.Fatal(err)
	}

	results, err := collector.RunUF(context.Background(), "RJ")
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Status != catalog.RunOK || !results[0].Apply.Applied || results[0].Apply.New != 5 {
		t.Fatalf("resultado = %+v", results)
	}
	if !strings.Contains(agent, "contato: equipe@exemplo.com") {
		t.Errorf("user-agent = %q", agent)
	}
	files, _ := filepath.Glob(filepath.Join(dataDir, "RJ", "2026-11-06_Lista_imoveis_RJ_*.csv"))
	if len(files) != 1 {
		t.Errorf("arquivos guardados = %v", files)
	}
	var listings, runs int
	if err := pool.QueryRow(context.Background(), `SELECT (SELECT count(*) FROM listings), (SELECT count(*) FROM collection_runs WHERE status = 'ok')`).Scan(&listings, &runs); err != nil {
		t.Fatal(err)
	}
	if listings != 5 || runs != 1 {
		t.Errorf("imóveis %d, tentativas ok %d", listings, runs)
	}

	// Mesma UF no mesmo dia: já coletada, nenhuma requisição nova.
	agent = ""
	results, err = collector.RunUF(context.Background(), "RJ")
	if err != nil || results[0].Status != catalog.UFSkipped || agent != "" {
		t.Errorf("segunda coleta no dia = %+v, %v, requisição %q", results, err, agent)
	}
}

func TestNewNotifierNeedsServerAndRecipient(t *testing.T) {
	cases := []struct {
		vars     map[string]string
		wantMail bool
	}{
		{nil, false},
		{map[string]string{"SMTP_ADDR": "mailpit:1025"}, false},
		{map[string]string{"ALERT_EMAIL_TO": "equipe@imob.local"}, false},
		{map[string]string{"SMTP_ADDR": "mailpit:1025", "ALERT_EMAIL_TO": "equipe@imob.local"}, true},
	}
	for _, c := range cases {
		e, _ := probeEnv(t, c.vars)
		_, isMail := newNotifier(e).(mailNotifier)
		if isMail != c.wantMail {
			t.Errorf("%v: e-mail = %v, esperado %v", c.vars, isMail, c.wantMail)
		}
	}
}
