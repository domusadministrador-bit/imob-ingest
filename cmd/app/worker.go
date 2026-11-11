package main

import (
	"context"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"imob/internal/health"
	healthjobs "imob/internal/health/jobs"
	"imob/internal/platform/clock"
	"imob/internal/platform/db"
)

func workerCommand() command {
	return command{
		name:    "worker",
		summary: "executa as tarefas da fila (River)",
		run:     runWorker,
	}
}

func runWorker(ctx context.Context, e env, _ []string) int {
	pool, err := db.Open(ctx, e.cfg.DatabaseURL)
	if err != nil {
		e.log.Error("banco indisponível", "erro", err)
		return exitError
	}
	defer pool.Close()

	workers := river.NewWorkers()
	river.AddWorker(workers, healthjobs.NewHeartbeatWorker(health.NewService(pool, clock.System{}), e.log))

	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues:       map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 10}},
		Workers:      workers,
		PeriodicJobs: []*river.PeriodicJob{healthjobs.Periodic(e.cfg.HeartbeatEvery)},
		Logger:       e.log,
	})
	if err != nil {
		e.log.Error("falha ao montar a fila", "erro", err)
		return exitError
	}
	if err := client.Start(ctx); err != nil {
		e.log.Error("falha ao iniciar a fila", "erro", err)
		return exitError
	}
	e.log.Info("worker no ar")

	<-ctx.Done()
	e.log.Info("encerrando o worker")
	stopCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := client.Stop(stopCtx); err != nil {
		e.log.Error("o worker não encerrou a tempo", "erro", err)
		return exitError
	}
	return exitOK
}
