package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"

	"imob/internal/accounts"
	accountspg "imob/internal/accounts/postgres"
	"imob/internal/health"
	"imob/internal/platform/clock"
	"imob/internal/platform/config"
	"imob/internal/platform/db/dbtest"
	applog "imob/internal/platform/log"
	"imob/internal/platform/session"
	savedhttp "imob/internal/saved/http"
	"imob/internal/search"
	searchpg "imob/internal/search/postgres"
)

// Teste de isolamento (AGENTS.md, regra 12; docs/03-arquitetura.md, seção 5.6): toda rota
// de organização tem um caso aqui, e um membro da organização A não vê nem altera o que é
// da organização B. Rota nova marcada como de organização sem caso aqui faz o teste falhar.

type fixedCode string

func (c fixedCode) NewCode() string { return string(c) }

type quietMailer struct{}

func (quietMailer) Send(context.Context, []string, string, string) error { return nil }

type client struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
}

func (c client) do(method, path string, body string) *httptest.ResponseRecorder {
	c.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	return rec
}

func (c client) savedIDs() []string {
	c.t.Helper()
	rec := c.do("GET", "/api/v1/saved", "")
	var body struct {
		Items []struct {
			ListingID string `json:"listing_id"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != http.StatusOK {
		c.t.Fatalf("GET /saved = %d %s", rec.Code, rec.Body.String())
	}
	ids := make([]string, len(body.Items))
	for i, it := range body.Items {
		ids[i] = it.ListingID
	}
	return ids
}

func login(t *testing.T, h http.Handler, email string) client {
	t.Helper()
	anon := client{t: t, h: h}
	if rec := anon.do("POST", "/api/v1/auth/code/request", `{"email":"`+email+`"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("pedir código: %d %s", rec.Code, rec.Body.String())
	}
	rec := anon.do("POST", "/api/v1/auth/code/verify", `{"email":"`+email+`","code":"123456"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("entrar: %d %s", rec.Code, rec.Body.String())
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == "imob_sessao" {
			return client{t: t, h: h, cookie: c}
		}
	}
	t.Fatal("sem cookie de sessão")
	return client{}
}

func seedListing(t *testing.T, pool *pgxpool.Pool, caixaID string) string {
	t.Helper()
	var id string
	err := pool.QueryRow(context.Background(), `
		INSERT INTO listings (caixa_id, uf, city, district, address, price_cents, appraisal_cents, discount_bp,
			accepts_financing, description, property_type, sale_mode, sale_mode_text, source_url, first_seen_on,
			last_seen_on, from_initial_load, status)
		VALUES ($1, 'RJ', 'ARARUAMA', 'CENTRO', 'R A, N. 1', 100, 200, 5000, false, 'Casa', 'house', 'direct_online',
			'Venda Direta Online', 'https://x', '2026-11-06', '2026-11-06', true, 'active')
		RETURNING id::text`, caixaID).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestOrgIsolation(t *testing.T) {
	pool := dbtest.New(t)
	cfg, err := config.Load(noEnv)
	if err != nil {
		t.Fatal(err)
	}
	accountsSvc := accounts.NewService(accountspg.NewRepository(pool), quietMailer{}, fixedCode("123456"), clock.System{})
	h, api := newRouter(cfg, applog.Discard(), services{
		health:   health.NewService(pool, clock.System{}),
		search:   search.NewService(searchpg.NewReader(pool)),
		accounts: accountsSvc,
		saved:    newSaved(pool),
		sessions: session.NewMemory(),
	})

	a, b := login(t, h, "a@exemplo.com"), login(t, h, "b@exemplo.com")
	anon := client{t: t, h: h}
	x, y := seedListing(t, pool, "1"), seedListing(t, pool, "2")
	for _, c := range []struct {
		who client
		id  string
	}{{a, x}, {b, y}} {
		if rec := c.who.do("PUT", "/api/v1/saved/"+c.id, ""); rec.Code != http.StatusNoContent {
			t.Fatalf("salvar: %d %s", rec.Code, rec.Body.String())
		}
	}
	bStillHasY := func(t *testing.T) {
		if ids := b.savedIDs(); len(ids) != 1 || ids[0] != y {
			t.Errorf("os salvos de B mudaram: %v", ids)
		}
	}

	cases := map[string]func(t *testing.T){
		"GET /api/v1/saved": func(t *testing.T) {
			if ids := a.savedIDs(); len(ids) != 1 || ids[0] != x {
				t.Errorf("A vê %v, esperado só %s", ids, x)
			}
			if rec := anon.do("GET", "/api/v1/saved", ""); rec.Code != http.StatusUnauthorized {
				t.Errorf("sem login: %d", rec.Code)
			}
		},
		"PUT /api/v1/saved/{listing_id}": func(t *testing.T) {
			// A salvar o mesmo imóvel cria o salvo de A; o de B não muda.
			if rec := a.do("PUT", "/api/v1/saved/"+y, ""); rec.Code != http.StatusNoContent {
				t.Fatalf("%d", rec.Code)
			}
			a.do("DELETE", "/api/v1/saved/"+y, "")
			bStillHasY(t)
			if rec := anon.do("PUT", "/api/v1/saved/"+x, ""); rec.Code != http.StatusUnauthorized {
				t.Errorf("sem login: %d", rec.Code)
			}
		},
		"DELETE /api/v1/saved/{listing_id}": func(t *testing.T) {
			if rec := a.do("DELETE", "/api/v1/saved/"+y, ""); rec.Code != http.StatusNotFound {
				t.Errorf("A removendo o salvo de B: %d, esperado 404", rec.Code)
			}
			bStillHasY(t)
			if rec := anon.do("DELETE", "/api/v1/saved/"+x, ""); rec.Code != http.StatusUnauthorized {
				t.Errorf("sem login: %d", rec.Code)
			}
		},
	}

	// Toda rota de organização do contrato precisa de um caso acima.
	orgRoutes := 0
	for path, item := range api.OpenAPI().Paths {
		for method, op := range map[string]*huma.Operation{"GET": item.Get, "POST": item.Post, "PUT": item.Put,
			"PATCH": item.Patch, "DELETE": item.Delete} {
			if op == nil || op.Extensions[savedhttp.OrgScoped] != true {
				continue
			}
			orgRoutes++
			if key := method + " " + path; cases[key] == nil {
				t.Errorf("rota de organização sem caso no teste de isolamento: %s", key)
			}
		}
	}
	if orgRoutes != len(cases) {
		t.Errorf("%d rotas de organização no contrato e %d casos no teste", orgRoutes, len(cases))
	}

	for name, run := range cases {
		t.Run(name, run)
	}

	t.Run("membro removido perde o acesso na hora", func(t *testing.T) {
		if _, err := pool.Exec(context.Background(), `DELETE FROM memberships WHERE user_id = (SELECT id FROM users WHERE email = 'a@exemplo.com')`); err != nil {
			t.Fatal(err)
		}
		if rec := a.do("GET", "/api/v1/saved", ""); rec.Code != http.StatusUnauthorized {
			t.Errorf("GET /saved depois de removido: %d, esperado 401", rec.Code)
		}
		if rec := a.do("GET", "/api/v1/me", ""); rec.Code != http.StatusUnauthorized {
			t.Errorf("GET /me depois de removido: %d, esperado 401", rec.Code)
		}
	})
}
