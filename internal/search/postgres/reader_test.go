package postgres

import (
	"context"
	"fmt"
	"math"
	"slices"
	"sort"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"imob/internal/platform/db/dbtest"
	"imob/internal/search"
)

type seed struct {
	caixaID, uf, city, district, ptype, mode string
	cityIBGE                                 *int32
	price                                    int64
	discount                                 int32
	financing                                bool
	areaDM2                                  int64
	bedrooms                                 int32
	lat, lon                                 float64
	precision                                string
	firstSeen                                string
}

func insert(t *testing.T, pool *pgxpool.Pool, s seed) {
	t.Helper()
	if s.ptype == "" {
		s.ptype = "apartment"
	}
	if s.mode == "" {
		s.mode = "direct_online"
	}
	if s.precision == "" {
		s.precision = "number"
	}
	if s.firstSeen == "" {
		s.firstSeen = "2026-11-06"
	}
	var lat, lon *float64
	if s.precision != "none" {
		lat, lon = &s.lat, &s.lon
	}
	_, err := pool.Exec(context.Background(), `
		INSERT INTO listings (caixa_id, uf, city, district, address, city_ibge, price_cents, appraisal_cents, discount_bp,
			accepts_financing, description, property_type, area_private_dm2, bedrooms, sale_mode, sale_mode_text, source_url,
			first_seen_on, last_seen_on, from_initial_load, status, lat, lon, geo_precision)
		VALUES ($1, $2, $3, $4, 'RUA A, N. 1', $5, $6, $7, $8, $9, 'Apartamento', $10, $11, $12, $13, 'Venda', 'https://x',
			$14::date, $14::date, $15, 'active', $16, $17, $18)`,
		s.caixaID, s.uf, s.city, s.district, s.cityIBGE, s.price, 2*s.price, s.discount, s.financing, s.ptype, s.areaDM2,
		s.bedrooms, s.mode, s.firstSeen, s.firstSeen == "2026-11-06", lat, lon, s.precision)
	if err != nil {
		t.Fatal(err)
	}
}

func code(c int32) *int32 { return &c }

func TestPlaces(t *testing.T) {
	pool := dbtest.New(t)
	insert(t, pool, seed{caixaID: "1", uf: "SC", city: "SAO JOSE", district: "KOBRASOL", cityIBGE: code(4216602), price: 1})
	insert(t, pool, seed{caixaID: "2", uf: "SP", city: "SAO JOSE DOS CAMPOS", district: "CENTRO", cityIBGE: code(3549904), price: 1})
	insert(t, pool, seed{caixaID: "3", uf: "RS", city: "SANTA MARIA", district: "CAMOBI", cityIBGE: code(4316907), price: 1})
	insert(t, pool, seed{caixaID: "4", uf: "DF", city: "SANTA MARIA", district: "SANTA MARIA SUL", cityIBGE: code(5300108), price: 1})
	insert(t, pool, seed{caixaID: "5", uf: "RJ", city: "ARARUAMA", district: "CENTRO", cityIBGE: code(3300209), price: 1})
	svc := search.NewService(NewReader(pool))

	places, err := svc.Places(context.Background(), "sao joze")
	if err != nil {
		t.Fatal(err)
	}
	if len(places) == 0 || places[0].Label != "São José" || places[0].UF != "SC" || places[0].City != "SAO JOSE" ||
		places[0].CityIBGE == nil || *places[0].CityIBGE != 4216602 {
		t.Errorf("\"sao joze\" = %+v, esperado São José (SC) primeiro", places)
	}

	places, err = svc.Places(context.Background(), "santa maria")
	if err != nil {
		t.Fatal(err)
	}
	var cities []string
	for _, p := range places {
		if p.Kind == "city" {
			cities = append(cities, p.Label+"/"+p.UF)
		}
	}
	sort.Strings(cities)
	if !slices.Equal(cities, []string{"Santa Maria/DF", "Santa Maria/RS"}) {
		t.Errorf("\"santa maria\" = %v, esperado as opções do DF e do RS", cities)
	}
}

