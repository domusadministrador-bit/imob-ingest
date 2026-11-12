// Comando app: o binário único do Imob.
//
// É a camada de composição (AGENTS.md, seção 5): o único lugar que conhece as
// implementações concretas e liga os módulos entre si.
//
// Uso:
//
//	app <subcomando> [argumentos]
//
// Códigos de saída: 0 = certo; 1 = erro; 2 = bloqueio da Caixa ou coleta suspensa
// (só o probe); 64 = uso incorreto.
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	_ "time/tzdata" // o probe conta os dias no horário de Brasília, mesmo em imagem sem zoneinfo

	"imob/internal/platform/config"
	applog "imob/internal/platform/log"
)

const (
	exitOK      = 0
	exitError   = 1
	exitBlocked = 2
	exitUsage   = 64
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

// env é o que todo subcomando recebe.
type env struct {
	cfg    config.Config
	log    *slog.Logger
	stdout io.Writer
	stderr io.Writer
}

type command struct {
	name    string
	summary string
	run     func(ctx context.Context, e env, args []string) int
}

func commands() []command {
	return []command{
		apiCommand(),
		workerCommand(),
		probeCommand(),
		importCommand(),
		openapiCommand(),
	}
}

func run(ctx context.Context, args []string, getenv func(string) string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		usage(stderr)
		if len(args) == 0 {
			return exitUsage
		}
		return exitOK
	}

	var cmd *command
	for _, c := range commands() {
		if c.name == args[0] {
			cmd = &c
			break
		}
	}
	if cmd == nil {
		fmt.Fprintf(stderr, "subcomando desconhecido: %q\n\n", args[0])
		usage(stderr)
		return exitUsage
	}

	cfg, err := config.Load(getenv)
	if err != nil {
		fmt.Fprintf(stderr, "configuração inválida:\n%v\n", err)
		return exitError
	}
	logger := applog.New(stderr, cfg.LogLevel).With("cmd", cmd.name)
	return cmd.run(ctx, env{cfg: cfg, log: logger, stdout: stdout, stderr: stderr}, args[1:])
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "uso: app <subcomando> [argumentos]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "subcomandos:")
	for _, c := range commands() {
		fmt.Fprintf(w, "  %-10s %s\n", c.name, c.summary)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "configuração: variáveis de ambiente, ver .env.example")
}
