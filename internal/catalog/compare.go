package catalog

import (
	"maps"
	"time"
)

// Situação de um imóvel no catálogo.
const (
	StatusActive  = "active"
	StatusMissing = "missing"
	StatusRemoved = "removed"
)

// Tipos de evento (docs/04-dados-caixa.md, seção 4).
const (
	EventNew         = "new"
	EventPriceDown   = "price_down"
	EventPriceUp     = "price_up"
	EventModeChanged = "mode_changed"
	EventMissing     = "missing"
	EventRemoved     = "removed"
	EventReturned    = "returned"
)

// Listing é o estado de um imóvel no catálogo: os dados da última lista em que
// apareceu e o ciclo de vida.
type Listing struct {
	Item
	CityIBGE        *int32
	FirstSeenOn     time.Time
	LastSeenOn      time.Time
	FromInitialLoad bool
	Status          string
	MissingSince    *time.Time
	RemovedOn       *time.Time
}

// FileInfo descreve o arquivo que está sendo aplicado a uma UF.
type FileInfo struct {
	UF       string
	ListDate time.Time
	// Initial é verdadeiro quando a UF ainda não tem nenhum arquivo aplicado.
	Initial bool
	// PrevRows é o número de imóveis do último arquivo aplicado na UF.
	PrevRows int
}

// HistoryRow é uma linha do histórico de preço.
type HistoryRow struct {
	CaixaID    string
	ListDate   time.Time
	PriceCents int64
	DiscountBP int32
	SaleMode   string
}

// Event é um acontecimento na vida de um imóvel.
type Event struct {
	CaixaID         string
	Kind            string
	Detail          map[string]any
	ListDate        time.Time
	FromInitialLoad bool
}

// Changes é o que um arquivo muda no catálogo.
type Changes struct {
	Truncated bool
	New       []Listing // imóveis que entram agora
	Changed   []Listing // imóveis existentes com algum campo ou situação diferente
	Seen      []string  // todos os imóveis presentes no arquivo e já existentes (last_seen_on)
	History   []HistoryRow
	Events    []Event
}

// IsTruncated aplica a proteção da seção 3.6: com menos da metade dos imóveis do último
// arquivo aplicado, o arquivo é tratado como truncado.
func IsTruncated(rows, prevRows int) bool {
	return prevRows > 0 && rows*2 < prevRows
}