func TestSearchFiltersAndPagination(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	for i := range 25 {
		s := seed{caixaID: fmt.Sprint(100 + i), uf: "RJ", city: "NITEROI", district: "ICARAI", cityIBGE: code(3303302),
			price: int64(100000 + i*1000), discount: int32(1000 + i*100), financing: i%2 == 0, areaDM2: int64(5000 + i*100),
			bedrooms: int32(1 + i%3), lat: -22.90 + float64(i)*0.001, lon: -43.10, firstSeen: fmt.Sprintf("2026-11-%02d", 1+i%9)}
		if i%5 == 0 {
			s.ptype = "house"
		}
		insert(t, pool, s)
	}
	insert(t, pool, seed{caixaID: "999", uf: "SP", city: "SAO PAULO", district: "SE", price: 1, lat: -23.5, lon: -46.6})
	if _, err := pool.Exec(ctx, `INSERT INTO source_files (sha256, uf, list_generated_on, path, bytes, applied_at)
		VALUES (repeat('a', 64), 'RJ', '2026-11-09', 'RJ/x.csv', 1, now())`); err != nil {
		t.Fatal(err)
	}
	svc := search.NewService(NewReader(pool))

	count := func(f search.Filter) int {
		t.Helper()
		res, err := svc.Search(ctx, f, search.SortRecent, "", 100)
		if err != nil {
			t.Fatal(err)
		}
		return len(res.Items)
	}
	ptr64 := func(v int64) *int64 { return &v }
	ptr32 := func(v int32) *int32 { return &v }
	yes := true
	cases := map[string]struct {
		f    search.Filter
		want int
	}{
		"UF":             {search.Filter{UF: "rj"}, 25},
		"cidade":         {search.Filter{City: "sao paulo"}, 1},
		"tipo":           {search.Filter{Types: []string{"house"}}, 5},
		"faixa de preço": {search.Filter{MinPriceCents: ptr64(110000), MaxPriceCents: ptr64(114000)}, 5},
		"desconto":       {search.Filter{MinDiscountBP: ptr32(3000)}, 5},
		"financiamento":  {search.Filter{UF: "RJ", Financing: &yes}, 13},
		"área":           {search.Filter{MinAreaDM2: ptr64(7000)}, 5},
		"quartos":        {search.Filter{UF: "RJ", MinBedrooms: ptr32(3)}, 8},
		"área do mapa":   {search.Filter{BBox: &search.BBox{MinLat: -22.90, MaxLat: -22.895, MinLon: -43.2, MaxLon: -43.0}}, 6},
	}
	for name, c := range cases {
		if got := count(c.f); got != c.want {
			t.Errorf("%s: %d imóveis, esperado %d", name, got, c.want)
		}
	}

	// Paginação: todas as páginas juntas trazem cada imóvel uma vez, na ordem certa.
	for _, s := range []search.Sort{search.SortRecent, search.SortPrice, search.SortDiscount} {
		var ids []string
		var prices []int64
		cursor := ""
		for page := 0; page < 20; page++ {
			res, err := svc.Search(ctx, search.Filter{UF: "RJ"}, s, cursor, 7)
			if err != nil {
				t.Fatal(err)
			}
			for _, it := range res.Items {
				ids = append(ids, it.ID)
				prices = append(prices, it.PriceCents)
			}
			if cursor = res.NextCursor; cursor == "" {
				break
			}
		}
		unique := map[string]bool{}
		for _, id := range ids {
			unique[id] = true
		}
		if len(ids) != 25 || len(unique) != 25 {
			t.Errorf("%s: %d itens, %d distintos; esperado 25", s, len(ids), len(unique))
		}
		if s == search.SortPrice && !slices.IsSorted(prices) {
			t.Errorf("menor preço fora de ordem: %v", prices)
		}
	}

	res, _ := svc.Search(ctx, search.Filter{UF: "RJ"}, search.SortRecent, "", 1)
	if res.ListDate == nil || res.ListDate.Format(time.DateOnly) != "2026-11-09" || !res.Items[0].IsNew {
		t.Errorf("data da lista %v, primeiro item novo %v", res.ListDate, res.Items[0].IsNew)
	}
}

