package main

import (
	"context"
	"encoding/json"
	"errors"

	"imob/internal/health"
	"imob/internal/platform/clock"
	"imob/internal/search"
)

func openapiCommand() command {
	return command{
		name:    "openapi",
		summary: "imprime o contrato OpenAPI 3.1 em JSON (não usa o banco)",
		run:     runOpenAPI,
	}
}

func runOpenAPI(_ context.Context, e env, _ []string) int {
	// Registrar as rotas não chama os casos de uso; eles só precisam existir.
	svc := services{
		health: health.NewService(noDatabase{}, clock.System{}),
		search: search.NewService(nil),
	}
	_, api := newRouter(e.cfg, e.log, svc)

	out, err := json.MarshalIndent(api.OpenAPI(), "", "  ")
	if err != nil {
		e.log.Error("falha ao gerar o OpenAPI", "erro", err)
		return exitError
	}
	if _, err := e.stdout.Write(append(out, '\n')); err != nil {
		return exitError
	}
	return exitOK
}

// noDatabase ocupa o lugar do banco quando só o contrato é gerado.
type noDatabase struct{}

func (noDatabase) Ping(context.Context) error {
	return errors.New("sem banco: o app openapi só gera o contrato")
}
