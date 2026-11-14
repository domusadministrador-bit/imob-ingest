package search

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
)

func day(d int) time.Time { return time.Date(2026, 11, d, 0, 0, 0, 0, time.UTC) }

func ptr[T any](v T) *T { return &v }

func TestFilterValidate(t *testing.T) {
	bad := map[string]Filter{
		"uf":             {UF: "RJX"},
		"tipo":           {Types: []string{"castelo"}},
		"modalidade":     {Modes: []string{"leilao"}},
		"preço":          {MinPriceCents: ptr[int64](200), MaxPriceCents: ptr[int64](100)},
		"área":           {MinAreaDM2: ptr[int64](9000), MaxAreaDM2: ptr[int64](100)},
		"mapa invertido": {BBox: &BBox{MinLat: -22, MinLon: -43, MaxLat: -23, MaxLon: -42}},
	}
	for name, f := range bad {
		var fe *FilterError
		if err := f.Validate(); !errors.As(err, &fe) {
			t.Errorf("%s: erro = %v, esperado FilterError", name, err)
		}
	}
	good := Filter{UF: "RJ", Types: []string{"apartment", "house"}, Modes: []string{"sfi_auction"},
		BBox: &BBox{MinLat: -23, MinLon: -44, MaxLat: -22, MaxLon: -43}}
	if err := good.Validate(); err != nil {
		t.Errorf("filtro válido recusado: %v", err)
	}
}

func TestCursorRoundTrip(t *testing.T) {
	last := Row{ID: "0b6a1c2e-0000-4000-8000-000000000001", FirstSeenOn: day(7), PriceCents: 12345, DiscountBP: 6039}
	for _, sort := range []Sort{SortRecent, SortPrice, SortDiscount} {
		k, err := decodeCursor(encodeCursor(sort, last), sort)
		if err != nil || k.ID != last.ID {
			t.Fatalf("%s: %+v, %v", sort, k, err)
		}
		switch sort {
		case SortRecent:
			if !k.Date.Equal(day(7)) {
				t.Errorf("data = %v", k.Date)
			}
		case SortPrice:
			if *k.Price != 12345 {
				t.Errorf("preço = %v", *k.Price)
			}
		case SortDiscount:
			if *k.Discount != 6039 {
				t.Errorf("desconto = %v", *k.Discount)
			}
		}
	}
	if _, err := decodeCursor(encodeCursor(SortPrice, last), SortRecent); err == nil {
		t.Error("cursor de outra ordenação deveria ser recusado")
	}
	if _, err := decodeCursor("lixo!", SortRecent); err == nil {
		t.Error("cursor ilegível deveria ser recusado")
	}
}

func TestSummarize(t *testing.T) {
	lat, lon := -22.9, -43.2
	r := Row{City: "SAO JOSE DOS CAMPOS", CityName: "São José dos Campos", District: "JARDIM DAS INDUSTRIAS",
		FirstSeenOn: day(10), AreaTotalDM2: ptr[int64](9000), AreaLandDM2: ptr[int64](20000),
		Lat: &lat, Lon: &lon, Precision: "district", RadiusM: ptr[int32](1500)}
	s := summarize(r, day(4))
	if s.CityLabel != "São José dos Campos" || s.DistrictLabel != "Jardim das Industrias" {
		t.Errorf("nomes = %q / %q", s.CityLabel, s.DistrictLabel)
	}
	if !s.IsNew || *s.AreaDM2 != 9000 {
		t.Errorf("novidade %v, área %v", s.IsNew, *s.AreaDM2)
	}
	if s.Location == nil || s.Location.Exact() {
		t.Error("precisão de bairro: tem localização, mas não é pino exato")
	}

	initial := summarize(Row{City: "SAMAMBAIA", CityName: "Brasília", FirstSeenOn: day(10), FromInitialLoad: true, Precision: "none"}, day(4))
	if initial.IsNew || initial.CityLabel != "Samambaia" || initial.Location != nil {
		t.Errorf("carga inicial / DF / sem local = %+v", initial)
	}
}

func TestTitleCase(t *testing.T) {
	cases := map[string]string{
		"CAMPO GRANDE DO SUL":    "Campo Grande do Sul",
		"SANTA BARBARA D OESTE":  "Santa Barbara d Oeste",
		"DE LEMOS":               "De Lemos",
		"BANANEIRAS (IGUABINHA)": "Bananeiras (Iguabinha)",
	}
	for in, want := range cases {
		if got := TitleCase(in); got != want {
			t.Errorf("TitleCase(%q) = %q, esperado %q", in, got, want)
		}
	}
}

