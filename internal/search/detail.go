package search

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"
	"time"
)

// Leitura para o app: detalhe de um imóvel, lote por IDs, histórico e feed de mudanças.

var (
	// ErrNotFound: o imóvel não existe ou está oculto.
	ErrNotFound = errors.New("imóvel não encontrado")
)

const (
	// MaxBatch é quantos imóveis cabem numa consulta por IDs.
	MaxBatch = 100
	// DefaultEvents e MaxEvents limitam uma página do feed de mudanças.
	DefaultEvents = 500
	MaxEvents     = 1000
)

// Situação do imóvel na lista da Caixa.
const (
	StatusActive  = "active"  // na lista mais recente
	StatusMissing = "missing" // faltou na lista mais recente
	StatusRemoved = "removed" // saiu da lista
)

// DetailFields são os campos do imóvel que não estão no card da busca.
type DetailFields struct {
	Address        string
	Description    string
	SaleModeText   string
	LastSeenOn     time.Time
	Status         string
	MissingSince   *time.Time
	RemovedOn      *time.Time
	MatchedAddress string
	CensusSector   string
	AddressCount   *int32
}

// DetailRow é um imóvel com todos os campos, como o repositório devolve.
type DetailRow struct {
	Row
	DetailFields
}

// Detail é o imóvel completo, com os nomes prontos para a tela.
type Detail struct {
	Summary
	DetailFields
}

// HistoryEntry é o preço, o desconto e a modalidade numa data de lista.
type HistoryEntry struct {
	ListDate   time.Time
	PriceCents int64
	DiscountBP int32
	SaleMode   string
}

// Event é uma mudança no imóvel entre duas listas.
type Event struct {
	ID              int64 // ordem no feed; não sai na API
	ListingID       string
	Kind            string // new, price_down, price_up, mode_changed, missing, removed, returned
	ListDate        time.Time
	Detail          json.RawMessage
	FromInitialLoad bool
	RecordedAt      time.Time
}

// History é o histórico de um imóvel.
type History struct {
	Entries []HistoryEntry
	Events  []Event
}

// EventPage é uma página do feed de mudanças.
type EventPage struct {
	Events     []Event
	NextCursor string // passe de volta para continuar; igual ao recebido quando não houve nada novo
	HasMore    bool
}

// DetailReader lê imóveis, histórico e eventos.
type DetailReader interface {
	// LatestListDate devolve a data da lista mais recente já aplicada.
	LatestListDate(ctx context.Context) (date time.Time, found bool, err error)
	Listings(ctx context.Context, ids []string, recentSince time.Time) ([]DetailRow, error)
	// History devolve ErrNotFound quando o imóvel não existe.
	History(ctx context.Context, id string) (History, error)
	EventsAfter(ctx context.Context, afterID int64, limit int) ([]Event, error)
}

// Details é o caso de uso da leitura de imóveis para o app.
type Details struct {
	r DetailReader
}

// NewDetails monta o caso de uso.
func NewDetails(r DetailReader) *Details { return &Details{r: r} }

// Get devolve um imóvel em qualquer situação; ErrNotFound se não existe ou está oculto.
func (d *Details) Get(ctx context.Context, id string) (Detail, error) {
	items, err := d.GetMany(ctx, []string{id})
	if err != nil {
		return Detail{}, err
	}
	if len(items) == 0 {
		return Detail{}, ErrNotFound
	}
	return items[0], nil
}

// GetMany devolve os imóveis encontrados, na ordem pedida, sem repetir. Até MaxBatch IDs.
func (d *Details) GetMany(ctx context.Context, ids []string) ([]Detail, error) {
	ids = uniq(ids)
	if len(ids) > MaxBatch {
		return nil, &FilterError{"ids", "no máximo " + strconv.Itoa(MaxBatch) + " por consulta"}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	recentSince, err := d.recentSince(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := d.r.Listings(ctx, ids, recentSince)
	if err != nil {
		return nil, err
	}
	byID := make(map[string]DetailRow, len(rows))
	for _, r := range rows {
		byID[r.ID] = r
	}
	out := make([]Detail, 0, len(rows))
	for _, id := range ids {
		if r, ok := byID[id]; ok {
			out = append(out, Detail{Summary: summarize(r.Row, recentSince), DetailFields: r.DetailFields})
		}
	}
	return out, nil
}

// History devolve o histórico de preço e os eventos de um imóvel.
func (d *Details) History(ctx context.Context, id string) (History, error) {
	return d.r.History(ctx, id)
}

// Events devolve a próxima página do feed de mudanças. Cursor vazio começa do início.
func (d *Details) Events(ctx context.Context, cursor string, limit int) (EventPage, error) {
	after, err := decodeEventCursor(cursor)
	if err != nil {
		return EventPage{}, err
	}
	if limit <= 0 {
		limit = DefaultEvents
	}
	limit = min(limit, MaxEvents)
	events, err := d.r.EventsAfter(ctx, after, limit)
	if err != nil {
		return EventPage{}, err
	}
	page := EventPage{Events: events, NextCursor: cursor, HasMore: len(events) == limit}
	if n := len(events); n > 0 {
		page.NextCursor = encodeEventCursor(events[n-1].ID)
	}
	return page, nil
}

func (d *Details) recentSince(ctx context.Context) (time.Time, error) {
	latest, found, err := d.r.LatestListDate(ctx)
	if err != nil || !found {
		return time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC), err // sem lista aplicada, nada é novo
	}
	return latest.Add(-NewWindow), nil
}

// O cursor do feed é opaco: a ordem interna dos eventos não vira identificador público.
func encodeEventCursor(id int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte("e" + strconv.FormatInt(id, 10)))
}

func decodeEventCursor(cursor string) (int64, error) {
	if cursor == "" {
		return 0, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil || len(raw) < 2 || raw[0] != 'e' {
		return 0, &FilterError{"cursor", "cursor inválido"}
	}
	id, err := strconv.ParseInt(string(raw[1:]), 10, 64)
	if err != nil || id < 0 {
		return 0, &FilterError{"cursor", "cursor inválido"}
	}
	return id, nil
}

func uniq(ids []string) []string {
	seen := make(map[string]bool, len(ids))
	out := ids[:0:0]
	for _, id := range ids {
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
