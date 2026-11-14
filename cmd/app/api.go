package main

import (
	"context"
	"net"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"imob/internal/caixa"
	"imob/internal/catalog"
	cataloghttp "imob/internal/catalog/http"
	catalogjobs "imob/internal/catalog/jobs"
	catalogpg "imob/internal/catalog/postgres"
	"imob/internal/geo"
	geohttp "imob/internal/geo/http"
	geopg "imob/internal/geo/postgres"
	"imob/internal/health"
	"imob/internal/platform/clock"
	"imob/internal/platform/db"
	"imob/internal/platform/httpx"
	"imob/internal/search"
	searchpg "imob/internal/search/postgres"
)

func apiCommand() command {
	return command{
		name:    "api",
		summary: "servidor HTTP: API de dados em /api/v1, sondas, página /robo e admin",
		run:     runAPI,
	}
}

func runAPI(ctx context.Context, e env, _ []string) int {
	pool, err := db.Open(ctx, e.cfg.DatabaseURL)
	if err != nil {
		e.log.Error("banco indisponível", "erro", err)
		return exitError
	}
	defer pool.Close()

	admin, err := newAdmin(e, pool)
	if err != nil {
		e.log.Error("falha ao montar o admin", "erro", err)
		return exitError
	}
	svc := services{
		health:  health.NewService(pool, clock.System{}),
		search:  search.NewService(searchpg.NewReader(pool)),
		details: search.NewDetails(searchpg.NewReader(pool)),
		tiles:   search.NewTiles(searchpg.NewReader(pool)),
		admin:   admin,
		geo:     geohttp.New(e.cfg.AdminPassword, geo.NewAdmin(geopg.NewRepository(pool)), e.log),
	}
	handler, _ := newRouter(e.cfg, e.log, svc)

	ln, err := net.Listen("tcp", e.cfg.HTTPAddr)
	if err != nil {
		e.log.Error("não foi possível abrir a porta", "endereco", e.cfg.HTTPAddr, "erro", err)
		return exitError
	}
	if err := httpx.Serve(ctx, e.log, ln, handler); err != nil {
		e.log.Error("servidor HTTP parou com erro", "erro", err)
		return exitError
	}
	return exitOK
}

// newAdmin monta o /admin. Com a coleta ligada, o "reprocessar" usa um cliente do River
// só de inserção: a API enfileira e o worker executa.
func newAdmin(e env, pool *pgxpool.Pool) (*cataloghttp.Handler, error) {
	var retry *catalogjobs.Enqueuer
	if e.cfg.CollectEnabled {
		client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{Logger: e.log})
		if err != nil {
			return nil, err
		}
		retry = catalogjobs.NewEnqueuer(client)
	}
	a := catalog.NewAdmin(catalogpg.NewRepository(pool), caixa.UFs)
	// Ponteiro nulo dentro de uma interface não é nulo: com a coleta desligada, passa nil
	// direto, para o admin esconder o botão de reprocessar.
	if retry == nil {
		return cataloghttp.New(e.cfg.AdminPassword, a, nil, e.log, brasilia()), nil
	}
	return cataloghttp.New(e.cfg.AdminPassword, a, retry, e.log, brasilia()), nil
}
