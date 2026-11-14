// Package searchhttp expõe a busca na API: GET /listings, GET /listings/map e GET /places.
//
// Só converte: parâmetros da URL para o filtro do domínio, chama o caso de uso e monta a
// resposta. Dinheiro em centavos; desconto em centésimos de ponto percentual.
package searchhttp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"imob/internal/platform/httpx"
	"imob/internal/search"
)

// searcher é o que o adaptador precisa do caso de uso.
type searcher interface {
	Search(ctx context.Context, f search.Filter, sort search.Sort, cursor string, limit int) (search.Result, error)
	Map(ctx context.Context, f search.Filter) (search.MapResult, error)
	Places(ctx context.Context, q string) ([]search.Place, error)
}

// Handler registra as rotas da busca.
type Handler struct {
	svc searcher
}

// New monta o adaptador.
func New(svc searcher) *Handler { return &Handler{svc: svc} }

// FilterParams são os filtros na URL. Zero ou vazio não filtra.
type FilterParams struct {
	UF          string `query:"uf" doc:"Sigla da UF"`
	City        string `query:"city" doc:"Cidade como vem na lista (campo city de GET /places)"`
	District    string `query:"district" doc:"Bairro como vem na lista (campo district de GET /places)"`
	Type        string `query:"type" doc:"Tipos separados por vírgula: house, apartment, land, commercial, other"`
	Mode        string `query:"mode" doc:"Modalidades separadas por vírgula: direct_online, online, sfi_auction, open_bid, other"`
	MinPrice    int64  `query:"min_price" minimum:"0" doc:"Preço mínimo, em centavos"`
	MaxPrice    int64  `query:"max_price" minimum:"0" doc:"Preço máximo, em centavos"`
	MinDiscount int32  `query:"min_discount" minimum:"0" maximum:"100" doc:"Desconto mínimo, em %"`
	Financing   string `query:"financing" enum:"true,false" doc:"Só os que aceitam (true) ou não aceitam (false) financiamento"`
	MinArea     int64  `query:"min_area" minimum:"0" doc:"Área mínima, em m²"`
	MaxArea     int64  `query:"max_area" minimum:"0" doc:"Área máxima, em m²"`
	Bedrooms    int32  `query:"bedrooms" minimum:"0" doc:"Mínimo de quartos"`
}

func (p FilterParams) toFilter() search.Filter {
	f := search.Filter{UF: p.UF, City: p.City, District: p.District, Types: splitList(p.Type), Modes: splitList(p.Mode)}
	if p.MinPrice > 0 {
		f.MinPriceCents = &p.MinPrice
	}
	if p.MaxPrice > 0 {
		f.MaxPriceCents = &p.MaxPrice
	}
	if p.MinDiscount > 0 {
		bp := p.MinDiscount * 100
		f.MinDiscountBP = &bp
	}
	if p.Financing != "" {
		v := p.Financing == "true"
		f.Financing = &v
	}
	if p.MinArea > 0 {
		dm2 := p.MinArea * 100
		f.MinAreaDM2 = &dm2
	}
	if p.MaxArea > 0 {
		dm2 := p.MaxArea * 100
		f.MaxAreaDM2 = &dm2
	}
	if p.Bedrooms > 0 {
		f.MinBedrooms = &p.Bedrooms
	}
	return f
}

type listingsInput struct {
	FilterParams
	BBox   string `query:"bbox" doc:"Área do mapa: minLon,minLat,maxLon,maxLat"`
	Sort   string `query:"sort" enum:"recent,price,discount" default:"recent" doc:"Ordenação"`
	Cursor string `query:"cursor" doc:"Cursor da próxima página (next_cursor da resposta anterior)"`
	Limit  int    `query:"limit" minimum:"1" maximum:"100" default:"30"`
}

// Location é onde o imóvel fica. exact falso: mostrar como área de raio radius_m, não pino.
type Location struct {
	Lat       float64 `json:"lat"`
	Lon       float64 `json:"lon"`
	Precision string  `json:"precision" enum:"number,number_approx,street,district,city"`
	RadiusM   *int32  `json:"radius_m,omitempty"`
	Exact     bool    `json:"exact"`
}

