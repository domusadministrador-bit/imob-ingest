package postgres

import (
	"context"

	"imob/db/sqlc"
	"imob/internal/geo"
)

// PrecisionCounts implementa geo.QualityReader.
func (r *Repository) PrecisionCounts(ctx context.Context) ([]geo.PrecisionCount, error) {
	rows, err := sqlc.New(r.pool).CountListingsByPrecision(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]geo.PrecisionCount, len(rows))
	for i, row := range rows {
		out[i] = geo.PrecisionCount{UF: row.Uf, Precision: row.GeoPrecision, Listings: int(row.Listings)}
	}
	return out, nil
}

// QueueCounts implementa geo.QualityReader.
func (r *Repository) QueueCounts(ctx context.Context) (map[string]int, error) {
	rows, err := sqlc.New(r.pool).CountGeocodeJobsByStatus(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]int, len(rows))
	for _, row := range rows {
		out[row.Status] = int(row.Jobs)
	}
	return out, nil
}
