package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"imob/internal/caixa"
	"imob/internal/catalog/files"
)

func newCollector(t *testing.T, handler http.HandlerFunc) (*Collector, string) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	dir := t.TempDir()
	return &Collector{
		BaseURL:   server.URL + "/listaweb/",
		UserAgent: "ImobBot/teste",
		Dir:       dir,
		Interval:  time.Millisecond,
		RetryWait: time.Millisecond,
	}, dir
}

func readManifest(t *testing.T, dir string) []Record {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, manifestName))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var records []Record
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var rec Record
		if err := json.Unmarshal(scanner.Bytes(), &rec); err != nil {
			t.Fatal(err)
		}
		records = append(records, rec)
	}
	return records
}

func TestRunSavesFileAndSkipsUnchanged(t *testing.T) {
	body := sample(t)
	var agents []string
	collector, dir := newCollector(t, func(w http.ResponseWriter, r *http.Request) {
		agents = append(agents, r.Header.Get("User-Agent"))
		if !strings.HasSuffix(r.URL.Path, "/Lista_imoveis_RJ.csv") {
			http.NotFound(w, r)
			return
		}
		w.Write(body)
	})

	records, err := collector.Run(context.Background(), []string{"RJ"})
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || records[0].Status != StatusOK {
		t.Fatalf("primeira coleta = %+v, esperado um registro ok", records)
	}
	saved, err := os.ReadFile(filepath.Join(dir, records[0].File))
	if err != nil {
		t.Fatal(err)
	}
	if string(saved) != string(body) {
		t.Error("o arquivo gravado difere do conteúdo baixado")
	}
	if !strings.HasPrefix(filepath.Base(records[0].File), "2026-11-06_Lista_imoveis_RJ_") {
		t.Errorf("nome do arquivo inesperado: %s", records[0].File)
	}
	if agents[0] != "ImobBot/teste" {
		t.Errorf("user-agent enviado = %q", agents[0])
	}

	records, err = collector.Run(context.Background(), []string{"RJ"})
	if err != nil {
		t.Fatal(err)
	}
	if records[0].Status != StatusUnchanged {
		t.Errorf("segunda coleta = %s, esperado unchanged", records[0].Status)
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "RJ"))
	if len(entries) != 1 {
		t.Errorf("arquivos gravados = %d, esperado 1", len(entries))
	}
	if got := len(readManifest(t, dir)); got != 2 {
		t.Errorf("linhas no manifesto = %d, esperado 2", got)
	}
}

func TestRunStopsOnBlockAndStaysSuspended(t *testing.T) {
	var requests int
	collector, dir := newCollector(t, func(w http.ResponseWriter, r *http.Request) {
		requests++
		http.Redirect(w, r, "https://validate.perfdrive.com/desafio", http.StatusFound)
	})

	records, err := collector.Run(context.Background(), []string{"AC", "AL", "AM"})
	if !errors.Is(err, caixa.ErrBlocked) {
		t.Fatalf("erro = %v, esperado caixa.ErrBlocked", err)
	}
	if requests != 1 {
		t.Errorf("requisições = %d; depois do bloqueio nenhuma outra UF pode ser tentada", requests)
	}
	if len(records) != 1 || records[0].Status != StatusBlocked {
		t.Errorf("registros = %+v", records)
	}
	if _, blocked := collector.BlockedUntil(); !blocked {
		t.Error("a suspensão de 24 horas não foi gravada")
	}

	if _, err := collector.Run(context.Background(), []string{"AC"}); !errors.Is(err, caixa.ErrBlocked) {
		t.Errorf("nova execução durante a suspensão: erro = %v, esperado caixa.ErrBlocked", err)
	}
	if requests != 1 {
		t.Errorf("requisições = %d; a suspensão não pode gerar nova requisição", requests)
	}

	collector.Now = func() time.Time { return time.Now().Add(25 * time.Hour) }
	if _, blocked := collector.BlockedUntil(); blocked {
		t.Error("a suspensão deveria ter expirado depois de 24 horas")
	}
	_ = dir
}

