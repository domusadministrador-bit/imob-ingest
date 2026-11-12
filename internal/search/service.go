package search

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"
)

// MapPoint é um ponto do mapa.
type MapPoint struct {
	ID           string
	Location     Location
	PriceCents   int64
	DiscountBP   int32
	PropertyType string
}

// PlaceRow é uma cidade ou bairro como o repositório devolve.
type PlaceRow struct {
	Kind     string // city ou district
	UF       string
	City     string // como vem na lista
	District string
	IBGEName string
	Listings int
}

// Place é uma sugestão da busca de cidade e bairro. City e District são os valores para
// os filtros; Label é o nome para mostrar.
type Place struct {
	PlaceRow
	Label     string
	CityLabel string
}

// Reader lê o catálogo para a busca.
type Reader interface {
	Search(ctx context.Context, f Filter, sort Sort, after *Keyset, limit int, recentSince time.Time) ([]Row, error)
	MapPoints(ctx context.Context, f Filter) ([]MapPoint, error)
	Places(ctx context.Context, q string, limit int) ([]PlaceRow, error)
	// LatestListDate devolve a data da lista mais recente já aplicada.
	LatestListDate(ctx context.Context) (date time.Time, found bool, err error)
}

// Result é uma página da busca.
type Result struct {
	Items      []Summary
	NextCursor string     // vazio na última página
	ListDate   *time.Time // data da lista mais recente: vai no rodapé
}

// MapResult são os pontos do mapa.
type MapResult struct {
	Points   []MapPoint
	ListDate *time.Time
}

// Service é o caso de uso da busca.
type Service struct {
	r Reader
}

// NewService monta o caso de uso.
func NewService(r Reader) *Service { return &Service{r: r} }

// Search devolve uma página de imóveis ativos.
func (s *Service) Search(ctx context.Context, f Filter, sort Sort, cursor string, limit int) (Result, error) {
	f.Normalize()
	if err := f.Validate(); err != nil {
		return Result{}, err
	}
	if sort == "" {
		sort = SortRecent
	}
	if sort != SortRecent && sort != SortPrice && sort != SortDiscount {
		return Result{}, &FilterError{"sort", "use recent, price ou discount"}
	}
	after, err := decodeCursor(cursor, sort)
	if err != nil {
		return Result{}, err
	}
	limit = ClampLimit(limit)

	latest, found, err := s.r.LatestListDate(ctx)
	if err != nil {
		return Result{}, err
	}
	recentSince := time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC) // sem lista aplicada, nada é novo
	var listDate *time.Time
	if found {
		recentSince, listDate = latest.Add(-NewWindow), &latest
	}

	rows, err := s.r.Search(ctx, f, sort, after, limit+1, recentSince)
	if err != nil {
		return Result{}, err
	}
	res := Result{ListDate: listDate}
	if len(rows) > limit {
		rows = rows[:limit]
		res.NextCursor = encodeCursor(sort, rows[limit-1])
	}
	res.Items = make([]Summary, len(rows))
	for i, r := range rows {
		res.Items[i] = summarize(r, recentSince)
	}
	return res, nil
}

// Map devolve os pontos do mapa com os mesmos filtros da lista (sem a área do mapa).
func (s *Service) Map(ctx context.Context, f Filter) (MapResult, error) {
	f.Normalize()
	f.BBox = nil
	if err := f.Validate(); err != nil {
		return MapResult{}, err
	}
	points, err := s.r.MapPoints(ctx, f)
	if err != nil {
		return MapResult{}, err
	}
	latest, found, err := s.r.LatestListDate(ctx)
	if err != nil {
		return MapResult{}, err
	}
	res := MapResult{Points: points}
	if found {
		res.ListDate = &latest
	}
	return res, nil
}

// Places busca cidades e bairros com imóveis ativos, tolerando erro de digitação e falta
// de acento. Com menos de 2 letras, não busca.
func (s *Service) Places(ctx context.Context, q string) ([]Place, error) {
	q = strings.TrimSpace(q)
	if utf8.RuneCountInString(q) < 2 {
		return nil, nil
	}
	rows, err := s.r.Places(ctx, q, 10)
	if err != nil {
		return nil, err
	}
	places := make([]Place, len(rows))
	for i, r := range rows {
		cityLabel := DisplayCity(r.City, r.IBGEName)
		label := cityLabel
		if r.Kind == "district" {
			label = TitleCase(r.District)
		}
		places[i] = Place{PlaceRow: r, Label: label, CityLabel: cityLabel}
	}
	return places, nil
}
