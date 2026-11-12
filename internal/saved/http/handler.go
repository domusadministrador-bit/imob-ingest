// Package savedhttp expõe os imóveis salvos da organização ativa: GET /saved,
// PUT /saved/{listing_id} e DELETE /saved/{listing_id}. Exigem login.
package savedhttp

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"imob/internal/saved"
)

type service interface {
	List(ctx context.Context, s saved.Scope) ([]saved.Item, error)
	Save(ctx context.Context, s saved.Scope, listingID string) error
	Remove(ctx context.Context, s saved.Scope, listingID string) error
}

// scopes devolve a organização ativa da sessão, já conferindo que o usuário ainda é membro.
type scopes interface {
	Current(ctx context.Context) (saved.Scope, bool, error)
}

// OrgScoped marca no OpenAPI as rotas de organização; o teste de isolamento exige um caso
// para cada uma (docs/03-arquitetura.md, seção 5.6).
const OrgScoped = "x-org-scoped"

// Handler registra as rotas.
type Handler struct {
	svc    service
	scopes scopes
	log    *slog.Logger
}

// New monta o adaptador.
func New(svc service, s scopes, log *slog.Logger) *Handler {
	return &Handler{svc: svc, scopes: s, log: log}
}

// SavedLocation é onde o imóvel está, com a precisão.
type SavedLocation struct {
	Lat       float64 `json:"lat"`
	Lon       float64 `json:"lon"`
	Precision string  `json:"precision" enum:"number,number_approx,street,district,city"`
}

// SavedListing é um imóvel salvo, com os dados atuais do anúncio.
type SavedListing struct {
	ListingID        string         `json:"listing_id"`
	SavedAt          time.Time      `json:"saved_at"`
	CaixaID          string         `json:"caixa_id"`
	UF               string         `json:"uf"`
	City             string         `json:"city"`
	District         string         `json:"district"`
	PriceCents       int64          `json:"price_cents"`
	AppraisalCents   int64          `json:"appraisal_cents"`
	DiscountBP       int32          `json:"discount_bp" doc:"Desconto em centésimos de ponto percentual"`
	PropertyType     string         `json:"property_type" enum:"house,apartment,land,commercial,other"`
	SaleMode         string         `json:"sale_mode" enum:"direct_online,online,sfi_auction,open_bid,other"`
	AcceptsFinancing bool           `json:"accepts_financing"`
	AreaM2           *float64       `json:"area_m2,omitempty"`
	Bedrooms         *int32         `json:"bedrooms,omitempty"`
	ListingStatus    string         `json:"listing_status" enum:"active,missing,removed" doc:"active: na lista mais recente; missing: faltou na lista mais recente; removed: saiu da lista"`
	MissingSince     string         `json:"missing_since,omitempty" doc:"Data da lista em que faltou pela primeira vez (AAAA-MM-DD)"`
	RemovedOn        string         `json:"removed_on,omitempty" doc:"Data em que saiu da lista (AAAA-MM-DD)"`
	SourceURL        string         `json:"source_url"`
	Location         *SavedLocation `json:"location,omitempty"`
}

type listOutput struct {
	Body struct {
		Items []SavedListing `json:"items"`
	}
}

type listingPath struct {
	ListingID string `path:"listing_id" doc:"ID do imóvel (campo id de GET /listings)"`
}

// Register registra as rotas no grupo /api/v1.
func (h *Handler) Register(api huma.API) {
	tags := []string{"Salvos"}
	ext := map[string]any{OrgScoped: true}
	huma.Register(api, huma.Operation{
		OperationID: "list-saved", Method: http.MethodGet, Path: "/saved", Tags: tags, Extensions: ext,
		Summary: "Imóveis salvos", Description: "Imóveis salvos da organização ativa, do mais recente para o mais antigo.",
		Errors: []int{http.StatusUnauthorized},
	}, h.list)
	huma.Register(api, huma.Operation{
		OperationID: "save-listing", Method: http.MethodPut, Path: "/saved/{listing_id}", Tags: tags, Extensions: ext,
		Summary: "Salvar imóvel", Description: "Salva o imóvel na organização ativa. Repetir não duplica.",
		DefaultStatus: http.StatusNoContent, Errors: []int{http.StatusUnauthorized, http.StatusNotFound},
	}, h.save)
	huma.Register(api, huma.Operation{
		OperationID: "unsave-listing", Method: http.MethodDelete, Path: "/saved/{listing_id}", Tags: tags, Extensions: ext,
		Summary: "Remover dos salvos", DefaultStatus: http.StatusNoContent,
		Errors: []int{http.StatusUnauthorized, http.StatusNotFound},
	}, h.remove)
}

func (h *Handler) scope(ctx context.Context) (saved.Scope, error) {
	s, ok, err := h.scopes.Current(ctx)
	if err != nil {
		h.log.Error("falha ao ler a sessão", "erro", err)
		return s, huma.Error500InternalServerError("Não foi possível ler a sessão agora.")
	}
	if !ok {
		return s, huma.Error401Unauthorized("Entre para ver e salvar imóveis.")
	}
	return s, nil
}

func (h *Handler) list(ctx context.Context, _ *struct{}) (*listOutput, error) {
	s, err := h.scope(ctx)
	if err != nil {
		return nil, err
	}
	items, err := h.svc.List(ctx, s)
	if err != nil {
		return nil, h.fail(err)
	}
	out := &listOutput{}
	out.Body.Items = make([]SavedListing, len(items))
	for i, it := range items {
		out.Body.Items[i] = toAPI(it)
	}
	return out, nil
}

func (h *Handler) save(ctx context.Context, in *listingPath) (*struct{}, error) {
	s, err := h.scope(ctx)
	if err != nil {
		return nil, err
	}
	return nil, h.fail(h.svc.Save(ctx, s, in.ListingID))
}

func (h *Handler) remove(ctx context.Context, in *listingPath) (*struct{}, error) {
	s, err := h.scope(ctx)
	if err != nil {
		return nil, err
	}
	return nil, h.fail(h.svc.Remove(ctx, s, in.ListingID))
}

func (h *Handler) fail(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, saved.ErrNotFound):
		return huma.Error404NotFound("Este imóvel não está nos seus salvos.")
	case errors.Is(err, saved.ErrListingNotFound):
		return huma.Error404NotFound("Imóvel não encontrado.")
	}
	h.log.Error("falha nos imóveis salvos", "erro", err)
	return huma.Error500InternalServerError("Não foi possível atualizar os salvos agora.")
}

func toAPI(it saved.Item) SavedListing {
	out := SavedListing{
		ListingID: it.ListingID, SavedAt: it.SavedAt, CaixaID: it.CaixaID, UF: it.UF, City: it.CityLabel,
		District: it.DistrictLabel, PriceCents: it.PriceCents, AppraisalCents: it.AppraisalCents, DiscountBP: it.DiscountBP,
		PropertyType: it.PropertyType, SaleMode: it.SaleMode, AcceptsFinancing: it.AcceptsFinancing, Bedrooms: it.Bedrooms,
		ListingStatus: it.ListingStatus, SourceURL: it.SourceURL,
		MissingSince: date(it.MissingSince), RemovedOn: date(it.RemovedOn),
	}
	if it.AreaDM2 != nil {
		m2 := float64(*it.AreaDM2) / 100
		out.AreaM2 = &m2
	}
	if it.Lat != nil && it.Lon != nil && it.Precision != "" && it.Precision != "none" {
		out.Location = &SavedLocation{Lat: *it.Lat, Lon: *it.Lon, Precision: it.Precision}
	}
	return out
}

func date(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.DateOnly)
}
