package postgres

import (
	"context"

	"imob/db/sqlc"
	"imob/internal/search"
)

// ListingsTile implementa search.TileReader.
func (r *Reader) ListingsTile(ctx context.Context, f search.Filter, z, x, y int, exactPrecisions []string) ([]byte, error) {
	p := toParams(f)
	return sqlc.New(r.pool).ListingsTile(ctx, sqlc.ListingsTileParams{Z: int32(z), X: int32(x), Y: int32(y),
		ExactPrecisions: exactPrecisions, Uf: p.uf, City: p.city, District: p.district, Types: p.types, Modes: p.modes,
		MinPrice: p.minPrice, MaxPrice: p.maxPrice, MinDiscount: p.minDiscount, Financing: p.financing,
		MinArea: p.minArea, MaxArea: p.maxArea, MinBedrooms: p.minBedrooms})
}

// ClustersTile implementa search.TileReader.
func (r *Reader) ClustersTile(ctx context.Context, f search.Filter, z, x, y int, cellMeters float64) ([]byte, error) {
	p := toParams(f)
	return sqlc.New(r.pool).ClustersTile(ctx, sqlc.ClustersTileParams{Z: int32(z), X: int32(x), Y: int32(y),
		CellM: cellMeters, Uf: p.uf, City: p.city, District: p.district, Types: p.types, Modes: p.modes,
		MinPrice: p.minPrice, MaxPrice: p.maxPrice, MinDiscount: p.minDiscount, Financing: p.financing,
		MinArea: p.minArea, MaxArea: p.maxArea, MinBedrooms: p.minBedrooms})
}