func TestSearchPaginates(t *testing.T) {
	r := NewMockReader(t)
	r.EXPECT().LatestListDate(mock.Anything).Return(day(10), true, nil).Once()
	rows := []Row{
		{ID: "a", City: "X", FirstSeenOn: day(10)},
		{ID: "b", City: "X", FirstSeenOn: day(9)},
		{ID: "c", City: "X", FirstSeenOn: day(8)},
	}
	r.EXPECT().Search(mock.Anything, mock.MatchedBy(func(f Filter) bool { return f.UF == "RJ" && f.City == "NITEROI" }),
		SortRecent, (*Keyset)(nil), 3, day(3)).Return(rows, nil).Once()

	res, err := NewService(r).Search(context.Background(), Filter{UF: " rj", City: "niteroi"}, "", "", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 2 || res.NextCursor == "" || !res.ListDate.Equal(day(10)) {
		t.Fatalf("página = %d itens, cursor %q, lista %v", len(res.Items), res.NextCursor, res.ListDate)
	}
	k, err := decodeCursor(res.NextCursor, SortRecent)
	if err != nil || k.ID != "b" || !k.Date.Equal(day(9)) {
		t.Errorf("cursor aponta para %+v, esperado o último item mostrado (b)", k)
	}
}

func TestSearchRejectsInvalidInput(t *testing.T) {
	svc := NewService(NewMockReader(t)) // nenhuma consulta deve chegar ao banco
	for _, c := range []struct {
		f    Filter
		sort Sort
		cur  string
	}{
		{Filter{Types: []string{"x"}}, "", ""},
		{Filter{}, "barato", ""},
		{Filter{}, SortRecent, "lixo"},
	} {
		var fe *FilterError
		if _, err := svc.Search(context.Background(), c.f, c.sort, c.cur, 10); !errors.As(err, &fe) {
			t.Errorf("%+v: erro = %v", c, err)
		}
	}
}

func TestPlaces(t *testing.T) {
	r := NewMockReader(t)
	r.EXPECT().Places(mock.Anything, "santa maria", placeCandidates).Return([]PlaceRow{
		{Kind: "city", UF: "RS", City: "SANTA MARIA", IBGEName: "Santa Maria", Listings: 40},
		{Kind: "city", UF: "DF", City: "SANTA MARIA", IBGEName: "Brasília", Listings: 12},
		{Kind: "district", UF: "SP", City: "SAO PAULO", District: "VILA SANTA MARIA", IBGEName: "São Paulo", Listings: 3},
	}, nil).Once()
	svc := NewService(r)
	places, err := svc.Places(context.Background(), " santa maria ")
	if err != nil {
		t.Fatal(err)
	}
	got := []string{places[0].Label + "/" + places[0].UF, places[1].Label + "/" + places[1].UF, places[2].Label + "/" + places[2].CityLabel}
	want := []string{"Santa Maria/RS", "Santa Maria/DF", "Vila Santa Maria/São Paulo"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("lugar %d = %q, esperado %q", i, got[i], want[i])
		}
	}
	if p, _ := svc.Places(context.Background(), "s"); p != nil {
		t.Error("com uma letra só, não busca")
	}
}

func TestRankPlacesPrefersCitiesOnNearTie(t *testing.T) {
	// Semelhanças reais de "sao joze": bairros "São João" 0,545; cidade de São José 0,5.
	rows := []PlaceRow{
		{Kind: "district", District: "SAO JOAO", UF: "MG", Listings: 3, Similarity: 0.545},
		{Kind: "district", District: "SAO JOAO", UF: "PA", Listings: 3, Similarity: 0.545},
		{Kind: "city", City: "SAO JOSE", UF: "SC", Listings: 19, Similarity: 0.5},
		{Kind: "district", District: "SAO JOSE", UF: "RS", Listings: 9, Similarity: 0.5},
		{Kind: "city", City: "SAO JOSE DO RIO PRETO", UF: "SP", Listings: 146, Similarity: 0.27},
	}
	got := rankPlaces(rows, 3)
	if len(got) != 3 || got[0].City != "SAO JOSE" || got[0].Kind != "city" {
		t.Fatalf("primeiro = %+v, esperado a cidade de São José", got)
	}
	// Bairro muito mais parecido continua na frente da cidade pouco parecida.
	if got[1].Kind != "district" || got[2].Kind != "district" {
		t.Errorf("ordem = %+v", got)
	}
	// Empate exato: mais imóveis primeiro.
	tie := rankPlaces([]PlaceRow{{Kind: "district", Listings: 1, Similarity: 1}, {Kind: "district", Listings: 30, Similarity: 1}}, 2)
	if tie[0].Listings != 30 {
		t.Errorf("desempate por imóveis = %+v", tie)
	}
}
