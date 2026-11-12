// Package postgres guarda a fila do geocodificador e a localização dos imóveis, pelo
// código do sqlc.
package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"imob/db/sqlc"
	"imob/internal/geo"
)

const batchSize = 500

// Repository implementa geo.Repository.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository monta o repositório sobre o pool.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) ListingsToQueue(ctx context.Context, limit int) ([]geo.ListingAddress, error) {
	rows, err := sqlc.New(r.pool).ListListingsToGeocode(ctx, int32(limit))
	if err != nil {
		return nil, err
	}
	out := make([]geo.ListingAddress, len(rows))
	for i, row := range rows {
		out[i] = geo.ListingAddress{ID: row.ID.String(), UF: row.Uf, City: row.City, District: row.District,
			Address: row.Address, CityIBGE: row.CityIbge, CityName: row.CityName}
	}
	return out, nil
}

// QueueJobs cria ou atualiza as tarefas e grava a chave do prédio, numa transação.
func (r *Repository) QueueJobs(ctx context.Context, jobs []geo.Job) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := sqlc.New(tx)
		for start := 0; start < len(jobs); start += batchSize {
			chunk := jobs[start:min(start+batchSize, len(jobs))]
			upserts := make([]sqlc.UpsertGeocodeJobParams, len(chunk))
			keys := make([]sqlc.SetBuildingKeyParams, len(chunk))
			for i, j := range chunk {
				id, err := parseUUID(j.ListingID)
				if err != nil {
					return err
				}
				upserts[i] = sqlc.UpsertGeocodeJobParams{ListingID: id, Input: j.InputJSON, InputHash: j.InputHash}
				keys[i] = sqlc.SetBuildingKeyParams{ID: id, BuildingKey: nonEmpty(j.BuildingKey)}
			}
			if err := execBatch(q.UpsertGeocodeJob(ctx, upserts)); err != nil {
				return fmt.Errorf("enfileirar localização: %w", err)
			}
			if err := execBatch(q.SetBuildingKey(ctx, keys)); err != nil {
				return fmt.Errorf("gravar chave do prédio: %w", err)
			}
		}
		return nil
	})
}

func (r *Repository) FinishedJobs(ctx context.Context, limit int) ([]geo.FinishedJob, error) {
	rows, err := sqlc.New(r.pool).ListFinishedGeocodeJobs(ctx, int32(limit))
	if err != nil {
		return nil, err
	}
	out := make([]geo.FinishedJob, len(rows))
	for i, row := range rows {
		out[i] = geo.FinishedJob{ListingID: row.ListingID.String(), Failed: row.Status == "failed", Result: row.Result}
	}
	return out, nil
}

// ApplyLocations grava as localizações e marca as tarefas como aplicadas, numa transação.
func (r *Repository) ApplyLocations(ctx context.Context, locs []geo.Location) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := sqlc.New(tx)
		ids := make([]pgtype.UUID, 0, len(locs))
		for start := 0; start < len(locs); start += batchSize {
			chunk := locs[start:min(start+batchSize, len(locs))]
			params := make([]sqlc.ApplyLocationParams, len(chunk))
			for i, l := range chunk {
				id, err := parseUUID(l.ListingID)
				if err != nil {
					return err
				}
				ids = append(ids, id)
				params[i] = sqlc.ApplyLocationParams{ID: id, Lat: l.Lat, Lon: l.Lon, GeoPrecision: l.Precision,
					GeoRadiusM: l.RadiusM, GeoMatchedAddress: nonEmpty(l.MatchedAddress), GeoFound: l.Found,
					CensusSector: nonEmpty(l.CensusSector), AddressCount: l.AddressCount}
			}
			if err := execBatch(q.ApplyLocation(ctx, params)); err != nil {
				return fmt.Errorf("gravar localização: %w", err)
			}
		}
		return q.MarkGeocodeJobsApplied(ctx, ids)
	})
}

func (r *Repository) RequeueStuck(ctx context.Context, before time.Time) (int, error) {
	n, err := sqlc.New(r.pool).RequeueStuckGeocodeJobs(ctx, before)
	return int(n), err
}

// batchResults é o que os lotes gerados pelo sqlc oferecem.
type batchResults interface {
	Exec(func(int, error))
	Close() error
}

func execBatch(b batchResults) error {
	var first error
	b.Exec(func(_ int, err error) {
		if err != nil && first == nil {
			first = err
		}
	})
	if err := b.Close(); err != nil && first == nil {
		first = err
	}
	return first
}

func parseUUID(s string) (pgtype.UUID, error) {
	var id pgtype.UUID
	if err := id.Scan(s); err != nil {
		return id, fmt.Errorf("ID de imóvel inválido %q: %w", s, err)
	}
	return id, nil
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
