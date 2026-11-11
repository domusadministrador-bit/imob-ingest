package main

import (
	"context"
	"net"

	"imob/internal/health"
	"imob/internal/platform/clock"
	"imob/internal/platform/db"
	"imob/internal/platform/httpx"
)

func apiCommand() command {
	return command{
		name:    "api",
		summary: "servidor HTTP: API em /api/v1, sondas, página /robo e SPA",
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

	svc := services{
		health: health.NewService(pool, clock.System{}),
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
