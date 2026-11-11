package healthjobs

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/stretchr/testify/mock"

	"imob/internal/health"
	"imob/internal/platform/db/dbtest"
	applog "imob/internal/platform/log"
)

func TestWork(t *testing.T) {
	cases := map[string]struct {
		report  health.Report
		wantErr bool
	}{
		"pronto":    {health.Report{Status: health.StatusOK, Database: health.StatusOK}, false},
		"sem banco": {health.Report{Status: health.StatusDown, Database: health.StatusDown, Err: errors.New("x")}, true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			svc := newMockchecker(t)
			svc.EXPECT().Check(mock.Anything).Return(c.report).Once()
			err := NewHeartbeatWorker(svc, applog.Discard()).Work(context.Background(), &river.Job[HeartbeatArgs]{})
			if (err != nil) != c.wantErr {
				t.Errorf("erro = %v, esperado erro: %v", err, c.wantErr)
			}
		})
	}
}

// A tarefa inserida na fila é executada pelo River, com o Postgres real.
func TestHeartbeatRunsThroughRiver(t *testing.T) {
	pool := dbtest.New(t)
	svc := newMockchecker(t)
	svc.EXPECT().Check(mock.Anything).Return(health.Report{Status: health.StatusOK, Database: health.StatusOK}).Once()

	workers := river.NewWorkers()
	river.AddWorker(workers, NewHeartbeatWorker(svc, applog.Discard()))
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues:  map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: 1}},
		Workers: workers,
		Logger:  applog.Discard(),
	})
	if err != nil {
		t.Fatal(err)
	}
	events, cancel := client.Subscribe(river.EventKindJobCompleted, river.EventKindJobFailed)
	defer cancel()

	ctx := context.Background()
	if err := client.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer client.Stop(ctx)

	if _, err := client.Insert(ctx, HeartbeatArgs{}, nil); err != nil {
		t.Fatal(err)
	}
	select {
	case ev := <-events:
		if ev.Kind != river.EventKindJobCompleted || ev.Job.Kind != "heartbeat" {
			t.Errorf("evento = %s da tarefa %s", ev.Kind, ev.Job.Kind)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("a tarefa não foi executada")
	}
}
