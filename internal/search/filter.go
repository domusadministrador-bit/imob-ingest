// Package search é a busca de imóveis: filtros, ordenação, paginação por cursor, pontos
// do mapa e a busca tolerante de cidade e bairro (docs/06-etapas-mvp.md, Etapa 2).
package search

import (
	"fmt"
	"slices"
	"strings"
)

// Sort é a ordenação da lista.
type Sort string

const (
	SortRecent   Sort = "recent"   // mais recente primeiro
	SortPrice    Sort = "price"    // menor preço primeiro
	SortDiscount Sort = "discount" // maior desconto primeiro
)

// Tamanho de página.
const (
	DefaultLimit = 30
	MaxLimit     = 100
)

var (
	propertyTypes = []string{"house", "apartment", "land", "commercial", "other"}
	saleModes     = []string{"direct_online", "online", "sfi_auction", "open_bid", "other"}
)

// BBox é a área visível do mapa ("buscar nesta área").
type BBox struct {
	MinLat, MinLon, MaxLat, MaxLon float64
}

// Filter são os filtros da busca (PRD, seção 5). Campo vazio ou nulo não filtra.
type Filter struct {
	UF            string
	City          string // como vem na lista; vem do GET /places
	District      string
	Types         []string
	Modes         []string
	MinPriceCents *int64
	MaxPriceCents *int64
	MinDiscountBP *int32
	Financing     *bool
	MinAreaDM2    *int64
	MaxAreaDM2    *int64
	MinBedrooms   *int32
	BBox          *BBox
}

// FilterError aponta um filtro inválido. O adaptador HTTP responde 422.
type FilterError struct {
	Field, Reason string
}

func (e *FilterError) Error() string { return fmt.Sprintf("filtro %s: %s", e.Field, e.Reason) }

// Normalize deixa os textos no formato da lista: maiúsculas e sem espaços sobrando.
func (f *Filter) Normalize() {
	f.UF = strings.ToUpper(strings.TrimSpace(f.UF))
	f.City = strings.ToUpper(strings.TrimSpace(f.City))
	f.District = strings.ToUpper(strings.TrimSpace(f.District))
}

// Validate confere os filtros.
func (f Filter) Validate() error {
	if f.UF != "" && (len(f.UF) != 2 || strings.ToUpper(f.UF) != f.UF) {
		return &FilterError{"uf", "use a sigla com duas letras"}
	}
	for _, t := range f.Types {
		if !slices.Contains(propertyTypes, t) {
			return &FilterError{"type", fmt.Sprintf("tipo desconhecido %q", t)}
		}
	}
	for _, m := range f.Modes {
		if !slices.Contains(saleModes, m) {
			return &FilterError{"mode", fmt.Sprintf("modalidade desconhecida %q", m)}
		}
	}
	if f.MinPriceCents != nil && f.MaxPriceCents != nil && *f.MinPriceCents > *f.MaxPriceCents {
		return &FilterError{"price", "o preço mínimo passa do máximo"}
	}
	if f.MinAreaDM2 != nil && f.MaxAreaDM2 != nil && *f.MinAreaDM2 > *f.MaxAreaDM2 {
		return &FilterError{"area", "a área mínima passa da máxima"}
	}
	if b := f.BBox; b != nil {
		if b.MinLat < -90 || b.MaxLat > 90 || b.MinLon < -180 || b.MaxLon > 180 || b.MinLat >= b.MaxLat || b.MinLon >= b.MaxLon {
			return &FilterError{"bbox", "área do mapa inválida"}
		}
	}
	return nil
}

// ClampLimit põe o tamanho de página entre 1 e MaxLimit; zero vira DefaultLimit.
func ClampLimit(limit int) int {
	switch {
	case limit <= 0:
		return DefaultLimit
	case limit > MaxLimit:
		return MaxLimit
	}
	return limit
}