// Com a base do tamanho da Caixa (25 mil imóveis), a busca com filtros responde em menos de
// 300 ms no p95 (critério da Etapa 2).
func TestSearchPerformance(t *testing.T) {
	pool := dbtest.New(t)
	ctx := context.Background()
	_, err := pool.Exec(ctx, `
		INSERT INTO listings (caixa_id, uf, city, district, address, price_cents, appraisal_cents, discount_bp,
			accepts_financing, description, property_type, area_private_dm2, bedrooms, sale_mode, sale_mode_text,
			source_url, first_seen_on, last_seen_on, from_initial_load, status, lat, lon, geo_precision)
		SELECT (1000000 + i)::text,
			(ARRAY['RJ','SP','GO','MG','PE','RS','BA'])[1 + i % 7],
			'CIDADE ' || (i % 300), 'BAIRRO ' || (i % 2000), 'RUA ' || i || ', N. 1',
			50000000 + (i * 7919) % 90000000, 200000000, (i * 37) % 9000,
			i % 10 = 0, 'Apartamento', (ARRAY['apartment','house','land','commercial'])[1 + i % 4],
			3000 + i % 20000, 1 + i % 4,
			(ARRAY['direct_online','sfi_auction','online','open_bid'])[1 + i % 4], 'Venda', 'https://x',
			DATE '2026-08-01' + (i % 100), DATE '2026-11-09', false, 'active',
			-30 + (i % 1500) * 0.01, -55 + (i % 1300) * 0.01, 'number'
		FROM generate_series(1, 25000) AS i`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `ANALYZE listings`); err != nil {
		t.Fatal(err)
	}
	svc := search.NewService(NewReader(pool))
	ptr64 := func(v int64) *int64 { return &v }
	ptr32 := func(v int32) *int32 { return &v }
	filters := []search.Filter{
		{},
		{UF: "RJ"},
		{UF: "SP", Types: []string{"apartment"}, MinDiscountBP: ptr32(4000)},
		{MinPriceCents: ptr64(60000000), MaxPriceCents: ptr64(90000000), MinBedrooms: ptr32(2)},
		{BBox: &search.BBox{MinLat: -25, MaxLat: -20, MinLon: -50, MaxLon: -44}},
		{City: "CIDADE 12"},
	}
	var times []time.Duration
	for round := 0; round < 5; round++ {
		for _, f := range filters {
			for _, s := range []search.Sort{search.SortRecent, search.SortPrice, search.SortDiscount} {
				start := time.Now()
				if _, err := svc.Search(ctx, f, s, "", 30); err != nil {
					t.Fatal(err)
				}
				times = append(times, time.Since(start))
			}
		}
	}
	slices.Sort(times)
	p95 := times[len(times)*95/100]

	// Tiles do mapa: o país inteiro em grupos (zoom 4) e uma cidade, imóvel a imóvel (zoom 12).
	tiles := search.NewTiles(NewReader(pool))
	var tileTimes []string
	for _, z := range []int{4, 8, 12} {
		x, y := tileOf(-22.5, -48.5, z)
		start := time.Now()
		tile, err := tiles.Tile(ctx, search.Filter{}, z, x, y)
		if err != nil || len(tile) == 0 {
			t.Fatalf("tile %d/%d/%d: %d bytes, %v", z, x, y, len(tile), err)
		}
		tileTimes = append(tileTimes, fmt.Sprintf("z%d %s %d B", z, time.Since(start).Round(time.Millisecond), len(tile)))
	}
	t.Logf("busca com 25 mil imóveis: p95 %s, máximo %s; tiles: %v", p95, times[len(times)-1], tileTimes)
	if p95 > 300*time.Millisecond {
		t.Errorf("p95 = %s, acima de 300 ms", p95)
	}
}

// tileOf devolve o tile (x, y) do ponto no zoom z, em Web Mercator.
func tileOf(lat, lon float64, z int) (int, int) {
	n := math.Exp2(float64(z))
	x := int((lon + 180) / 360 * n)
	rad := lat * math.Pi / 180
	y := int((1 - math.Log(math.Tan(rad)+1/math.Cos(rad))/math.Pi) / 2 * n)
	return x, y
}
