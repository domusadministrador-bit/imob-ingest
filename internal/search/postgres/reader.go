// Package postgres lê o catálogo para a busca, pelo código do sqlc.
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"imob/db/sqlc"
	"imob/internal/search"
)

// Reader implementa search.Reader.
type Reader struct {
	pool *pgxpool.Pool
}

// NewReader monta o leitor sobre o pool.
func NewReader(pool *pgxpool.Pool) *Reader { return &Reader{pool: pool} }

// filterParams são os parâmetros comuns às consultas da busca.
type filterParams struct {
	uf, city, district             *string
	types, modes                   []string
	minPrice, maxPrice             *int64
	minDiscount                    *int32
	financing                      *bool
	minArea, maxArea               *int64
	minBedrooms                    *int32
	minLat, maxLat, minLon, maxLon *float64
}

func toParams(f search.Filter) filterParams {
	p := filterParams{uf: nonEmpty(f.UF), city: nonEmpty(f.City), district: nonEmpty(f.District),
		types: f.Types, modes: f.Modes, minPrice: f.MinPriceCents, maxPrice: f.MaxPriceCents,
		minDiscount: f.MinDiscountBP, financing: f.Financing, minArea: f.MinAreaDM2, maxArea: f.MaxAreaDM2,
		minBedrooms: f.MinBedrooms}
	if b := f.BBox; b != nil {
		p.minLat, p.maxLat, p.minLon, p.maxLon = &b.MinLat, &b.MaxLat, &b.MinLon, &b.MaxLon
	}
	return p
}

func (r *Reader) Search(ctx context.Context, f search.Filter, sort search.Sort, after *search.Keyset, limit int, recentSince time.Time) ([]search.Row, error) {
	q := sqlc.New(r.pool)
	p := toParams(f)
	var afterID pgtype.UUID
	if after != nil {
		if err := afterID.Scan(after.ID); err != nil {
			return nil, &search.FilterError{Field: "cursor", Reason: "cursor inválido"}
		}
	}
	var rows []sqlc.SearchRecentRow
	switch sort {
	case search.SortPrice:
		var afterPrice *int64
		if after != nil {
			afterPrice = after.Price
		}
		got, err := q.SearchCheapest(ctx, sqlc.SearchCheapestParams{RecentSince: recentSince, Uf: p.uf, City: p.city,
			District: p.district, Types: p.types, Modes: p.modes, MinPrice: p.minPrice, MaxPrice: p.maxPrice,
			MinDiscount: p.minDiscount, Financing: p.financing, MinArea: p.minArea, MaxArea: p.maxArea,
			MinBedrooms: p.minBedrooms, MinLat: p.minLat, MaxLat: p.maxLat, MinLon: p.minLon, MaxLon: p.maxLon,
			AfterPrice: afterPrice, AfterID: afterID, PageSize: int32(limit)})
		if err != nil {
			return nil, err
		}
		for _, g := range got {
			rows = append(rows, sqlc.SearchRecentRow(g))
		}
	case search.SortDiscount:
		var afterDiscount *int32
		if after != nil {
			afterDiscount = after.Discount
		}
		got, err := q.SearchDiscount(ctx, sqlc.SearchDiscountParams{RecentSince: recentSince, Uf: p.uf, City: p.city,
			District: p.district, Types: p.types, Modes: p.modes, MinPrice: p.minPrice, MaxPrice: p.maxPrice,
			MinDiscount: p.minDiscount, Financing: p.financing, MinArea: p.minArea, MaxArea: p.maxArea,
			MinBedrooms: p.minBedrooms, MinLat: p.minLat, MaxLat: p.maxLat, MinLon: p.minLon, MaxLon: p.maxLon,
			AfterDiscount: afterDiscount, AfterID: afterID, PageSize: int32(limit)})
		if err != nil {
			return nil, err
		}
		for _, g := range got {
			rows = append(rows, sqlc.SearchRecentRow(g))
		}
	default:
		var afterDate *time.Time
		if after != nil {
			afterDate = after.Date
		}
		got, err := q.SearchRecent(ctx, sqlc.SearchRecentParams{RecentSince: recentSince, Uf: p.uf, City: p.city,
			District: p.district, Types: p.types, Modes: p.modes, MinPrice: p.minPrice, MaxPrice: p.maxPrice,
			MinDiscount: p.minDiscount, Financing: p.financing, MinArea: p.minArea, MaxArea: p.maxArea,
			MinBedrooms: p.minBedrooms, MinLat: p.minLat, MaxLat: p.maxLat, MinLon: p.minLon, MaxLon: p.maxLon,
			AfterDate: afterDate, AfterID: afterID, PageSize: int32(limit)})
		if err != nil {
			return nil, err
		}
		rows = got
	}
	out := make([]search.Row, len(rows))
	for i, row := range rows {
		out[i] = search.Row{ID: row.ID.String(), CaixaID: row.CaixaID, UF: row.Uf, City: row.City,
			District: row.District, CityName: row.CityName, PriceCents: row.PriceCents,
			AppraisalCents: row.AppraisalCents, DiscountBP: row.DiscountBp, AcceptsFinancing: row.AcceptsFinancing,
			PropertyType: row.PropertyType, AreaTotalDM2: row.AreaTotalDm2, AreaPrivateDM2: row.AreaPrivateDm2,
			AreaLandDM2: row.AreaLandDm2, Bedrooms: row.Bedrooms, ParkingSpots: row.ParkingSpots,
			SaleMode: row.SaleMode, FirstSeenOn: row.FirstSeenOn, FromInitialLoad: row.FromInitialLoad,
			Lat: row.Lat, Lon: row.Lon, Precision: row.GeoPrecision, RadiusM: row.GeoRadiusM,
			PriceDropped: row.PriceDropped, SourceURL: row.SourceUrl}
	}
	return out, nil
}

