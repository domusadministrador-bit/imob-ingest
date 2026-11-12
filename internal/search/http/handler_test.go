package searchhttp

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/stretchr/testify/mock"

	"imob/internal/search"
)

func TestListingsConvertsParams(t *testing.T) {
	svc := newMocksearcher(t)
	svc.EXPECT().Search(mock.Anything, mock.MatchedBy(func(f search.Filter) bool {
		return f.UF == "RJ" && slices.Equal(f.Types, []string{"house", "apartment"}) &&
			*f.MinDiscountBP == 4000 && *f.MinAreaDM2 == 5000 && *f.MinPriceCents == 10000000 &&
			*f.Financing && *f.MinBedrooms == 2 && f.BBox != nil && f.BBox.MinLon == -43.3 && f.BBox.MaxLat == -22.8
	}), search.SortPrice, "abc", 10).Return(search.Result{}, nil).Once()
	_, api := humatest.New(t)
	New(svc).Register(api)

	resp := api.Get("/listings?uf=RJ&type=house,apartment&min_discount=40&min_area=50&min_price=10000000" +
		"&financing=true&bedrooms=2&bbox=-43.3,-23.0,-43.0,-22.8&sort=price&cursor=abc&limit=10")
	if resp.Code != http.StatusOK {
		t.Fatalf("status %d: %s", resp.Code, resp.Body.String())
	}
}

func TestListingsResponse(t *testing.T) {
	lat, lon := -22.9, -43.1
	area := int64(5201)
	listDate := time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)
	svc := newMocksearcher(t)
	svc.EXPECT().Search(mock.Anything, mock.Anything, search.SortRecent, "", 30).Return(search.Result{
		Items: []search.Summary{{
			Row:       search.Row{ID: "id-1", CaixaID: "8444413568670", UF: "RJ", PriceCents: 6496297, DiscountBP: 6039, FirstSeenOn: listDate},
			CityLabel: "Araruama", DistrictLabel: "Itatiquara", AreaDM2: &area, IsNew: true,
			Location: &search.Location{Lat: lat, Lon: lon, Precision: "district"},
		}},
		NextCursor: "proxima",
		ListDate:   &listDate,
	}, nil).Once()
	_, api := humatest.New(t)
	New(svc).Register(api)

	resp := api.Get("/listings")
	var body struct {
		Items []struct {
			City     string   `json:"city"`
			AreaM2   *float64 `json:"area_m2"`
			IsNew    bool     `json:"is_new"`
			Location struct {
				Precision string `json:"precision"`
				Exact     bool   `json:"exact"`
			} `json:"location"`
		} `json:"items"`
		NextCursor string `json:"next_cursor"`
		ListDate   string `json:"list_date"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	it := body.Items[0]
	if it.City != "Araruama" || *it.AreaM2 != 52.01 || !it.IsNew || it.Location.Exact || it.Location.Precision != "district" {
		t.Errorf("item = %+v", it)
	}
	if body.NextCursor != "proxima" || body.ListDate != "2026-11-10" {
		t.Errorf("cursor %q, data %q", body.NextCursor, body.ListDate)
	}
}

func TestListingsRejectsInvalidFilter(t *testing.T) {
	svc := newMocksearcher(t)
	svc.EXPECT().Search(mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(search.Result{}, &search.FilterError{Field: "type", Reason: "tipo desconhecido"}).Once()
	_, api := humatest.New(t)
	New(svc).Register(api)

	if resp := api.Get("/listings?type=castelo"); resp.Code != http.StatusUnprocessableEntity {
		t.Errorf("filtro inválido: %d", resp.Code)
	}
	if resp := api.Get("/listings?bbox=1,2,3"); resp.Code != http.StatusUnprocessableEntity {
		t.Errorf("bbox inválida: %d", resp.Code)
	}
}

func TestMapIsGeoJSONWithCache(t *testing.T) {
	svc := newMocksearcher(t)
	svc.EXPECT().Map(mock.Anything, mock.Anything).Return(search.MapResult{Points: []search.MapPoint{
		{ID: "a", PriceCents: 100, Location: search.Location{Lat: -22.9, Lon: -43.1, Precision: "number"}},
		{ID: "b", PriceCents: 200, Location: search.Location{Lat: -23, Lon: -43, Precision: "city"}},
	}}, nil).Once()
	_, api := humatest.New(t)
	New(svc).Register(api)

	resp := api.Get("/listings/map")
	if !strings.Contains(resp.Header().Get("Cache-Control"), "max-age") || resp.Header().Get("ETag") == "" {
		t.Errorf("cabeçalhos = %v", resp.Header())
	}
	var fc struct {
		Type     string `json:"type"`
		Features []struct {
			Geometry struct {
				Coordinates [2]float64 `json:"coordinates"`
			} `json:"geometry"`
			Properties struct {
				Exact bool `json:"exact"`
			} `json:"properties"`
		} `json:"features"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &fc); err != nil {
		t.Fatal(err)
	}
	if fc.Type != "FeatureCollection" || len(fc.Features) != 2 || fc.Features[0].Geometry.Coordinates != [2]float64{-43.1, -22.9} {
		t.Errorf("GeoJSON = %+v", fc)
	}
	if !fc.Features[0].Properties.Exact || fc.Features[1].Properties.Exact {
		t.Error("só a precisão no número, aproximada ou na rua é pino exato")
	}
}

func TestPlaces(t *testing.T) {
	svc := newMocksearcher(t)
	svc.EXPECT().Places(mock.Anything, "sao joze").Return([]search.Place{{
		PlaceRow: search.PlaceRow{Kind: "city", UF: "SC", City: "SAO JOSE", Listings: 4},
		Label:    "São José", CityLabel: "São José",
	}}, nil).Once()
	_, api := humatest.New(t)
	New(svc).Register(api)

	resp := api.Get("/places?q=sao%20joze")
	if resp.Code != http.StatusOK || !strings.Contains(resp.Body.String(), `"label":"São José"`) || !strings.Contains(resp.Body.String(), `"city":"SAO JOSE"`) {
		t.Errorf("%d %s", resp.Code, resp.Body.String())
	}
	if resp := api.Get("/places?q=s"); resp.Code != http.StatusUnprocessableEntity {
		t.Errorf("uma letra: %d, esperado 422", resp.Code)
	}
}
