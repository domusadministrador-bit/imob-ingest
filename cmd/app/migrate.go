package main

import (
	"context"
	"fmt"
	"text/tabwriter"

	"imob/db/migrations"
	"imob/internal/platform/db"
)

func migrateCommand() command {
	return command{
		name:    "migrate",
		summary: "migrações do banco: up (padrão) | down | status",
		run:     runMigrate,
	}
}

func runMigrate(ctx context.Context, e env, args []string) int {
	action := "up"
	if len(args) > 0 {
		action = args[0]
	}
	if len(args) > 1 || (action != "up" && action != "down" && action != "status") {
		fmt.Fprintln(e.stderr, "uso: app migrate [up|down|status]")
		return exitUsage
	}

	pool, err := db.Open(ctx, e.cfg.DatabaseURL)
	if err != nil {
		e.log.Error("banco indisponível", "erro", err)
		return exitError
	}
	defer pool.Close()

	migrator, err := db.NewMigrator(pool, migrations.FS, e.log)
	if err != nil {
		e.log.Error("falha ao preparar as migrações", "erro", err)
		return exitError
	}
	defer migrator.Close()

	switch action {
	case "up":
		n, err := migrator.Up(ctx)
		if err != nil {
			e.log.Error("falha ao migrar", "erro", err)
			return exitError
		}
		e.log.Info("migrações aplicadas", "quantidade", n)
	case "down":
		if err := migrator.Down(ctx); err != nil {
			e.log.Error("falha ao desfazer a última migração", "erro", err)
			return exitError
		}
		e.log.Info("última migração desfeita")
	case "status":
		states, err := migrator.Status(ctx)
		if err != nil {
			e.log.Error("falha ao ler a situação das migrações", "erro", err)
			return exitError
		}
		w := tabwriter.NewWriter(e.stdout, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "VERSÃO\tARQUIVO\tSITUAÇÃO")
		for _, s := range states {
			state := "pendente"
			if s.Applied {
				state = "aplicada"
			}
			fmt.Fprintf(w, "%05d\t%s\t%s\n", s.Version, s.Name, state)
		}
		w.Flush()
	}
	return exitOK
}
