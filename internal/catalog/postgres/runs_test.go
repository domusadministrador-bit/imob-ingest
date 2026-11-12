package postgres

import (
	"context"
	"strings"
	"testing"
	"time"

	"imob/internal/catalog"
	"imob/internal/platform/db/dbtest"
)

func TestRunsAndLastBlock(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	repo := NewRepository(pool)
	base := time.Date(2026, 11, 12, 7, 30, 0, 0, time.UTC)

	if _, found, err := repo.LastBlockAt(ctx); found || err != nil {
		t.Fatalf("sem bloqueio: found %v, erro %v", found, err)
	}
	listDate := time.Date(2026, 11, 12, 0, 0, 0, 0, time.UTC)
	sha := strings.Repeat("ab", 32)
	for _, r := range []catalog.Run{
		{UF: "RJ", StartedAt: base, FinishedAt: base.Add(time.Second), Status: catalog.RunFailed, HTTPStatus: 502, Error: "HTTP 502"},
		{UF: "RJ", StartedAt: base.Add(time.Minute), FinishedAt: base.Add(time.Minute), Status: catalog.RunOK, HTTPStatus: 200,
			Bytes: 900, SHA256: sha, ListDate: &listDate, Rows: 5, Initial: true},
		{UF: "SP", StartedAt: base.Add(2 * time.Minute), FinishedAt: base.Add(2 * time.Minute), Status: catalog.RunBlocked, HTTPStatus: 302},
	} {
		if err := repo.RecordRun(ctx, r); err != nil {
			t.Fatal(err)
		}
	}

	runs, err := repo.RunsBetween(ctx, "RJ", base.Add(-time.Hour), base.Add(time.Hour))
	if err != nil || len(runs) != 2 || runs[0].Status != catalog.RunFailed || runs[1].Rows != 5 || !runs[1].Initial || runs[1].SHA256 != sha {
		t.Errorf("tentativas do RJ = %+v, erro %v", runs, err)
	}
	if last, found, _ := repo.LastBlockAt(ctx); !found || !last.Equal(base.Add(2*time.Minute)) {
		t.Errorf("último bloqueio = %v (found %v)", last, found)
	}

	// Bloqueio visto pelo probe, mais recente, também conta: os dois saem do mesmo IP.
	probeBlock := base.Add(time.Hour)
	if _, err := pool.Exec(ctx, `INSERT INTO probe_requests (requested_at, uf, url, blocked, valid, latency_ms) VALUES ($1, 'AC', 'x', true, false, 1)`, probeBlock); err != nil {
		t.Fatal(err)
	}
	if last, found, _ := repo.LastBlockAt(ctx); !found || !last.Equal(probeBlock) {
		t.Errorf("último bloqueio com o probe = %v (found %v)", last, found)
	}
}
