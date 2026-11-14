package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"imob/db/sqlc"
	"imob/internal/search"
)

// Listings implementa search.DetailReader. IDs que não são UUID são ignorados (não existem).
func (r *Reader) Listings(ctx context.Context, ids []string, recentSince time.Time) ([]search.DetailRow, error) {
	uuids := make([]pgtype.UUID, 0, len(ids))
	for _, id := range ids {
		var u pgtype.UUID
		if u.Scan(id) == nil {
			uuids = append(uuids, u)
		}
	}
	if len(uuids) == 0 {
		return nil, nil
	}
	rows, err := sqlc.New(r.pool).GetListingsByIDs(ctx, sqlc.GetListingsByIDsParams{RecentSince: recentSince, Ids: uuids})
	if err != nil {
		return nil, err
	}
	out := make([]search.DetailRow, len(rows))
	for i, row := range rows {
		out[i] = search.DetailRow{
			Row: search.Row{ID: row.ID.String(), CaixaID: row.CaixaID, UF: row.Uf, City: row.City, District: row.District,
				CityIBGE: row.CityIbge, CityName: row.CityName, PriceCents: row.PriceCents, AppraisalCents: row.AppraisalCents,
				DiscountBP: row.DiscountBp, AcceptsFinancing: row.AcceptsFinancing, PropertyType: row.PropertyType,
				AreaTotalDM2: row.AreaTotalDm2, AreaPrivateDM2: row.AreaPrivateDm2, AreaLandDM2: row.AreaLandDm2,
				Bedrooms: row.Bedrooms, ParkingSpots: row.ParkingSpots, SaleMode: row.SaleMode,
				FirstSeenOn: row.FirstSeenOn, FromInitialLoad: row.FromInitialLoad, Lat: row.Lat, Lon: row.Lon,
				Precision: row.GeoPrecision, RadiusM: row.GeoRadiusM, PriceDropped: row.PriceDropped, SourceURL: row.SourceUrl},
			DetailFields: search.DetailFields{Address: row.Address, Description: row.Description,
				SaleModeText: row.SaleModeText, LastSeenOn: row.LastSeenOn, Status: row.Status,
				MissingSince: row.MissingSince, RemovedOn: row.RemovedOn, MatchedAddress: deref(row.GeoMatchedAddress),
				CensusSector: deref(row.CensusSector), AddressCount: row.AddressCount},
		}
	}
	return out, nil
}

// History implementa search.DetailReader.
func (r *Reader) History(ctx context.Context, id string) (search.History, error) {
	var u pgtype.UUID
	if u.Scan(id) != nil {
		return search.History{}, search.ErrNotFound
	}
	q := sqlc.New(r.pool)
	exists, err := q.ListingExists(ctx, u)
	if err != nil {
		return search.History{}, err
	}
	if !exists {
		return search.History{}, search.ErrNotFound
	}
	hist, err := q.GetListingHistory(ctx, u)
	if err != nil {
		return search.History{}, err
	}
	events, err := q.GetListingEvents(ctx, u)
	if err != nil {
		return search.History{}, err
	}
	h := search.History{Entries: make([]search.HistoryEntry, len(hist)), Events: make([]search.Event, len(events))}
	for i, e := range hist {
		h.Entries[i] = search.HistoryEntry{ListDate: e.ListGeneratedOn, PriceCents: e.PriceCents, DiscountBP: e.DiscountBp, SaleMode: e.SaleMode}
	}
	for i, e := range events {
		h.Events[i] = search.Event{ListingID: id, Kind: e.Kind, ListDate: e.ListGeneratedOn, Detail: json.RawMessage(e.Detail),
			FromInitialLoad: e.FromInitialLoad}
	}
	return h, nil
}

// EventsAfter implementa search.DetailReader.
func (r *Reader) EventsAfter(ctx context.Context, afterID int64, limit int) ([]search.Event, error) {
	rows, err := sqlc.New(r.pool).GetEventsAfter(ctx, sqlc.GetEventsAfterParams{AfterID: afterID, PageSize: int32(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]search.Event, len(rows))
	for i, e := range rows {
		out[i] = search.Event{ID: e.ID, ListingID: e.ListingID.String(), Kind: e.Kind, ListDate: e.ListGeneratedOn,
			Detail: json.RawMessage(e.Detail), FromInitialLoad: e.FromInitialLoad, RecordedAt: e.CreatedAt}
	}
	return out, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
