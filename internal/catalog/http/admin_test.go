package cataloghttp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"

	"imob/internal/catalog"
	applog "imob/internal/platform/log"
)

func overview() catalog.Overview {
	at := time.Date(2026, 11, 12, 7, 31, 0, 0, time.UTC)
	date := time.Date(2026, 11, 12, 0, 0, 0, 0, time.UTC)
	return catalog.Overview{
		UFs: []catalog.UFStatus{
			{UF: "RJ", LastRunAt: &at, LastRun: catalog.RunOK, ListDate: &date, Rows: 8744, Active: 8700, Missing: 12},
			{UF: "SP", LastRunAt: &at, LastRun: catalog.RunFailed, LastError: "HTTP 502", ListDate: &date, Rows: 1000, Truncated: true},
			{UF: "AC"},
		},
		Modes:        []catalog.ModeCount{{Mode: "direct_online", Listings: 8000}},
		UnknownModes: []catalog.ModeCount{{Mode: "Venda Relâmpago", Listings: 3}},
	}
}

func newServer(t *testing.T, password string, a admin, retry retrier) *http.ServeMux {
	t.Helper()
	loc, _ := time.LoadLocation("America/Sao_Paulo")
	mux := http.NewServeMux()
	var r retrier
	if retry != nil {
		r = retry
	}
	New(password, a, r, applog.Discard(), loc).Register(mux)
	return mux
}

func do(mux *http.ServeMux, method, path, password, origin string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.Host = "imob.local"
	if password != "" {
		req.SetBasicAuth("admin", password)
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestAdminWithoutPasswordDoesNotExist(t *testing.T) {
	mux := newServer(t, "", newMockadmin(t), nil)
	if rec := do(mux, http.MethodGet, "/admin", "", ""); rec.Code != http.StatusNotFound {
		t.Errorf("sem ADMIN_PASSWORD: %d, esperado 404", rec.Code)
	}
}

func TestAdminAsksForPassword(t *testing.T) {
	mux := newServer(t, "segredo", newMockadmin(t), nil)
	for _, pass := range []string{"", "errada"} {
		rec := do(mux, http.MethodGet, "/admin", pass, "")
		if rec.Code != http.StatusUnauthorized || !strings.HasPrefix(rec.Header().Get("WWW-Authenticate"), "Basic") {
			t.Errorf("senha %q: %d %q", pass, rec.Code, rec.Header().Get("WWW-Authenticate"))
		}
	}
}

func TestAdminPage(t *testing.T) {
	a := newMockadmin(t)
	a.EXPECT().Overview(mock.Anything).Return(overview(), nil).Once()
	a.EXPECT().ValidUF(mock.Anything).Return(false).Maybe()
	rec := do(newServer(t, "segredo", a, newMockretrier(t)), http.MethodGet, "/admin", "segredo", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		"<td>RJ</td>", "12/11/2026 04:31", "lista nova aplicada", "8744",
		"HTTP 502", "menos da metade", "nunca coletada",
		"Venda Direta Online", "Venda Relâmpago",
		`action="/admin/collection/RJ/retry"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("a página não traz %q", want)
		}
	}
	lower := strings.ToLower(body)
	for _, term := range []string{"foi vendido", "vendidos", "garantimos", "aprovado", "recomendamos"} {
		if strings.Contains(lower, term) {
			t.Errorf("a página usa o termo %q", term)
		}
	}
}

func TestAdminPageWithCollectionOff(t *testing.T) {
	a := newMockadmin(t)
	a.EXPECT().Overview(mock.Anything).Return(overview(), nil).Once()
	a.EXPECT().ValidUF(mock.Anything).Return(false).Maybe()
	body := do(newServer(t, "segredo", a, nil), http.MethodGet, "/admin", "segredo", "").Body.String()
	if strings.Contains(body, "Reprocessar") || !strings.Contains(body, "desligada neste ambiente") {
		t.Error("com a coleta desligada, o botão some e a página avisa")
	}
}

func TestAdminRetry(t *testing.T) {
	a := newMockadmin(t)
	a.EXPECT().ValidUF("RJ").Return(true).Maybe()
	a.EXPECT().ValidUF("XX").Return(false).Maybe()
	retry := newMockretrier(t)
	retry.EXPECT().EnqueueCollectUF(mock.Anything, "RJ").Return(nil).Once()
	mux := newServer(t, "segredo", a, retry)

	rec := do(mux, http.MethodPost, "/admin/collection/RJ/retry", "segredo", "https://imob.local")
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin?pedido=RJ" {
		t.Errorf("reprocessar: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	// Outro site ou sem origem: recusado, nada é enfileirado (o mock falha se for).
	for _, origin := range []string{"", "https://outro.site"} {
		if rec := do(mux, http.MethodPost, "/admin/collection/RJ/retry", "segredo", origin); rec.Code != http.StatusForbidden {
			t.Errorf("origem %q: %d, esperado 403", origin, rec.Code)
		}
	}
	if rec := do(mux, http.MethodPost, "/admin/collection/XX/retry", "segredo", "https://imob.local"); rec.Code != http.StatusNotFound {
		t.Errorf("UF inválida: %d, esperado 404", rec.Code)
	}
}

func TestAdminRetryWithCollectionOff(t *testing.T) {
	a := newMockadmin(t)
	a.EXPECT().ValidUF(mock.Anything).Return(true).Maybe()
	mux := newServer(t, "segredo", a, nil)
	if rec := do(mux, http.MethodPost, "/admin/collection/RJ/retry", "segredo", "https://imob.local"); rec.Code != http.StatusNotFound {
		t.Errorf("coleta desligada: %d, esperado 404", rec.Code)
	}
}