// Compare decide o que muda no catálogo com um arquivo novo.
//
// inUF são os imóveis ativos ou ausentes da UF. elsewhere são os imóveis do arquivo que
// já existem no catálogo fora disso: removidos ou de outra UF. cities resolve o código
// do município.
func Compare(file FileInfo, items []Item, inUF, elsewhere []Listing, cities CityIndex) Changes {
	known := make(map[string]Listing, len(inUF)+len(elsewhere))
	for _, l := range elsewhere {
		known[l.CaixaID] = l
	}
	for _, l := range inUF {
		known[l.CaixaID] = l
	}

	ch := Changes{Truncated: !file.Initial && IsTruncated(len(items), file.PrevRows)}
	present := make(map[string]bool, len(items))
	for _, item := range items {
		present[item.CaixaID] = true
		city := cities.Resolve(item.UF, item.City)
		old, exists := known[item.CaixaID]
		if !exists {
			l := Listing{Item: item, CityIBGE: city, FirstSeenOn: file.ListDate, LastSeenOn: file.ListDate,
				FromInitialLoad: file.Initial, Status: StatusActive}
			ch.New = append(ch.New, l)
			ch.History = append(ch.History, historyRow(item, file.ListDate))
			if !file.Initial {
				ch.Events = append(ch.Events, event(l, EventNew, nil, file.ListDate))
			}
			continue
		}

		ch.Seen = append(ch.Seen, item.CaixaID)
		l := old
		changed := false
		if old.Status != StatusActive {
			l.Status, l.MissingSince, l.RemovedOn = StatusActive, nil, nil
			ch.Events = append(ch.Events, event(l, EventReturned, map[string]any{"previous_status": old.Status}, file.ListDate))
			changed = true
		}
		switch {
		case item.PriceCents < old.PriceCents:
			ch.Events = append(ch.Events, event(l, EventPriceDown, map[string]any{"from": old.PriceCents, "to": item.PriceCents}, file.ListDate))
		case item.PriceCents > old.PriceCents:
			ch.Events = append(ch.Events, event(l, EventPriceUp, map[string]any{"from": old.PriceCents, "to": item.PriceCents}, file.ListDate))
		}
		if item.SaleMode != old.SaleMode {
			ch.Events = append(ch.Events, event(l, EventModeChanged, map[string]any{"from": old.SaleMode, "to": item.SaleMode}, file.ListDate))
		}
		if item.PriceCents != old.PriceCents || item.DiscountBP != old.DiscountBP || item.SaleMode != old.SaleMode {
			ch.History = append(ch.History, historyRow(item, file.ListDate))
		}
		if !sameItem(old.Item, item) || !samePtr(old.CityIBGE, city) {
			l.Item, l.CityIBGE = item, city
			changed = true
		}
		if changed {
			l.LastSeenOn = file.ListDate
			ch.Changed = append(ch.Changed, l)
		}
	}

	if file.Initial || ch.Truncated {
		return ch // carga inicial não tem ausentes; arquivo truncado não marca ninguém
	}
	for _, old := range inUF {
		if present[old.CaixaID] {
			continue
		}
		l := old
		switch {
		case old.Status == StatusActive:
			date := file.ListDate
			l.Status, l.MissingSince = StatusMissing, &date
			ch.Events = append(ch.Events, event(l, EventMissing, nil, file.ListDate))
		case old.Status == StatusMissing && old.MissingSince != nil && old.MissingSince.Before(file.ListDate):
			l.Status, l.RemovedOn, l.MissingSince = StatusRemoved, old.MissingSince, nil
			ch.Events = append(ch.Events, event(l, EventRemoved, map[string]any{"missing_since": old.MissingSince.Format(time.DateOnly)}, file.ListDate))
		default:
			continue
		}
		ch.Changed = append(ch.Changed, l)
	}
	return ch
}

func historyRow(item Item, date time.Time) HistoryRow {
	return HistoryRow{CaixaID: item.CaixaID, ListDate: date, PriceCents: item.PriceCents, DiscountBP: item.DiscountBP, SaleMode: item.SaleMode}
}

func event(l Listing, kind string, detail map[string]any, date time.Time) Event {
	return Event{CaixaID: l.CaixaID, Kind: kind, Detail: detail, ListDate: date, FromInitialLoad: l.FromInitialLoad}
}

// sameItem compara todos os campos que vêm da lista.
func sameItem(a, b Item) bool {
	return a.CaixaID == b.CaixaID && a.UF == b.UF && a.City == b.City && a.District == b.District &&
		a.Address == b.Address && a.PriceCents == b.PriceCents && a.AppraisalCents == b.AppraisalCents &&
		a.DiscountBP == b.DiscountBP && a.AcceptsFinancing == b.AcceptsFinancing &&
		a.Description == b.Description && a.PropertyType == b.PropertyType &&
		samePtr(a.AreaTotalDM2, b.AreaTotalDM2) && samePtr(a.AreaPrivateDM2, b.AreaPrivateDM2) &&
		samePtr(a.AreaLandDM2, b.AreaLandDM2) && samePtr(a.Bedrooms, b.Bedrooms) &&
		samePtr(a.ParkingSpots, b.ParkingSpots) && a.SaleMode == b.SaleMode &&
		a.SaleModeText == b.SaleModeText && a.SourceURL == b.SourceURL && maps.Equal(a.Extra, b.Extra)
}

func samePtr[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
