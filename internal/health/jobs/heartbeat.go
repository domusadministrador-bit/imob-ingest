// Package healthjobs é a tarefa de exemplo do worker: confere periodicamente que o
// sistema está de pé. Só converte: chama health.Service.Check e registra o resultado.
package healthjobs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	"imob/internal/health"
)

// HeartbeatArgs são os argumentos (nenhum) da tarefa.
type HeartbeatArgs struct{}

// Kind identifica a tarefa na fila.
func (HeartbeatArgs) Kind() string { return "heartbeat" }

// checker é o que esta tarefa precisa do caso de uso.
type checker interface {
	Check(ctx context.Context) health.Report
}

// HeartbeatWorker executa a tarefa.
type HeartbeatWorker struct {
	river.WorkerDefaults[HeartbeatArgs]
	svc checker
	log *slog.Logger
}

// NewHeartbeatWorker monta a tarefa.
func NewHeartbeatWorker(svc checker, log *slog.Logger) *HeartbeatWorker {
	return &HeartbeatWorker{svc: svc, log: log}
}

// Work confere a saúde. Falha devolve erro, e o River tenta de novo depois.
func (w *HeartbeatWorker) Work(ctx context.Context, _ *river.Job[HeartbeatArgs]) error {
	report := w.svc.Check(ctx)
	if !report.Ready() {
		return fmt.Errorf("sistema indisponível: %w", report.Err)
	}
	w.log.Info("heartbeat", "banco", report.Database)
	return nil
}

// Periodic agenda a tarefa a cada intervalo, começando assim que o worker sobe.
func Periodic(every time.Duration) *river.PeriodicJob {
	return river.NewPeriodicJob(
		river.PeriodicInterval(every),
		func() (river.JobArgs, *river.InsertOpts) { return HeartbeatArgs{}, nil },
		&river.PeriodicJobOpts{RunOnStart: true},
	)
}