// Uma página HTML qualquer no lugar da lista é sinal de bloqueio (docs/04-dados-caixa.md,
// seção 3.5), mesmo sem citar o serviço de proteção: a coleta inteira para, sem repetir.
func TestRunStopsOnGenericHTMLWithoutRetry(t *testing.T) {
	var requests int
	collector, dir := newCollector(t, func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<!DOCTYPE html><html><body>Por favor, aguarde</body></html>"))
	})

	records, err := collector.Run(context.Background(), []string{"AC", "AL"})
	if !errors.Is(err, caixa.ErrBlocked) {
		t.Fatalf("erro = %v, esperado caixa.ErrBlocked", err)
	}
	if requests != 1 {
		t.Errorf("requisições = %d; HTML no lugar da lista não pode ter nova tentativa nem seguir para a próxima UF", requests)
	}
	if len(records) != 1 || records[0].Status != StatusBlocked {
		t.Errorf("registros = %+v", records)
	}
	if _, err := os.Stat(filepath.Join(dir, "AC")); !os.IsNotExist(err) {
		t.Error("nenhum arquivo pode ser gravado quando há bloqueio")
	}
}

func TestRunStopsOnForbidden(t *testing.T) {
	var requests int
	collector, _ := newCollector(t, func(w http.ResponseWriter, r *http.Request) {
		requests++
		http.Error(w, "Forbidden", http.StatusForbidden)
	})
	if _, err := collector.Run(context.Background(), []string{"AC", "AL"}); !errors.Is(err, caixa.ErrBlocked) {
		t.Fatalf("erro = %v, esperado caixa.ErrBlocked", err)
	}
	if requests != 1 {
		t.Errorf("requisições = %d, esperado 1", requests)
	}
}

func TestRunRetriesOnceThenRecordsFailure(t *testing.T) {
	var requests int
	collector, dir := newCollector(t, func(w http.ResponseWriter, r *http.Request) {
		requests++
		http.Error(w, "Bad Gateway", http.StatusBadGateway)
	})

	records, err := collector.Run(context.Background(), []string{"SP"})
	if err != nil {
		t.Fatalf("falha de uma UF não deve interromper a execução: %v", err)
	}
	if requests != 2 {
		t.Errorf("requisições = %d, esperado 2 (uma tentativa e uma repetição)", requests)
	}
	if last := records[len(records)-1]; last.Status != StatusFailed || last.HTTPStatus != http.StatusBadGateway {
		t.Errorf("último registro = %+v", last)
	}
	if _, err := os.Stat(filepath.Join(dir, "SP")); !os.IsNotExist(err) {
		t.Error("nenhum arquivo deveria ser gravado quando a coleta falha")
	}
}

func TestRunRejectsInvalidContentWithoutSaving(t *testing.T) {
	collector, dir := newCollector(t, func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("conteudo qualquer;sem;lista\n"))
	})
	records, err := collector.Run(context.Background(), []string{"GO"})
	if err != nil {
		t.Fatal(err)
	}
	if last := records[len(records)-1]; last.Status != StatusFailed {
		t.Errorf("status = %s, esperado failed", last.Status)
	}
	if _, err := os.Stat(filepath.Join(dir, "GO")); !os.IsNotExist(err) {
		t.Error("conteúdo inválido não pode ser gravado")
	}
}

func sample(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("..", "..", "internal", "caixa", "testdata", "Lista_imoveis_RJ_amostra.csv"))
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// O importador do catálogo (catalog/files) lê a pasta exatamente como o coletor grava:
// mesmo nome de arquivo, mesma UF, mesma data e a hora da coleta vinda do coletas.jsonl.
func TestCatalogReadsWhatTheCollectorWrites(t *testing.T) {
	body := sample(t)
	collector, dir := newCollector(t, func(w http.ResponseWriter, r *http.Request) { w.Write(body) })
	collectedAt := time.Date(2026, 11, 7, 7, 30, 0, 0, time.UTC)
	collector.Now = func() time.Time { return collectedAt }
	records, err := collector.Run(context.Background(), []string{"RJ"})
	if err != nil || records[0].Status != StatusOK {
		t.Fatalf("coleta = %+v, %v", records, err)
	}

	got, err := files.New(dir).List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("%d arquivos listados, esperado 1", len(got))
	}
	f := got[0]
	if f.Path != records[0].File || f.UF != "RJ" || f.SHA256 != records[0].SHA256 ||
		f.ListDate.Format(time.DateOnly) != "2026-11-06" || !f.CollectedAt.Equal(collectedAt) || f.Bytes != int64(len(body)) {
		t.Errorf("arquivo listado = %+v, coleta = %+v", f, records[0])
	}
}
