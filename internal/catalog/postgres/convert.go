package postgres

import (
	"encoding/json"

	"imob/db/sqlc"
	"imob/internal/catalog"
)

func toListings(rows []sqlc.Listing) []catalog.Listing {
	out := make([]catalog.Listing, len(rows))
	for i, r := range rows {
		out[i] = catalog.Listing{
			Item: catalog.Item{
				CaixaID: r.CaixaID, UF: r.Uf, City: r.City, District: r.District, Address: r.Address,
				PriceCents: r.PriceCents, AppraisalCents: r.AppraisalCents, DiscountBP: r.DiscountBp,
				AcceptsFinancing: r.AcceptsFinancing, Description: r.Description, PropertyType: r.PropertyType,
				AreaTotalDM2: r.AreaTotalDm2, AreaPrivateDM2: r.AreaPrivateDm2, AreaLandDM2: r.AreaLandDm2,
				Bedrooms: r.Bedrooms, ParkingSpots: r.ParkingSpots, SaleMode: r.SaleMode,
				SaleModeText: r.SaleModeText, SourceURL: r.SourceUrl, Extra: fromJSON(r.Extra),
			},
			CityIBGE:        r.CityIbge,
			FirstSeenOn:     r.FirstSeenOn,
			LastSeenOn:      r.LastSeenOn,
			FromInitialLoad: r.FromInitialLoad,
			Status:          r.Status,
			MissingSince:    r.MissingSince,
			RemovedOn:       r.RemovedOn,
		}
	}
	return out
}

func toInsert(l catalog.Listing) sqlc.InsertListingsParams {
	extra, _ := toJSONOrNil(l.Extra)
	return sqlc.InsertListingsParams{
		CaixaID: l.CaixaID, Uf: l.UF, City: l.City, District: l.District, Address: l.Address,
		CityIbge: l.CityIBGE, PriceCents: l.PriceCents, AppraisalCents: l.AppraisalCents,
		DiscountBp: l.DiscountBP, AcceptsFinancing: l.AcceptsFinancing, Description: l.Description,
		PropertyType: l.PropertyType, AreaTotalDm2: l.AreaTotalDM2, AreaPrivateDm2: l.AreaPrivateDM2,
		AreaLandDm2: l.AreaLandDM2, Bedrooms: l.Bedrooms, ParkingSpots: l.ParkingSpots,
		SaleMode: l.SaleMode, SaleModeText: l.SaleModeText, SourceUrl: l.SourceURL, Extra: extra,
		FirstSeenOn: l.FirstSeenOn, LastSeenOn: l.LastSeenOn, FromInitialLoad: l.FromInitialLoad,
		Status: l.Status, MissingSince: l.MissingSince, RemovedOn: l.RemovedOn,
	}
}

func toUpdate(l catalog.Listing) sqlc.UpdateListingParams {
	extra, _ := toJSONOrNil(l.Extra)
	return sqlc.UpdateListingParams{
		CaixaID: l.CaixaID, Uf: l.UF, City: l.City, District: l.District, Address: l.Address,
		CityIbge: l.CityIBGE, PriceCents: l.PriceCents, AppraisalCents: l.AppraisalCents,
		DiscountBp: l.DiscountBP, AcceptsFinancing: l.AcceptsFinancing, Description: l.Description,
		PropertyType: l.PropertyType, AreaTotalDm2: l.AreaTotalDM2, AreaPrivateDm2: l.AreaPrivateDM2,
		AreaLandDm2: l.AreaLandDM2, Bedrooms: l.Bedrooms, ParkingSpots: l.ParkingSpots,
		SaleMode: l.SaleMode, SaleModeText: l.SaleModeText, SourceUrl: l.SourceURL, Extra: extra,
		LastSeenOn: l.LastSeenOn, Status: l.Status, MissingSince: l.MissingSince, RemovedOn: l.RemovedOn,
	}
}

// toJSON codifica o detalhe de um evento; detalhe vazio vira {}.
func toJSON(v map[string]any) ([]byte, error) {
	if len(v) == 0 {
		return []byte("{}"), nil
	}
	return json.Marshal(v)
}

// toJSONOrNil codifica as colunas extras; sem extras, a coluna fica nula.
func toJSONOrNil(v map[string]string) ([]byte, error) {
	if len(v) == 0 {
		return nil, nil
	}
	return json.Marshal(v)
}

func fromJSON(b []byte) map[string]string {
	if len(b) == 0 {
		return nil
	}
	var m map[string]string
	if json.Unmarshal(b, &m) != nil {
		return nil
	}
	return m
}
