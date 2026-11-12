package catalog

import (
	"slices"
	"testing"
	"time"
)

func day(d int) time.Time { return time.Date(2026, 11, d, 0, 0, 0, 0, time.UTC) }

var testCities = NewCityIndex([]City{
	{3300209, "RJ", "Araruama"},
	{3304557, "RJ", "Rio de Janeiro"},
	{5300108, "DF", "Brasília"},
	{1506500, "PA", "Santa Izabel do Pará"},
})

func item(id string, price int64) Item {
	return Item{CaixaID: id, UF: "RJ", City: "ARARUAMA", District: "CENTRO", Address: "RUA A, N. " + id,
		PriceCents: price, AppraisalCents: 2 * price, DiscountBP: 5000, PropertyType: "house",
		SaleMode: "direct_online", SaleModeText: "Venda Direta Online", SourceURL: "https://x/?hdnimovel=" + id}
}

func listing(it Item, status string, firstSeen int, fromInitial bool) Listing {
	code := int32(3300209)
	return Listing{Item: it, CityIBGE: &code, FirstSeenOn: day(firstSeen), LastSeenOn: day(firstSeen),
		FromInitialLoad: fromInitial, Status: status}
}

func file(d int, prevRows int) FileInfo {
	return FileInfo{UF: "RJ", ListDate: day(d), PrevRows: prevRows}
}

func kinds(events []Event) []string {
	var out []string
	for _, e := range events {
		out = append(out, e.CaixaID+":"+e.Kind)
	}
	return out
}

func assertKinds(t *testing.T, ch Changes, want ...string) {
	t.Helper()
	if got := kinds(ch.Events); !slices.Equal(got, want) {
		t.Errorf("eventos = %v, esperado %v", got, want)
	}
}

func TestCompareInitialLoad(t *testing.T) {
	f := FileInfo{UF: "RJ", ListDate: day(6), Initial: true}
	ch := Compare(f, []Item{item("1", 100), item("2", 200)}, nil, nil, testCities)
	assertKinds(t, ch) // carga inicial: nenhum evento
	if len(ch.New) != 2 || len(ch.History) != 2 {
		t.Fatalf("novos %d, histórico %d; esperado 2 e 2", len(ch.New), len(ch.History))
	}
	for _, l := range ch.New {
		if !l.FromInitialLoad || l.Status != StatusActive || !l.FirstSeenOn.Equal(day(6)) || !l.LastSeenOn.Equal(day(6)) {
			t.Errorf("imóvel da carga inicial = %+v", l)
		}
	}
}

func TestCompareNewListing(t *testing.T) {
	old := listing(item("1", 100), StatusActive, 6, true)
	ch := Compare(file(7, 1), []Item{item("1", 100), item("2", 200)}, []Listing{old}, nil, testCities)
	assertKinds(t, ch, "2:new")
	if len(ch.New) != 1 || ch.New[0].FromInitialLoad || len(ch.History) != 1 || ch.History[0].CaixaID != "2" {
		t.Errorf("novos %+v, histórico %+v", ch.New, ch.History)
	}
	if ch.Events[0].FromInitialLoad {
		t.Error("o evento new de um imóvel novo não vem da carga inicial")
	}
}

func TestComparePriceChanges(t *testing.T) {
	a := listing(item("1", 100), StatusActive, 6, false)
	b := listing(item("2", 100), StatusActive, 6, false)
	ch := Compare(file(7, 2), []Item{item("1", 90), item("2", 120)}, []Listing{a, b}, nil, testCities)
	assertKinds(t, ch, "1:price_down", "2:price_up")
	if d := ch.Events[0].Detail; d["from"] != int64(100) || d["to"] != int64(90) {
		t.Errorf("detalhe da queda = %v", d)
	}
	if len(ch.History) != 2 || len(ch.Changed) != 2 || ch.Changed[0].PriceCents != 90 {
		t.Errorf("histórico %d, mudados %+v", len(ch.History), ch.Changed)
	}
}

