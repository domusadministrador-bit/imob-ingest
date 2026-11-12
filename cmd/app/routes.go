package main

import (
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"imob/internal/accounts"
	accountshttp "imob/internal/accounts/http"
	botinfohttp "imob/internal/botinfo/http"
	cataloghttp "imob/internal/catalog/http"
	geohttp "imob/internal/geo/http"
	"imob/internal/health"
	healthhttp "imob/internal/health/http"
	"imob/internal/platform/config"
	"imob/internal/platform/httpx"
	"imob/internal/platform/session"
	"imob/internal/platform/webui"
	"imob/internal/saved"
	savedhttp "imob/internal/saved/http"
	"imob/internal/search"
	searchhttp "imob/internal/search/http"
)

// services são os casos de uso que as rotas usam, já montados.
type services struct {
	health *health.Service
	search *search.Service
	admin  *cataloghttp.Handler // nulo no app openapi
	geo    *geohttp.Handler     // nulo no app openapi

	accounts *accounts.Service
	saved    *saved.Service
	sessions *session.Manager // nulo no app openapi e nos testes: sessão na memória
}

// newRouter registra todas as rotas num lugar só. O `app api` serve o handler e o
// `app openapi` lê o contrato da mesma API, então os dois nunca divergem.
func newRouter(cfg config.Config, log *slog.Logger, svc services) (http.Handler, huma.API) {
	mux := http.NewServeMux()
	api, v1 := httpx.NewAPI(mux, httpx.APIOptions{Docs: cfg.Env == config.EnvDevelopment})

	healthHandler := healthhttp.New(svc.health, log)
	healthHandler.Register(v1)
	healthHandler.Probes(mux)
	searchhttp.New(svc.search).Register(v1)

	sessions := svc.sessions
	if sessions == nil {
		sessions = session.NewMemory()
	}
	accountshttp.New(svc.accounts, sessions, log).Register(v1)
	savedhttp.New(svc.saved, orgScopes{sessions: sessions, accounts: svc.accounts}, log).Register(v1)

	botinfohttp.New(cfg.BotContact).Register(mux)
	if svc.admin != nil {
		svc.admin.Register(mux)
	}
	if svc.geo != nil {
		svc.geo.Register(mux)
	}

	// O resto é a SPA. Os padrões mais específicos acima têm prioridade no ServeMux.
	mux.Handle("GET /", webui.Handler(webui.FS()))

	return httpx.Middleware(log, httpx.SameOriginWrites(sessions.Middleware(mux))), api
}
