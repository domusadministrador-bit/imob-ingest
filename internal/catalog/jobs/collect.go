// Package catalogjobs liga a coleta ao River. Só converte: chama o caso de uso e traduz
// o resultado para a fila.
package catalogjobs

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"imob/internal/catalog"
)

// Queue é a fila da coleta. Com um trabalhador só, a passada diária e o "reprocessar"
// nunca rodam ao mesmo tempo: nunca saem duas requisições à Caixa juntas.
const Queue = "caixa"

// collector é o que as tarefas precisam do caso de uso.
type collector interface {
	RunDaily(ctx context.Context) ([]catalog.UFResult, error)
	RunUF(ctx context.Context, uf string) ([]catalog.UFResult, error)
}

// CollectDailyArgs é a passada diária pelas 27 UFs.
type CollectDailyArgs struct{}

func (CollectDailyArgs) Kind() string { return "collect_daily" }

// InsertOpts: uma tentativa só. As repetições (no máximo 2 por UF por dia) são do caso
// de uso, contadas no banco; as do River sairiam um segundo depois.
func (CollectDailyArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: Queue, MaxAttempts: 1}
}

// CollectUFArgs é o "reprocessar" de uma UF, pedido no admin.
type CollectUFArgs struct {
	UF string `json:"uf"`
}

func (CollectUFArgs) Kind() string { return "collect_uf" }

// InsertOpts: dois cliques seguidos no admin viram uma tarefa só.
func (CollectUFArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: Queue, MaxAttempts: 1,
		UniqueOpts: river.UniqueOpts{ByArgs: true, ByPeriod: 10 * time.Minute}}
}

// CollectDailyWorker executa a passada diária.
type CollectDailyWorker struct {
	river.WorkerDefaults[CollectDailyArgs]
	c   collector
	log *slog.Logger
}

// NewCollectDailyWorker monta a tarefa.
func NewCollectDailyWorker(c collector, log *slog.Logger) *CollectDailyWorker {
	return &CollectDailyWorker{c: c, log: log}
}

// Timeout: 27 UFs com espera e repetição passam bem de 1 minuto, o padrão do River.
func (*CollectDailyWorker) Timeout(*river.Job[CollectDailyArgs]) time.Duration { return 2 * time.Hour }

func (w *CollectDailyWorker) Work(ctx context.Context, _ *river.Job[CollectDailyArgs]) error {
	results, err := w.c.RunDaily(ctx)
	logResults(w.log, results)
	return jobError(err)
}

// CollectUFWorker executa o "reprocessar".
type CollectUFWorker struct {
	river.WorkerDefaults[CollectUFArgs]
	c   collector
	log *slog.Logger
}

// NewCollectUFWorker monta a tarefa.
func NewCollectUFWorker(c collector, log *slog.Logger) *CollectUFWorker {
	return &CollectUFWorker{c: c, log: log}
}

func (*CollectUFWorker) Timeout(*river.Job[CollectUFArgs]) time.Duration { return 10 * time.Minute }

func (w *CollectUFWorker) Work(ctx context.Context, job *river.Job[CollectUFArgs]) error {
	results, err := w.c.RunUF(ctx, job.Args.UF)
	logResults(w.log, results)
	return jobError(err)
}

// jobError cancela a tarefa diante de bloqueio ou suspensão: o River não pode repetir.
func jobError(err error) error {
	if errors.Is(err, catalog.ErrBlocked) || errors.Is(err, catalog.ErrSuspended) {
		return river.JobCancel(err)
	}
	return err
}

func logResults(log *slog.Logger, results []catalog.UFResult) {
	for _, r := range results {
		log.Info("coleta", "uf", r.UF, "situacao", r.Status, "aplicado", r.Apply.Applied,
			"novos", r.Apply.New, "eventos", r.Apply.Events, "erro", r.Error)
	}
}

// DailyAt agenda uma vez por dia, na hora local dada.
type DailyAt struct {
	Hour, Minute int
	Loc          *time.Location
}

// Next devolve a próxima ocorrência estritamente depois de current.
func (d DailyAt) Next(current time.Time) time.Time {
	local := current.In(d.Loc)
	next := time.Date(local.Year(), local.Month(), local.Day(), d.Hour, d.Minute, 0, 0, d.Loc)
	if !next.After(current) {
		next = next.AddDate(0, 0, 1)
	}
	return next
}

// PeriodicDaily é a passada diária no horário dado. Não roda ao subir o worker: cada
// reinício seria uma coleta a mais.
func PeriodicDaily(at DailyAt) *river.PeriodicJob {
	return river.NewPeriodicJob(at,
		func() (river.JobArgs, *river.InsertOpts) { return CollectDailyArgs{}, nil },
		&river.PeriodicJobOpts{RunOnStart: false})
}

// Enqueuer põe o "reprocessar" na fila.
type Enqueuer struct {
	client *river.Client[pgx.Tx]
}

// NewEnqueuer monta o enfileirador sobre um cliente do River (pode ser só de inserção).
func NewEnqueuer(client *river.Client[pgx.Tx]) *Enqueuer {
	return &Enqueuer{client: client}
}

// EnqueueCollectUF pede a coleta de uma UF.
func (e *Enqueuer) EnqueueCollectUF(ctx context.Context, uf string) error {
	_, err := e.client.Insert(ctx, CollectUFArgs{UF: uf}, nil)
	return err
}