func TestCompareSaleMode(t *testing.T) {
	old := listing(item("1", 100), StatusActive, 6, false)
	auction := item("1", 100)
	auction.SaleMode, auction.SaleModeText = "sfi_auction", "Leilão SFI - Edital Único"
	ch := Compare(file(7, 1), []Item{auction}, []Listing{old}, nil, testCities)
	assertKinds(t, ch, "1:mode_changed")
	if len(ch.History) != 1 {
		t.Error("mudança de modalidade gera linha no histórico")
	}

	// Só o texto mudou, o código continua: atualiza sem evento e sem histórico.
	other := listing(item("2", 100), StatusActive, 6, false)
	other.SaleMode, other.SaleModeText = "other", "Venda Especial"
	renamed := other.Item
	renamed.SaleModeText = "Venda Especial 2"
	ch = Compare(file(7, 1), []Item{renamed}, []Listing{other}, nil, testCities)
	assertKinds(t, ch)
	if len(ch.Changed) != 1 || len(ch.History) != 0 || ch.Changed[0].SaleModeText != "Venda Especial 2" {
		t.Errorf("mudados %+v, histórico %d", ch.Changed, len(ch.History))
	}
}

func TestCompareOtherFieldsUpdateWithoutEvent(t *testing.T) {
	old := listing(item("1", 100), StatusActive, 6, false)
	moved := item("1", 100)
	moved.Address = "RUA NOVA, N. 9"
	ch := Compare(file(7, 1), []Item{moved}, []Listing{old}, nil, testCities)
	assertKinds(t, ch)
	if len(ch.Changed) != 1 || ch.Changed[0].Address != "RUA NOVA, N. 9" || len(ch.History) != 0 {
		t.Errorf("mudados %+v, histórico %d", ch.Changed, len(ch.History))
	}
	if !ch.Changed[0].LastSeenOn.Equal(day(7)) {
		t.Errorf("last_seen_on = %v", ch.Changed[0].LastSeenOn)
	}
}

func TestCompareUnchangedOnlyMarksSeen(t *testing.T) {
	old := listing(item("1", 100), StatusActive, 6, false)
	ch := Compare(file(7, 1), []Item{item("1", 100)}, []Listing{old}, nil, testCities)
	assertKinds(t, ch)
	if len(ch.Changed) != 0 || len(ch.History) != 0 || !slices.Equal(ch.Seen, []string{"1"}) {
		t.Errorf("mudados %d, histórico %d, vistos %v", len(ch.Changed), len(ch.History), ch.Seen)
	}
}

func TestCompareFirstAbsenceMarksMissing(t *testing.T) {
	a := listing(item("1", 100), StatusActive, 6, false)
	b := listing(item("2", 100), StatusActive, 6, false)
	ch := Compare(file(7, 2), []Item{item("1", 100)}, []Listing{a, b}, nil, testCities)
	assertKinds(t, ch, "2:missing")
	if len(ch.Changed) != 1 || ch.Changed[0].Status != StatusMissing || !ch.Changed[0].MissingSince.Equal(day(7)) {
		t.Errorf("mudados %+v", ch.Changed)
	}
}

func TestCompareSecondAbsenceRemovesWithFirstAbsenceDate(t *testing.T) {
	a := listing(item("1", 100), StatusActive, 6, false)
	b := listing(item("2", 100), StatusMissing, 6, false)
	since := day(7)
	b.MissingSince = &since
	ch := Compare(file(8, 2), []Item{item("1", 100)}, []Listing{a, b}, nil, testCities)
	assertKinds(t, ch, "2:removed")
	got := ch.Changed[0]
	if got.Status != StatusRemoved || !got.RemovedOn.Equal(day(7)) || got.MissingSince != nil {
		t.Errorf("removido = status %s, removed_on %v, missing_since %v", got.Status, got.RemovedOn, got.MissingSince)
	}
}

// Ausente desde a mesma data: não é a segunda coleta válida. Não acontece na prática
// (arquivo da mesma data não é aplicado), mas a regra não pode remover.
func TestCompareMissingSinceSameDateDoesNotRemove(t *testing.T) {
	b := listing(item("2", 100), StatusMissing, 6, false)
	since := day(7)
	b.MissingSince = &since
	ch := Compare(file(7, 1), []Item{item("1", 100)}, []Listing{b}, nil, testCities)
	for _, e := range ch.Events {
		if e.Kind == EventRemoved {
			t.Error("removeu na mesma data da primeira ausência")
		}
	}
}

