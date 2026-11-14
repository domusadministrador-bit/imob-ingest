package search

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// PlaceRow é uma cidade ou bairro como o repositório devolve.
type PlaceRow struct {
	Kind     string // city ou district
	UF       string
	City     string // como vem na lista
	District string
	CityIBGE *int32
	IBGEName string
	Listings int
	// Similarity é a semelhança do nome com o texto buscado, de 0 a 1 (trigramas).
	Similarity float64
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

// Places busca cidades e bairros com imóveis ativos, tolerando erro de digitação e falta
// de acento. Com menos de 2 letras, não busca.
func (s *Service) Places(ctx context.Context, q string) ([]Place, error) {
	q = strings.TrimSpace(q)
	if utf8.RuneCountInString(q) < 2 {
		return nil, nil
	}
	rows, err := s.r.Places(ctx, q, placeCandidates)
	if err != nil {
		return nil, err
	}
	rows = rankPlaces(rows, maxPlaces)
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

const (
	maxPlaces       = 10
	placeCandidates = 30 // o banco devolve mais candidatos; a ordem final é a de rankPlaces
	// cityBonus: com semelhança parecida, a cidade vem antes do bairro. Sem isso, "sao joze"
	// trazia oito bairros "São João" antes da cidade de São José (SC), porque, por trigramas,
	// "joao" fica um pouco mais perto de "joze" que "jose".
	cityBonus = 0.1
)

// rankPlaces ordena as sugestões: semelhança (com o bônus de cidade), depois mais imóveis.
func rankPlaces(rows []PlaceRow, limit int) []PlaceRow {
	score := func(r PlaceRow) float64 {
		if r.Kind == "city" {
			return r.Similarity + cityBonus
		}
		return r.Similarity
	}
	slices.SortStableFunc(rows, func(a, b PlaceRow) int {
		if c := cmp.Compare(score(b), score(a)); c != 0 {
			return c
		}
		return cmp.Compare(b.Listings, a.Listings)
	})
	return rows[:min(limit, len(rows))]
}
