package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"imob/db/sqlc"
	"imob/internal/botinfo"
	"imob/internal/caixa"
	caixahttp "imob/internal/caixa/http"
	"imob/internal/platform/clock"
	"imob/internal/platform/db"
	"imob/internal/probe"
	probepg "imob/internal/probe/postgres"
)

const probeUsage = "uso: app probe run | report"

func probeCommand() command {
	return command{
		name:    "probe",
		summary: "teste de viabilidade: run (uma passada pelas 27 UFs) | report (relatório em Markdown)",
		run: func(ctx context.Context, e env, args []string) int {
			return runProbe(ctx, e, args, caixa.BaseURL)
		},
	}
}

// runProbe recebe o endereço da Caixa à parte só para os testes apontarem para um
// servidor local. Fora dos testes, é sempre caixa.BaseURL: não há variável de ambiente.
func runProbe(ctx context.Context, e env, args []string, baseURL string) int {
	if len(args) != 1 || (args[0] != "run" && args[0] != "report") {
		fmt.Fprintln(e.stderr, probeUsage)
		return exitUsage
	}
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		e.log.Error("fuso de Brasília indisponível", "erro", err)
		return exitError
	}

	var bot botinfo.Bot
	if args[0] == "run" {
		if bot, err = botinfo.New(e.cfg.BotContact, e.cfg.BotInfoURL); err != nil {
			e.log.Error("o robô precisa se identificar antes de qualquer requisição", "erro", err)
			return exitError
		}
	}

	pool, err := db.Open(ctx, e.cfg.DatabaseURL)
	if err != nil {
		e.log.Error("banco indisponível", "erro", err)
		return exitError
	}
	defer pool.Close()

	fetcher := caixaFetcher{client: caixahttp.NewHTTPClient(), baseURL: baseURL, userAgent: bot.UserAgent(), log: e.log}
	svc := probe.NewService(fetcher, probepg.NewRepository(sqlc.New(pool)), clock.System{}, caixa.UFs, loc, e.cfg.ProbeSourceIP)

	if args[0] == "report" {
		summary, err := svc.Report(ctx)
		if err != nil {
			e.log.Error("falha ao montar o relatório", "erro", err)
			return exitError
		}
		fmt.Fprint(e.stdout, probe.RenderMarkdown(summary, clock.System{}.Now(), loc))
		return exitOK
	}

	result, err := svc.Run(ctx)
	e.log.Info("passada do probe", "validas", result.Valid, "falhas", result.Failed,
		"bloqueios", result.Blocked, "ja_sondadas_hoje", result.Skipped)
	switch {
	case errors.Is(err, probe.ErrBlocked), errors.Is(err, probe.ErrSuspended):
		e.log.Error("BLOQUEIO: não tente de novo hoje, não troque de rede e não mude o robô; ver docs/04-dados-caixa.md", "erro", err)
		return exitBlocked
	case err != nil:
		e.log.Error("passada interrompida", "erro", err)
		return exitError
	case result.Failed > 0:
		return exitError
	}
	return exitOK
}