func TestCompareReturned(t *testing.T) {
	missing := listing(item("1", 100), StatusMissing, 3, true)
	since := day(7)
	missing.MissingSince = &since
	removed := listing(item("2", 100), StatusRemoved, 3, false)
	removedOn := day(5)
	removed.RemovedOn = &removedOn

	ch := Compare(file(8, 2), []Item{item("1", 100), item("2", 80)}, []Listing{missing}, []Listing{removed}, testCities)
	assertKinds(t, ch, "1:returned", "2:returned", "2:price_down")
	for _, l := range ch.Changed {
		if l.Status != StatusActive || l.MissingSince != nil || l.RemovedOn != nil || !l.FirstSeenOn.Equal(day(3)) {
			t.Errorf("reaparecido = %+v", l)
		}
	}
	if !ch.Changed[0].FromInitialLoad || ch.Events[0].Detail["previous_status"] != StatusMissing {
		t.Error("o reaparecimento mantém from_initial_load e registra a situação anterior")
	}
	if len(ch.History) != 1 || ch.History[0].CaixaID != "2" {
		t.Errorf("histórico = %+v; só o que voltou com outro preço ganha linha", ch.History)
	}
}

func TestCompareTruncatedFileDoesNotMarkAbsences(t *testing.T) {
	var inUF []Listing
	for _, id := range []string{"1", "2", "3", "4", "5"} {
		inUF = append(inUF, listing(item(id, 100), StatusActive, 6, false))
	}
	missing := listing(item("6", 100), StatusMissing, 6, false)
	since := day(7)
	missing.MissingSince = &since
	inUF = append(inUF, missing)

	// 2 imóveis contra 6 no último arquivo: truncado. Aplica o novo e a mudança de preço.
	ch := Compare(file(8, 6), []Item{item("1", 90), item("9", 100)}, inUF, nil, testCities)
	if !ch.Truncated {
		t.Fatal("2 de 6 deveria ser truncado")
	}
	assertKinds(t, ch, "1:price_down", "9:new")
}

func TestCompareHalfIsNotTruncated(t *testing.T) {
	if IsTruncated(5, 10) || !IsTruncated(4, 10) || IsTruncated(0, 0) {
		t.Error("a regra é menos da metade do último arquivo aplicado")
	}
}

func TestCompareListingMovedFromAnotherUF(t *testing.T) {
	sp := item("1", 100)
	sp.UF, sp.City = "SP", "SAO PAULO"
	elsewhere := listing(sp, StatusActive, 6, false)
	ch := Compare(file(7, 1), []Item{item("1", 100)}, nil, []Listing{elsewhere}, testCities)
	assertKinds(t, ch)
	if len(ch.New) != 0 || len(ch.Changed) != 1 || ch.Changed[0].UF != "RJ" {
		t.Errorf("novos %d, mudados %+v", len(ch.New), ch.Changed)
	}
}

func TestCompareEventsCopyFromInitialLoad(t *testing.T) {
	old := listing(item("1", 100), StatusActive, 6, true)
	ch := Compare(file(7, 1), []Item{item("1", 90)}, []Listing{old}, nil, testCities)
	if len(ch.Events) != 1 || !ch.Events[0].FromInitialLoad {
		t.Errorf("eventos = %+v", ch.Events)
	}
}

func TestCompareResolvesCity(t *testing.T) {
	df := item("2", 100)
	df.UF, df.City = "DF", "SAMAMBAIA"
	district := item("3", 100)
	district.City = "TERRA VERMELHA"
	ch := Compare(FileInfo{UF: "RJ", ListDate: day(6), Initial: true}, []Item{item("1", 100), df, district}, nil, nil, testCities)
	codes := map[string]*int32{}
	for _, l := range ch.New {
		codes[l.CaixaID] = l.CityIBGE
	}
	if codes["1"] == nil || *codes["1"] != 3300209 || codes["2"] == nil || *codes["2"] != 5300108 || codes["3"] != nil {
		t.Errorf("códigos = %v %v %v", codes["1"], codes["2"], codes["3"])
	}
}

func TestCityIndex(t *testing.T) {
	cases := []struct {
		uf, city string
		want     int32
	}{
		{"RJ", "RIO DE JANEIRO", 3304557},
		{"RJ", "rio  de janeiro", 3304557},
		{"DF", "CEILANDIA", 5300108},
		{"PA", "SANTA ISABEL DO PARA", 1506500},
		{"RJ", "ARARUAMA", 3300209},
		{"SP", "ARARUAMA", 0}, // nome certo na UF errada não casa
	}
	for _, c := range cases {
		got := testCities.Resolve(c.uf, c.city)
		if (c.want == 0) != (got == nil) || (got != nil && *got != c.want) {
			t.Errorf("Resolve(%s, %s) = %v, esperado %d", c.uf, c.city, got, c.want)
		}
	}
}
