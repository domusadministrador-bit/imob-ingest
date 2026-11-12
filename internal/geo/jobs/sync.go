// Package geojobs liga a sincronização da localização ao River. Só converte.
package geojobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"

	"imob/internal/geo"
)

// syncer é o que a tarefa precisa do caso de uso.
type syncer interface {
	Sync(ctx context.Context) (geo.SyncReport, error)
}

// SyncArgs: enfileira imóveis para o geocodificador e aplica os resultados.
type SyncArgs struct{}

func (SyncArgs) Kind() string { return "geo_sync" }

// InsertOpts: uma passada por vez; a próxima vem do agendamento.
func (SyncArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: 1, UniqueOpts: river.UniqueOpts{ByPeriod: time.Minute}}
}

// SyncWorker executa a passada.
type SyncWorker struct {
	river.WorkerDefaults[SyncArgs]
	s   syncer
	log *slog.Logger
}

// NewSyncWorker monta a tarefa.
func NewSyncWorker(s syncer, log *slog.Logger) *SyncWorker {
	return &SyncWorker{s: s, log: log}
}

func (*SyncWorker) Timeout(*river.Job[SyncArgs]) time.Duration { return 10 * time.Minute }

func (w *SyncWorker) Work(ctx context.Context, _ *river.Job[SyncArgs]) error {
	rep, err := w.s.Sync(ctx)
	if rep.Queued > 0 || rep.Applied > 0 || rep.Requeued > 0 {
		w.log.Info("localização", "enfileirados", rep.Queued, "aplicados", rep.Applied, "devolvidos_a_fila", rep.Requeued)
	}
	return err
}

// Periodic agenda a passada. Roda ao subir o worker: só mexe no banco.
func Periodic(every time.Duration) *river.PeriodicJob {
	return river.NewPeriodicJob(river.PeriodicInterval(every),
		func() (river.JobArgs, *river.InsertOpts) { return SyncArgs{}, nil },
		&river.PeriodicJobOpts{RunOnStart: true})
}
