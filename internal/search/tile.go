package search

import (
	"context"
	"fmt"
)

// Tiles vetoriais do mapa: o app pede só os quadrados z/x/y que aparecem na tela. De longe,
// os imóveis vêm somados em grupos; de perto, um a um, com a precisão (regra 8).

const (
	// MaxZoom é o maior nível de zoom aceito.
	MaxZoom = 22
	// ClusterBelowZoom: abaixo deste zoom, o tile traz grupos; a partir dele, imóveis.
	ClusterBelowZoom = 12
	// CellsPerTile é a grade dos grupos: 16 × 16 células por tile (32 px num tile de 512 px).
	CellsPerTile = 16
	// worldMeters é a largura do mundo em Web Mercator (EPSG:3857).
	worldMeters = 2 * 20037508.342789244
)

// exactPrecisions são as precisões que valem como ponto no mapa; as outras viram área.
var exactPrecisions = []string{"number", "number_approx", "street"}

// TileReader gera os tiles no banco.
type TileReader interface {
	ListingsTile(ctx context.Context, f Filter, z, x, y int, exactPrecisions []string) ([]byte, error)
	ClustersTile(ctx context.Context, f Filter, z, x, y int, cellMeters float64) ([]byte, error)
}

// Tiles é o caso de uso dos tiles do mapa.
type Tiles struct{ r TileReader }

// NewTiles monta o caso de uso.
func NewTiles(r TileReader) *Tiles { return &Tiles{r: r} }

// Tile devolve o tile z/x/y com os filtros da busca (sem a área do mapa). Tile vazio é um
// slice vazio.
func (t *Tiles) Tile(ctx context.Context, f Filter, z, x, y int) ([]byte, error) {
	if err := ValidTile(z, x, y); err != nil {
		return nil, err
	}
	f.Normalize()
	f.BBox = nil
	if err := f.Validate(); err != nil {
		return nil, err
	}
	if z < ClusterBelowZoom {
		return t.r.ClustersTile(ctx, f, z, x, y, CellMeters(z))
	}
	return t.r.ListingsTile(ctx, f, z, x, y, exactPrecisions)
}

// ValidTile confere se z/x/y existe.
func ValidTile(z, x, y int) error {
	if z < 0 || z > MaxZoom {
		return &FilterError{"z", fmt.Sprintf("zoom de 0 a %d", MaxZoom)}
	}
	n := 1 << z
	if x < 0 || x >= n || y < 0 || y >= n {
		return &FilterError{"x/y", fmt.Sprintf("no zoom %d, x e y vão de 0 a %d", z, n-1)}
	}
	return nil
}

// CellMeters é o lado da célula da grade dos grupos no zoom z.
func CellMeters(z int) float64 {
	return worldMeters / float64(int(1)<<z) / CellsPerTile
}
