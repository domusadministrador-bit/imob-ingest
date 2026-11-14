package main

import (
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	botinfohttp "imob/internal/botinfo/http"
	cataloghttp "imob/internal/catalog/http"
	geohttp "imob/internal/geo/http"
	"imob/internal/health"
	healthhttp "imob/internal/health/http"
	"imob/internal/platform/config"
	"imob/internal/platform/httpx"
	"imob/internal/search"
	searchhttp "imob/internal/search/http"
)

// services são os casos de uso que as rotas usam, já montados.
type services struct {
	health  *health.Service
	search  *search.Service
	details *search.Details
	tiles   *search.Tiles
	admin   *cataloghttp.Handler // nulo no app openapi
	geo     *geohttp.Handler     // nulo no app openapi
}

// newRouter registra todas as rotas num lugar só. O `app api` serve o handler e o
// `app openapi` lê o contrato da mesma API, então os dois nunca divergem.
//
// Este serviço só tem a API de dados (para o app, que fica em outro projeto), as sondas,
// a página /robo e o admin da ingestão. Não há interface de usuário aqui.
func newRouter(cfg config.Config, log *slog.Logger, svc services) (http.Handler, huma.API) {
	mux := http.NewServeMux()
	api, v1 := httpx.NewAPI(mux, httpx.APIOptions{Docs: cfg.Env == config.EnvDevelopment})

	healthHandler := healthhttp.New(svc.health, log)
	healthHandler.Register(v1)
	healthHandler.Probes(mux)
	searchhttp.New(svc.search).Register(v1)
	searchhttp.NewDetails(svc.details).Register(v1)
	searchhttp.NewTiles(svc.tiles).Register(v1)

	botinfohttp.New(cfg.BotContact).Register(mux)
	if svc.admin != nil {
		svc.admin.Register(mux)
	}
	if svc.geo != nil {
		svc.geo.Register(mux)
	}

	return httpx.Middleware(log, httpx.RequireToken(cfg.APIToken, mux)), api
}
