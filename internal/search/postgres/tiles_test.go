package postgres

import (
	"context"
	"testing"

	"github.com/paulmach/orb/encoding/mvt"

	"imob/internal/platform/db/dbtest"
	"imob/internal/search"
)

func decode(t *testing.T, tile []byte) map[string]*mvt.Layer {
	t.Helper()
	layers, err := mvt.Unmarshal(tile)
	if err != nil {
		t.Fatalf("tile ilegível: %v", err)
	}
	out := map[string]*mvt.Layer{}
	for _, l := range layers {
		out[l.Name] = l
	}
	return out
}

func TestTiles(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	// Dois imóveis em Copacabana (um no número, outro só no bairro), um em Niterói e um sem local.
	insert(t, pool, seed{caixaID: "1", uf: "RJ", city: "RIO DE JANEIRO", district: "COPACABANA", price: 100, lat: -22.9711, lon: -43.1822})
	insert(t, pool, seed{caixaID: "2", uf: "RJ", city: "RIO DE JANEIRO", district: "COPACABANA", price: 200, lat: -22.9690, lon: -43.1850, precision: "district", ptype: "house"})
	insert(t, pool, seed{caixaID: "3", uf: "RJ", city: "NITEROI", district: "ICARAI", price: 300, lat: -22.9040, lon: -43.1100})
	insert(t, pool, seed{caixaID: "4", uf: "RJ", city: "NITEROI", district: "CENTRO", price: 400, precision: "none"})
	tiles := search.NewTiles(NewReader(pool))

	// Zoom 6 (célula de 39 km): um grupo com os três imóveis localizados. Zoom 8 (célula de
	// 9,8 km): Copacabana e Niterói em grupos separados; a soma continua 3.
	counts := func(z int) []int64 {
		x, y := tileOf(-22.95, -43.15, z)
		tile, err := tiles.Tile(ctx, search.Filter{}, z, x, y)
		if err != nil {
			t.Fatal(err)
		}
		var out []int64
		if l := decode(t, tile)["clusters"]; l != nil {
			for _, f := range l.Features {
				out = append(out, toInt(t, f.Properties["count"]))
			}
		}
		return out
	}
	if c := counts(6); len(c) != 1 || c[0] != 3 {
		t.Errorf("grupos no zoom 6 = %v, esperado [3]", c)
	}
	if c := counts(8); len(c) != 2 || c[0]+c[1] != 3 {
		t.Errorf("grupos no zoom 8 = %v, esperado dois somando 3", c)
	}

	// Zoom 14 em Copacabana: os dois imóveis, cada um com a precisão.
	x, y := tileOf(-22.97, -43.183, 14)
	tile, err := tiles.Tile(ctx, search.Filter{}, 14, x, y)
	if err != nil {
		t.Fatal(err)
	}
	listings := decode(t, tile)["listings"]
	if listings == nil || len(listings.Features) != 2 {
		t.Fatalf("imóveis no zoom 14 = %+v", listings)
	}
	exact := map[any]any{}
	for _, f := range listings.Features {
		exact[f.Properties["precision"]] = f.Properties["exact"]
	}
	if exact["number"] != true || exact["district"] != false {
		t.Errorf("exact por precisão = %v", exact)
	}

	// Filtro: só casas.
	tile, _ = tiles.Tile(ctx, search.Filter{Types: []string{"house"}}, 14, x, y)
	if l := decode(t, tile)["listings"]; l == nil || len(l.Features) != 1 || l.Features[0].Properties["property_type"] != "house" {
		t.Errorf("filtro por tipo = %+v", l)
	}

	// Tile no meio do oceano: vazio.
	x, y = tileOf(-30, -30, 14)
	if tile, err := tiles.Tile(ctx, search.Filter{}, 14, x, y); err != nil || len(tile) != 0 {
		t.Errorf("tile vazio = %d bytes, %v", len(tile), err)
	}
}

// toInt lê um número do tile; o formato guarda inteiros com ou sem sinal.
func toInt(t *testing.T, v any) int64 {
	t.Helper()
	switch n := v.(type) {
	case int64:
		return n
	case uint64:
		return int64(n)
	case float64:
		return int64(n)
	}
	t.Fatalf("valor %v (%T) não é número", v, v)
	return 0
}
