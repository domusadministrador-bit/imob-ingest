package catalogjobs

import (
	"context"
	"errors"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/mock"

	"imob/internal/catalog"
	"imob/internal/platform/db/dbtest"
	applog "imob/internal/platform/log"
)

func TestDailyAtNext(t *testing.T) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	at := DailyAt{Hour: 4, Minute: 30, Loc: loc}
	cases := []struct{ now, want time.Time }{
		{time.Date(2026, 11, 12, 6, 0, 0, 0, time.UTC), time.Date(2026, 11, 12, 7, 30, 0, 0, time.UTC)},  // 03:00 → hoje 04:30
		{time.Date(2026, 11, 12, 7, 30, 0, 0, time.UTC), time.Date(2026, 11, 13, 7, 30, 0, 0, time.UTC)}, // 04:30 em ponto → amanhã
		{time.Date(2026, 11, 12, 20, 0, 0, 0, time.UTC), time.Date(2026, 11, 13, 7, 30, 0, 0, time.UTC)}, // 17:00 → amanhã
	}
	for _, c := range cases {
		if got := at.Next(c.now); !got.Equal(c.want) {
			t.Errorf("Next(%v) = %v, esperado %v", c.now, got.UTC(), c.want)
		}
	}
}

// Bloqueio e suspensão cancelam a tarefa: o River não repete. Outro erro segue como erro.
func TestWorkersMapErrors(t *testing.T) {
	cases := []struct {
		err        error
		wantCancel bool
	}{
		{nil, false},
		{catalog.ErrBlocked, true},
		{catalog.ErrSuspended, true},
		{errors.New("banco fora"), false},
	}
	for _, c := range cases {
		col := newMockcollector(t)
		col.EXPECT().RunUF(mock.Anything, "RJ").Return(nil, c.err).Once()
		err := NewCollectUFWorker(col, applog.Discard()).Work(context.Background(), &river.Job[CollectUFArgs]{Args: CollectUFArgs{UF: "RJ"}})
		var cancel *rivertype.JobCancelError
		if errors.As(err, &cancel) != c.wantCancel {
			t.Errorf("erro %v: cancelada = %v, esperado %v", c.err, errors.As(err, &cancel), c.wantCancel)
		}
		if c.err != nil && !errors.Is(err, c.err) {
			t.Errorf("erro %v se perdeu: %v", c.err, err)
		}
	}
}

func TestInsertOpts(t *testing.T) {
	if o := (CollectDailyArgs{}).InsertOpts(); o.Queue != Queue || o.MaxAttempts != 1 {
		t.Errorf("passada diária: %+v", o)
	}
	if o := (CollectUFArgs{}).InsertOpts(); o.Queue != Queue || o.MaxAttempts != 1 || !o.UniqueOpts.ByArgs {
		t.Errorf("reprocessar: %+v", o)
	}
}

// O "reprocessar" enfileirado é executado pelo River, com o Postgres real.
func TestEnqueuedRetryRunsThroughRiver(t *testing.T) {
	pool := dbtest.New(t)
	col := newMockcollector(t)
	col.EXPECT().RunUF(mock.Anything, "SP").Return([]catalog.UFResult{{UF: "SP", Status: catalog.RunOK}}, nil).Once()

	workers := river.NewWorkers()
	river.AddWorker(workers, NewCollectUFWorker(col, applog.Discard()))
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues:  map[string]river.QueueConfig{Queue: {MaxWorkers: 1}},
		Workers: workers,
		Logger:  applog.Discard(),
	})
	if err != nil {
		t.Fatal(err)
	}
	events, cancel := client.Subscribe(river.EventKindJobCompleted, river.EventKindJobFailed, river.EventKindJobCancelled)
	defer cancel()
	ctx := context.Background()
	if err := client.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer client.Stop(ctx)

	if err := NewEnqueuer(client).EnqueueCollectUF(ctx, "SP"); err != nil {
		t.Fatal(err)
	}
	select {
	case ev := <-events:
		if ev.Kind != river.EventKindJobCompleted || ev.Job.Kind != "collect_uf" {
			t.Errorf("evento %s da tarefa %s", ev.Kind, ev.Job.Kind)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("o reprocessar não foi executado")
	}
}
