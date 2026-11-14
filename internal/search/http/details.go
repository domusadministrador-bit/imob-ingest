package searchhttp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"imob/internal/platform/httpx"
	"imob/internal/search"
)

// detailer é o que as rotas do app precisam do caso de uso.
type detailer interface {
	Get(ctx context.Context, id string) (search.Detail, error)
	GetMany(ctx context.Context, ids []string) ([]search.Detail, error)
	History(ctx context.Context, id string) (search.History, error)
	Events(ctx context.Context, cursor string, limit int) (search.EventPage, error)
}

// DetailsHandler registra as rotas de detalhe, lote, histórico e feed de mudanças.
type DetailsHandler struct {
	svc detailer
}

// NewDetails monta o adaptador.
func NewDetails(svc detailer) *DetailsHandler { return &DetailsHandler{svc: svc} }

// ListingDetail é o imóvel completo, em qualquer situação na lista.
type ListingDetail struct {
	Listing
	Address        string   `json:"address" doc:"Endereço como vem na lista"`
	Description    string   `json:"description"`
	SaleModeText   string   `json:"sale_mode_text" doc:"Modalidade como vem na lista"`
	Status         string   `json:"status" enum:"active,missing,removed" doc:"active: na lista mais recente; missing: faltou na lista mais recente; removed: saiu da lista"`
	LastSeenOn     string   `json:"last_seen_on" format:"date" doc:"Última lista em que apareceu"`
	MissingSince   *string  `json:"missing_since,omitempty" format:"date" doc:"Primeira lista em que faltou"`
	RemovedOn      *string  `json:"removed_on,omitempty" format:"date" doc:"Data em que saiu da lista"`
	AreaTotalM2    *float64 `json:"area_total_m2,omitempty"`
	AreaPrivateM2  *float64 `json:"area_private_m2,omitempty"`
	AreaLandM2     *float64 `json:"area_land_m2,omitempty"`
	MatchedAddress string   `json:"matched_address,omitempty" doc:"Endereço encontrado no cadastro de endereços do IBGE"`
	CensusSector   string   `json:"census_sector,omitempty" doc:"Setor censitário do IBGE"`
	AddressCount   *int32   `json:"address_count,omitempty" doc:"Endereços no mesmo ponto, segundo o cadastro do IBGE"`
}

// HistoryEntry é o preço, o desconto e a modalidade numa data de lista.
type HistoryEntry struct {
	ListDate   string `json:"list_date" format:"date"`
	PriceCents int64  `json:"price_cents"`
	DiscountBP int32  `json:"discount_bp"`
	SaleMode   string `json:"sale_mode" enum:"direct_online,online,sfi_auction,open_bid,other"`
}

// ListingEvent é uma mudança no imóvel entre duas listas da Caixa.
type ListingEvent struct {
	ListingID       string         `json:"listing_id"`
	Kind            string         `json:"kind" enum:"new,price_down,price_up,mode_changed,missing,removed,returned" doc:"new: entrou na lista; missing: faltou numa lista; removed: saiu da lista; returned: voltou"`
	ListDate        string         `json:"list_date" format:"date" doc:"Data da lista em que a mudança apareceu"`
	Detail          map[string]any `json:"detail" doc:"Valores da mudança: from e to (preço em centavos ou modalidade), previous_status, missing_since"`
	FromInitialLoad bool           `json:"from_initial_load" doc:"O imóvel já estava na lista na primeira coleta da UF"`
	RecordedAt      *time.Time     `json:"recorded_at,omitempty" doc:"Quando o evento foi gravado (só no feed)"`
}

type idPath struct {
	ID string `path:"id" doc:"ID do imóvel (campo id de GET /listings)"`
}

type detailOutput struct{ Body ListingDetail }

type batchInput struct {
	IDs string `query:"ids" required:"true" doc:"IDs separados por vírgula, até 100"`
}

type batchOutput struct {
	Body struct {
		Items []ListingDetail `json:"items" doc:"Os encontrados, na ordem pedida; IDs desconhecidos ficam de fora"`
	}
}

type historyOutput struct {
	Body struct {
		History []HistoryEntry `json:"history" doc:"Uma linha na primeira aparição e a cada mudança de preço, desconto ou modalidade"`
		Events  []ListingEvent `json:"events"`
	}
}

type eventsInput struct {
	Cursor string `query:"cursor" doc:"next_cursor da resposta anterior; vazio começa do início"`
	Limit  int    `query:"limit" minimum:"1" maximum:"1000" default:"500"`
}

type eventsOutput struct {
	Body struct {
		Events     []ListingEvent `json:"events"`
		NextCursor string         `json:"next_cursor" doc:"Guarde e mande na próxima consulta. Igual ao recebido quando não houve mudança nova"`
		HasMore    bool           `json:"has_more" doc:"Há mais eventos: consulte de novo já"`
	}
}

