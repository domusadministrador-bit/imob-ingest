package postgres

import (
	"context"

	"imob/db/sqlc"
	"imob/internal/catalog"
)

// LastRuns devolve a última tentativa de coleta de cada UF.
func (r *Repository) LastRuns(ctx context.Context) (map[string]catalog.Run, error) {
	rows, err := sqlc.New(r.pool).AdminLastRuns(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]catalog.Run, len(rows))
	for _, row := range rows {
		run := catalog.Run{UF: row.Uf, StartedAt: row.StartedAt, Status: row.Status}
		if row.Error != nil {
			run.Error = *row.Error
		}
		out[row.Uf] = run
	}
	return out, nil
}

// LastAppliedFiles devolve até os dois últimos arquivos aplicados de cada UF.
func (r *Repository) LastAppliedFiles(ctx context.Context) (map[string][]catalog.AppliedFile, error) {
	rows, err := sqlc.New(r.pool).AdminLastAppliedFiles(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string][]catalog.AppliedFile{}
	for _, row := range rows {
		f := catalog.AppliedFile{ListDate: row.ListGeneratedOn}
		if row.Rows != nil {
			f.Rows = int(*row.Rows)
		}
		out[row.Uf] = append(out[row.Uf], f)
	}
	return out, nil
}

// ListingCounts devolve os imóveis ativos e ausentes de cada UF.
func (r *Repository) ListingCounts(ctx context.Context) (map[string]catalog.ListingCount, error) {
	rows, err := sqlc.New(r.pool).AdminListingCounts(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]catalog.ListingCount, len(rows))
	for _, row := range rows {
		out[row.Uf] = catalog.ListingCount{Active: int(row.Active), Missing: int(row.Missing)}
	}
	return out, nil
}

// SaleModeCounts devolve os imóveis ativos por modalidade.
func (r *Repository) SaleModeCounts(ctx context.Context) ([]catalog.ModeCount, error) {
	rows, err := sqlc.New(r.pool).AdminSaleModeCounts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]catalog.ModeCount, len(rows))
	for i, row := range rows {
		out[i] = catalog.ModeCount{Mode: row.SaleMode, Listings: int(row.Listings)}
	}
	return out, nil
}

// UnknownSaleModes devolve os textos de modalidade que o leitor não conhece.
func (r *Repository) UnknownSaleModes(ctx context.Context) ([]catalog.ModeCount, error) {
	rows, err := sqlc.New(r.pool).AdminUnknownSaleModes(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]catalog.ModeCount, len(rows))
	for i, row := range rows {
		out[i] = catalog.ModeCount{Mode: row.SaleModeText, Listings: int(row.Listings)}
	}
	return out, nil
}
