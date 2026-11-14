package search

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/stretchr/testify/mock"
)

func TestValidTile(t *testing.T) {
	for _, ok := range [][3]int{{0, 0, 0}, {4, 15, 15}, {22, 0, 4194303}} {
		if err := ValidTile(ok[0], ok[1], ok[2]); err != nil {
			t.Errorf("%v: %v", ok, err)
		}
	}
	var fe *FilterError
	for _, bad := range [][3]int{{-1, 0, 0}, {23, 0, 0}, {4, 16, 0}, {4, 0, -1}} {
		if err := ValidTile(bad[0], bad[1], bad[2]); !errors.As(err, &fe) {
			t.Errorf("%v deveria ser inválido", bad)
		}
	}
}

func TestCellMeters(t *testing.T) {
	// Zoom 0: o mundo (40.075 km) em 16 células.
	if got := CellMeters(0); math.Abs(got-2504688.5) > 1 {
		t.Errorf("zoom 0 = %.1f", got)
	}
	if CellMeters(10)*2 != CellMeters(9) {
		t.Error("cada zoom deveria dividir a célula por dois")
	}
}

func TestTileChoosesLayerByZoom(t *testing.T) {
	r := NewMockTileReader(t)
	uf := "RJ"
	r.EXPECT().ClustersTile(mock.Anything, mock.MatchedBy(func(f Filter) bool { return f.UF == "RJ" && f.BBox == nil }),
		ClusterBelowZoom-1, 1, 2, CellMeters(ClusterBelowZoom-1)).Return([]byte("grupos"), nil).Once()
	r.EXPECT().ListingsTile(mock.Anything, mock.Anything, ClusterBelowZoom, 3, 4, []string{"number", "number_approx", "street"}).
		Return([]byte("imoveis"), nil).Once()
	tiles := NewTiles(r)
	ctx := context.Background()

	f := Filter{UF: uf, BBox: &BBox{MinLon: -44, MinLat: -23, MaxLon: -43, MaxLat: -22}}
	if got, err := tiles.Tile(ctx, f, ClusterBelowZoom-1, 1, 2); err != nil || string(got) != "grupos" {
		t.Fatalf("zoom de longe = %q, %v", got, err)
	}
	if got, err := tiles.Tile(ctx, Filter{}, ClusterBelowZoom, 3, 4); err != nil || string(got) != "imoveis" {
		t.Fatalf("zoom de perto = %q, %v", got, err)
	}
	if _, err := tiles.Tile(ctx, Filter{}, 2, 9, 0); err == nil {
		t.Error("tile fora do zoom deveria falhar sem ir ao banco")
	}
}
