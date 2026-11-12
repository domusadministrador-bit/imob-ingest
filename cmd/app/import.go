package main

import (
	"context"
	"time"

	"imob/internal/catalog"
	catalogfiles "imob/internal/catalog/files"
	catalogpg "imob/internal/catalog/postgres"
	"imob/internal/platform/db"
)

func importCommand() command {
	return command{
		name:    "import",
		summary: "aplica ao catálogo os arquivos de DATA_DIR ainda não aplicados, em ordem de data",
		run:     runImport,
	}
}

func runImport(ctx context.Context, e env, _ []string) int {
	pool, err := db.Open(ctx, e.cfg.DatabaseURL)
	if err != nil {
		e.log.Error("banco indisponível", "erro", err)
		return exitError
	}
	defer pool.Close()

	svc := catalog.NewService(catalogfiles.New(e.cfg.DataDir), catalogpg.NewRepository(pool))
	e.log.Info("importando", "pasta", e.cfg.DataDir)
	results, err := svc.Import(ctx)

	applied := 0
	for _, r := range results {
		if !r.Result.Applied {
			e.log.Info("arquivo ignorado", "arquivo", r.File.Path, "motivo", r.Result.Skipped)
			continue
		}
		applied++
		e.log.Info("arquivo aplicado", "arquivo", r.File.Path, "lista", r.File.ListDate.Format(time.DateOnly),
			"imoveis", r.Result.Rows, "novos", r.Result.New, "mudados", r.Result.Changed, "eventos", r.Result.Events,
			"carga_inicial", r.Result.Initial, "truncado", r.Result.Truncated)
	}
	e.log.Info("importação concluída", "arquivos", len(results), "aplicados", applied)
	if err != nil {
		e.log.Error("importação interrompida", "erro", err)
		return exitError
	}
	return exitOK
}