// Register registra as rotas no grupo da API.
func (h *DetailsHandler) Register(api huma.API) {
	tags := []string{"imóveis"}
	// O lote vem antes de {id}: roteadores que casam na ordem de registro não confundem "batch" com um ID.
	huma.Register(api, huma.Operation{OperationID: "get-listings-batch", Method: http.MethodGet, Path: "/listings/batch",
		Summary: "Vários imóveis por ID, em qualquer situação na lista", Tags: tags,
		Security: httpx.TokenSecurity, Errors: []int{http.StatusUnprocessableEntity}}, h.batch)
	huma.Register(api, huma.Operation{OperationID: "get-listing", Method: http.MethodGet, Path: "/listings/{id}",
		Summary: "Um imóvel, em qualquer situação na lista (ativo, ausente ou fora)", Tags: tags,
		Security: httpx.TokenSecurity, Errors: []int{http.StatusNotFound}}, h.get)
	huma.Register(api, huma.Operation{OperationID: "get-listing-history", Method: http.MethodGet, Path: "/listings/{id}/history",
		Summary: "Histórico de preço e mudanças de um imóvel", Tags: tags,
		Security: httpx.TokenSecurity, Errors: []int{http.StatusNotFound}}, h.history)
	huma.Register(api, huma.Operation{OperationID: "list-events", Method: http.MethodGet, Path: "/events",
		Summary:     "Feed de mudanças, na ordem em que foram gravadas",
		Description: "Para o app avisar os usuários. Guarde next_cursor e consulte de novo de tempos em tempos. Um evento entra no feed um minuto depois de gravado. A carga inicial de cada UF não gera eventos.",
		Tags:        tags, Security: httpx.TokenSecurity, Errors: []int{http.StatusUnprocessableEntity}}, h.events)
}

func (h *DetailsHandler) get(ctx context.Context, in *idPath) (*detailOutput, error) {
	d, err := h.svc.Get(ctx, in.ID)
	if err != nil {
		return nil, detailError(err)
	}
	return &detailOutput{Body: toDetail(d)}, nil
}

func (h *DetailsHandler) batch(ctx context.Context, in *batchInput) (*batchOutput, error) {
	items, err := h.svc.GetMany(ctx, splitList(in.IDs))
	if err != nil {
		return nil, detailError(err)
	}
	out := &batchOutput{}
	out.Body.Items = make([]ListingDetail, len(items))
	for i, d := range items {
		out.Body.Items[i] = toDetail(d)
	}
	return out, nil
}

func (h *DetailsHandler) history(ctx context.Context, in *idPath) (*historyOutput, error) {
	hist, err := h.svc.History(ctx, in.ID)
	if err != nil {
		return nil, detailError(err)
	}
	out := &historyOutput{}
	out.Body.History = make([]HistoryEntry, len(hist.Entries))
	for i, e := range hist.Entries {
		out.Body.History[i] = HistoryEntry{ListDate: e.ListDate.Format(time.DateOnly), PriceCents: e.PriceCents,
			DiscountBP: e.DiscountBP, SaleMode: e.SaleMode}
	}
	out.Body.Events = make([]ListingEvent, len(hist.Events))
	for i, e := range hist.Events {
		out.Body.Events[i] = toEvent(e, false)
	}
	return out, nil
}

func (h *DetailsHandler) events(ctx context.Context, in *eventsInput) (*eventsOutput, error) {
	page, err := h.svc.Events(ctx, in.Cursor, in.Limit)
	if err != nil {
		return nil, detailError(err)
	}
	out := &eventsOutput{}
	out.Body.Events = make([]ListingEvent, len(page.Events))
	for i, e := range page.Events {
		out.Body.Events[i] = toEvent(e, true)
	}
	out.Body.NextCursor, out.Body.HasMore = page.NextCursor, page.HasMore
	return out, nil
}

func toDetail(d search.Detail) ListingDetail {
	out := ListingDetail{Listing: toListing(d.Summary), Address: d.Address, Description: d.Description,
		SaleModeText: d.SaleModeText, Status: d.Status, LastSeenOn: d.LastSeenOn.Format(time.DateOnly),
		MissingSince: date(d.MissingSince), RemovedOn: date(d.RemovedOn), AreaTotalM2: m2(d.AreaTotalDM2),
		AreaPrivateM2: m2(d.AreaPrivateDM2), AreaLandM2: m2(d.AreaLandDM2), MatchedAddress: d.MatchedAddress,
		CensusSector: d.CensusSector, AddressCount: d.AddressCount}
	return out
}

func toEvent(e search.Event, withTime bool) ListingEvent {
	out := ListingEvent{ListingID: e.ListingID, Kind: e.Kind, ListDate: e.ListDate.Format(time.DateOnly),
		FromInitialLoad: e.FromInitialLoad, Detail: map[string]any{}}
	if len(e.Detail) > 0 {
		_ = json.Unmarshal(e.Detail, &out.Detail) // gravado pelo próprio worker; inválido vira vazio
	}
	if withTime {
		t := e.RecordedAt
		out.RecordedAt = &t
	}
	return out
}

func m2(dm2 *int64) *float64 {
	if dm2 == nil {
		return nil
	}
	v := float64(*dm2) / 100
	return &v
}

func detailError(err error) error {
	if errors.Is(err, search.ErrNotFound) {
		return huma.Error404NotFound("Imóvel não encontrado.")
	}
	return toHTTPError(err)
}