func (r *Reader) MapPoints(ctx context.Context, f search.Filter) ([]search.MapPoint, error) {
	p := toParams(f)
	rows, err := sqlc.New(r.pool).SearchMapPoints(ctx, sqlc.SearchMapPointsParams{Uf: p.uf, City: p.city,
		District: p.district, Types: p.types, Modes: p.modes, MinPrice: p.minPrice, MaxPrice: p.maxPrice,
		MinDiscount: p.minDiscount, Financing: p.financing, MinArea: p.minArea, MaxArea: p.maxArea,
		MinBedrooms: p.minBedrooms})
	if err != nil {
		return nil, err
	}
	out := make([]search.MapPoint, 0, len(rows))
	for _, row := range rows {
		if row.GeoPrecision == "none" {
			continue
		}
		out = append(out, search.MapPoint{ID: row.ID.String(), PriceCents: row.PriceCents, DiscountBP: row.DiscountBp,
			PropertyType: row.PropertyType,
			Location:     search.Location{Lat: row.Lat, Lon: row.Lon, Precision: row.GeoPrecision, RadiusM: row.GeoRadiusM}})
	}
	return out, nil
}

func (r *Reader) Places(ctx context.Context, q string, limit int) ([]search.PlaceRow, error) {
	rows, err := sqlc.New(r.pool).SearchPlaces(ctx, sqlc.SearchPlacesParams{Q: q, PageSize: int32(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]search.PlaceRow, len(rows))
	for i, row := range rows {
		out[i] = search.PlaceRow{Kind: row.Kind, UF: row.Uf, City: row.City, District: row.District,
			IBGEName: row.IbgeName, Listings: int(row.Listings)}
	}
	return out, nil
}

func (r *Reader) LatestListDate(ctx context.Context) (time.Time, bool, error) {
	d, err := sqlc.New(r.pool).GetLatestListDate(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, false, nil
	}
	return d, err == nil, err
}

func nonEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
