package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"imob/db/sqlc"
	"imob/internal/catalog"
)

// RecordRun grava uma tentativa de coleta em collection_runs.
func (r *Repository) RecordRun(ctx context.Context, run catalog.Run) error {
	finished := run.FinishedAt
	return sqlc.New(r.pool).InsertCollectionRun(ctx, sqlc.InsertCollectionRunParams{
		Uf:              run.UF,
		StartedAt:       run.StartedAt,
		FinishedAt:      &finished,
		Status:          run.Status,
		HttpStatus:      nonZero32(int32(run.HTTPStatus)),
		Bytes:           nonZero64(run.Bytes),
		FileSha256:      nonEmpty(run.SHA256),
		ListGeneratedOn: run.ListDate,
		Rows:            nonZero32(int32(run.Rows)),
		Error:           nonEmpty(run.Error),
		IsInitialLoad:   run.Initial,
	})
}

// RunsBetween devolve as tentativas de uma UF no intervalo [from, to).
func (r *Repository) RunsBetween(ctx context.Context, uf string, from, to time.Time) ([]catalog.Run, error) {
	rows, err := sqlc.New(r.pool).ListCollectionRunsBetween(ctx, sqlc.ListCollectionRunsBetweenParams{Uf: uf, FromTime: from, ToTime: to})
	if err != nil {
		return nil, err
	}
	runs := make([]catalog.Run, len(rows))
	for i, row := range rows {
		runs[i] = catalog.Run{UF: row.Uf, StartedAt: row.StartedAt, Status: row.Status, ListDate: row.ListGeneratedOn,
			Initial: row.IsInitialLoad}
		if row.FinishedAt != nil {
			runs[i].FinishedAt = *row.FinishedAt
		}
		if row.HttpStatus != nil {
			runs[i].HTTPStatus = int(*row.HttpStatus)
		}
		if row.Bytes != nil {
			runs[i].Bytes = *row.Bytes
		}
		if row.FileSha256 != nil {
			runs[i].SHA256 = *row.FileSha256
		}
		if row.Rows != nil {
			runs[i].Rows = int(*row.Rows)
		}
		if row.Error != nil {
			runs[i].Error = *row.Error
		}
	}
	return runs, nil
}

// LastBlockAt devolve o bloqueio mais recente visto pela coleta ou pelo probe.
func (r *Repository) LastBlockAt(ctx context.Context) (time.Time, bool, error) {
	at, err := sqlc.New(r.pool).GetLastBlockAt(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	return at.UTC(), true, nil
}

func nonZero32(v int32) *int32 {
	if v == 0 {
		return nil
	}
	return &v
}

func nonZero64(v int64) *int64 {
	if v == 0 {
		return nil
	}
	return &v
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