// Listing é o card de um imóvel.
type Listing struct {
	ID               string    `json:"id"`
	CaixaID          string    `json:"caixa_id"`
	UF               string    `json:"uf"`
	City             string    `json:"city" doc:"Nome para mostrar"`
	District         string    `json:"district" doc:"Nome para mostrar"`
	PriceCents       int64     `json:"price_cents"`
	AppraisalCents   int64     `json:"appraisal_cents"`
	DiscountBP       int32     `json:"discount_bp" doc:"Centésimos de ponto percentual: 6039 = 60,39%"`
	AcceptsFinancing bool      `json:"accepts_financing"`
	PropertyType     string    `json:"property_type" enum:"house,apartment,land,commercial,other"`
	SaleMode         string    `json:"sale_mode" enum:"direct_online,online,sfi_auction,open_bid,other"`
	AreaM2           *float64  `json:"area_m2,omitempty" doc:"Área principal: privativa, senão total, senão do terreno"`
	Bedrooms         *int32    `json:"bedrooms,omitempty"`
	ParkingSpots     *int32    `json:"parking_spots,omitempty"`
	FirstSeenOn      string    `json:"first_seen_on" format:"date"`
	IsNew            bool      `json:"is_new" doc:"Entrou na lista nos últimos 7 dias"`
	PriceDropped     bool      `json:"price_dropped" doc:"O preço caiu nos últimos 7 dias"`
	Location         *Location `json:"location,omitempty" doc:"Nulo enquanto o imóvel não foi localizado"`
	SourceURL        string    `json:"source_url" doc:"Anúncio oficial na Caixa"`
}

type listingsOutput struct {
	Body struct {
		Items      []Listing `json:"items"`
		NextCursor *string   `json:"next_cursor" doc:"Nulo na última página"`
		ListDate   *string   `json:"list_date" format:"date" doc:"Data da lista da Caixa mais recente"`
	}
}

type mapInput struct {
	FilterParams
}

// Feature é um ponto do mapa em GeoJSON.
type Feature struct {
	Type       string      `json:"type" enum:"Feature"`
	Geometry   Point       `json:"geometry"`
	Properties MapProperty `json:"properties"`
}

// Point é a geometria GeoJSON: [lon, lat].
type Point struct {
	Type        string     `json:"type" enum:"Point"`
	Coordinates [2]float64 `json:"coordinates"`
}

// MapProperty são os dados de cada ponto.
type MapProperty struct {
	ID           string `json:"id"`
	PriceCents   int64  `json:"price_cents"`
	DiscountBP   int32  `json:"discount_bp"`
	PropertyType string `json:"property_type"`
	Precision    string `json:"precision"`
	RadiusM      *int32 `json:"radius_m,omitempty"`
	Exact        bool   `json:"exact"`
}

type mapOutput struct {
	CacheControl string `header:"Cache-Control"`
	ETag         string `header:"ETag"`
	Body         struct {
		Type     string    `json:"type" enum:"FeatureCollection"`
		Features []Feature `json:"features"`
		ListDate *string   `json:"list_date" format:"date"`
	}
}

type placesInput struct {
	Q string `query:"q" minLength:"2" maxLength:"80" required:"true" doc:"Nome da cidade ou do bairro"`
}

// Place é uma sugestão de cidade ou bairro.
type Place struct {
	Kind      string `json:"kind" enum:"city,district"`
	Label     string `json:"label" doc:"Nome para mostrar"`
	UF        string `json:"uf"`
	City      string `json:"city" doc:"Valor para o filtro city"`
	CityLabel string `json:"city_label"`
	District  string `json:"district,omitempty" doc:"Valor para o filtro district"`
	Listings  int    `json:"listings" doc:"Imóveis ativos"`
}

type placesOutput struct {
	Body struct {
		Places []Place `json:"places"`
	}
}

// Register registra as rotas no grupo da API.
func (h *Handler) Register(api huma.API) {
	huma.Register(api, huma.Operation{OperationID: "list-listings", Method: http.MethodGet, Path: "/listings",
		Summary: "Imóveis ativos, com filtros, ordenação e paginação por cursor", Tags: []string{"busca"},
		Security: httpx.TokenSecurity},
		h.listings)
	huma.Register(api, huma.Operation{OperationID: "map-listings", Method: http.MethodGet, Path: "/listings/map",
		Summary: "Pontos do mapa em GeoJSON, com os mesmos filtros da lista", Tags: []string{"busca"},
		Security: httpx.TokenSecurity},
		h.mapPoints)
	huma.Register(api, huma.Operation{OperationID: "search-places", Method: http.MethodGet, Path: "/places",
		Summary: "Cidades e bairros com imóveis, tolerando erro de digitação e falta de acento", Tags: []string{"busca"},
		Security: httpx.TokenSecurity},
		h.places)
}

