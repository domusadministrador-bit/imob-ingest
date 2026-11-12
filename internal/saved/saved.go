// Package saved são os imóveis salvos de uma organização (docs/06-etapas-mvp.md, Etapa 4,
// tarefa 5; primeira parte: salvar, remover e listar).
//
// Toda operação recebe um Scope: não existe consulta a imóveis salvos sem organização
// (docs/03-arquitetura.md, seção 5.6).
package saved

import (
	"context"
	"errors"
	"time"
)

var (
	// ErrNotFound: o imóvel não está salvo nesta organização.
	ErrNotFound = errors.New("imóvel não está salvo")
	// ErrListingNotFound: o imóvel não existe (ou está oculto).
	ErrListingNotFound = errors.New("imóvel não encontrado")
)

// Scope é a organização ativa e quem age nela. Só o adaptador HTTP monta um, a partir da
// sessão.
type Scope struct {
	OrgID  string
	UserID string
}

// Situação do imóvel na lista da Caixa.
const (
	ListingActive  = "active"  // na lista mais recente
	ListingMissing = "missing" // faltou na lista mais recente
	ListingRemoved = "removed" // saiu da lista
)

// Item é um imóvel salvo, com os dados atuais do anúncio.
type Item struct {
	ListingID        string
	SavedAt          time.Time
	CaixaID          string
	UF, City         string
	CityName         string // nome do IBGE, vazio quando não casa
	District         string
	CityLabel        string // nomes prontos para a tela
	DistrictLabel    string
	PriceCents       int64
	AppraisalCents   int64
	DiscountBP       int32
	PropertyType     string
	SaleMode         string
	AcceptsFinancing bool
	AreaDM2          *int64
	Bedrooms         *int32
	ListingStatus    string     // active, missing ou removed
	MissingSince     *time.Time // primeira lista em que faltou
	RemovedOn        *time.Time // data em que saiu da lista
	SourceURL        string
	Lat, Lon         *float64
	Precision        string
}

// Repository guarda os imóveis salvos. Toda função recebe o escopo.
type Repository interface {
	List(ctx context.Context, s Scope) ([]Item, error)
	// Save salva (repetir não duplica); ErrListingNotFound se o imóvel não existe.
	Save(ctx context.Context, s Scope, listingID string) error
	// Remove tira dos salvos; ErrNotFound se não estava salvo nesta organização.
	Remove(ctx context.Context, s Scope, listingID string) error
}

// Service é o caso de uso.
type Service struct{ repo Repository }

// NewService monta o caso de uso.
func NewService(repo Repository) *Service { return &Service{repo: repo} }

// List devolve os salvos da organização, do mais recente para o mais antigo.
func (s *Service) List(ctx context.Context, scope Scope) ([]Item, error) {
	if err := scope.check(); err != nil {
		return nil, err
	}
	items, err := s.repo.List(ctx, scope)
	for i := range items {
		items[i].CityLabel = DisplayCity(items[i].City, items[i].CityName)
		items[i].DistrictLabel = TitleCase(items[i].District)
	}
	return items, err
}

// Save salva um imóvel na organização.
func (s *Service) Save(ctx context.Context, scope Scope, listingID string) error {
	if err := scope.check(); err != nil {
		return err
	}
	return s.repo.Save(ctx, scope, listingID)
}

// Remove tira um imóvel dos salvos da organização.
func (s *Service) Remove(ctx context.Context, scope Scope, listingID string) error {
	if err := scope.check(); err != nil {
		return err
	}
	return s.repo.Remove(ctx, scope, listingID)
}

// ErrNoScope: chamada sem organização ou sem usuário. Erro de programação, nunca do usuário.
var ErrNoScope = errors.New("operação de organização sem escopo")

func (s Scope) check() error {
	if s.OrgID == "" || s.UserID == "" {
		return ErrNoScope
	}
	return nil
}