func (h *Handler) listings(ctx context.Context, in *listingsInput) (*listingsOutput, error) {
	f := in.toFilter()
	if in.BBox != "" {
		b, err := parseBBox(in.BBox)
		if err != nil {
			return nil, huma.Error422UnprocessableEntity(err.Error())
		}
		f.BBox = b
	}
	res, err := h.svc.Search(ctx, f, search.Sort(in.Sort), in.Cursor, in.Limit)
	if err != nil {
		return nil, toHTTPError(err)
	}
	out := &listingsOutput{}
	out.Body.Items = make([]Listing, len(res.Items))
	for i, s := range res.Items {
		out.Body.Items[i] = toListing(s)
	}
	if res.NextCursor != "" {
		out.Body.NextCursor = &res.NextCursor
	}
	out.Body.ListDate = date(res.ListDate)
	return out, nil
}

func (h *Handler) mapPoints(ctx context.Context, in *mapInput) (*mapOutput, error) {
	res, err := h.svc.Map(ctx, in.toFilter())
	if err != nil {
		return nil, toHTTPError(err)
	}
	out := &mapOutput{CacheControl: "public, max-age=300"}
	out.Body.Type = "FeatureCollection"
	out.Body.ListDate = date(res.ListDate)
	out.Body.Features = make([]Feature, len(res.Points))
	for i, p := range res.Points {
		out.Body.Features[i] = Feature{Type: "Feature",
			Geometry: Point{Type: "Point", Coordinates: [2]float64{p.Location.Lon, p.Location.Lat}},
			Properties: MapProperty{ID: p.ID, PriceCents: p.PriceCents, DiscountBP: p.DiscountBP,
				PropertyType: p.PropertyType, Precision: p.Location.Precision, RadiusM: p.Location.RadiusM,
				Exact: p.Location.Exact()}}
	}
	body, _ := json.Marshal(out.Body)
	sum := sha256.Sum256(body)
	out.ETag = `"` + hex.EncodeToString(sum[:8]) + `"`
	return out, nil
}

func (h *Handler) places(ctx context.Context, in *placesInput) (*placesOutput, error) {
	places, err := h.svc.Places(ctx, in.Q)
	if err != nil {
		return nil, toHTTPError(err)
	}
	out := &placesOutput{}
	out.Body.Places = make([]Place, len(places))
	for i, p := range places {
		out.Body.Places[i] = Place{Kind: p.Kind, Label: p.Label, UF: p.UF, City: p.City, CityLabel: p.CityLabel,
			District: p.District, Listings: p.Listings}
	}
	return out, nil
}

func toListing(s search.Summary) Listing {
	l := Listing{ID: s.ID, CaixaID: s.CaixaID, UF: s.UF, City: s.CityLabel, District: s.DistrictLabel,
		PriceCents: s.PriceCents, AppraisalCents: s.AppraisalCents, DiscountBP: s.DiscountBP,
		AcceptsFinancing: s.AcceptsFinancing, PropertyType: s.PropertyType, SaleMode: s.SaleMode,
		Bedrooms: s.Bedrooms, ParkingSpots: s.ParkingSpots, FirstSeenOn: s.FirstSeenOn.Format(time.DateOnly),
		IsNew: s.IsNew, PriceDropped: s.PriceDropped, SourceURL: s.SourceURL}
	if s.AreaDM2 != nil {
		m2 := float64(*s.AreaDM2) / 100
		l.AreaM2 = &m2
	}
	if loc := s.Location; loc != nil {
		l.Location = &Location{Lat: loc.Lat, Lon: loc.Lon, Precision: loc.Precision, RadiusM: loc.RadiusM, Exact: loc.Exact()}
	}
	return l
}

func parseBBox(s string) (*search.BBox, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 4 {
		return nil, fmt.Errorf("bbox: use minLon,minLat,maxLon,maxLat")
	}
	var v [4]float64
	for i, p := range parts {
		f, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return nil, fmt.Errorf("bbox: número inválido %q", p)
		}
		v[i] = f
	}
	return &search.BBox{MinLon: v[0], MinLat: v[1], MaxLon: v[2], MaxLat: v[3]}, nil
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func date(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(time.DateOnly)
	return &s
}

// toHTTPError traduz o erro de filtro para 422; o resto é 500.
func toHTTPError(err error) error {
	var fe *search.FilterError
	if errors.As(err, &fe) {
		return huma.Error422UnprocessableEntity(fe.Error())
	}
	return err
}
