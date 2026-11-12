package catalog

import (
	"context"
	"slices"
	"time"
)

// UFStatus é a linha de uma UF no admin.
type UFStatus struct {
	UF        string
	LastRunAt *time.Time
	LastRun   string // situação da última tentativa; vazio se nunca houve
	LastError string
	ListDate  *time.Time // data da lista do último arquivo aplicado
	Rows      int
	Truncated bool // o último arquivo aplicado tinha menos da metade do anterior
	Active    int
	Missing   int
}

// ModeCount é uma contagem por modalidade.
type ModeCount struct {
	Mode     string
	Listings int
}

// ListingCount são os imóveis ativos e ausentes de uma UF.
type ListingCount struct {
	Active, Missing int
}

// Overview é o que o admin mostra.
type Overview struct {
	UFs          []UFStatus
	Modes        []ModeCount // imóveis ativos por modalidade
	UnknownModes []ModeCount // textos de modalidade que o leitor não conhece
}

// OverviewReader lê do banco o que o admin precisa.
type OverviewReader interface {
	LastRuns(ctx context.Context) (map[string]Run, error)
	// LastAppliedFiles devolve, por UF, até os dois últimos arquivos aplicados, do mais novo
	// para o mais antigo.
	LastAppliedFiles(ctx context.Context) (map[string][]AppliedFile, error)
	ListingCounts(ctx context.Context) (map[string]ListingCount, error)
	SaleModeCounts(ctx context.Context) ([]ModeCount, error)
	UnknownSaleModes(ctx context.Context) ([]ModeCount, error)
}

// Admin é o caso de uso da página de administração.
type Admin struct {
	r   OverviewReader
	ufs []string
}

// NewAdmin monta o caso de uso. ufs é a lista completa, na ordem de coleta.
func NewAdmin(r OverviewReader, ufs []string) *Admin {
	return &Admin{r: r, ufs: ufs}
}

// ValidUF informa se a sigla é uma das UFs coletadas.
func (a *Admin) ValidUF(uf string) bool { return slices.Contains(a.ufs, uf) }

// Overview monta o resumo de todas as UFs.
func (a *Admin) Overview(ctx context.Context) (Overview, error) {
	runs, err := a.r.LastRuns(ctx)
	if err != nil {
		return Overview{}, err
	}
	files, err := a.r.LastAppliedFiles(ctx)
	if err != nil {
		return Overview{}, err
	}
	counts, err := a.r.ListingCounts(ctx)
	if err != nil {
		return Overview{}, err
	}
	var ov Overview
	for _, uf := range a.ufs {
		st := UFStatus{UF: uf, Active: counts[uf].Active, Missing: counts[uf].Missing}
		if r, ok := runs[uf]; ok {
			at := r.StartedAt
			st.LastRunAt, st.LastRun, st.LastError = &at, r.Status, r.Error
		}
		if f := files[uf]; len(f) > 0 {
			date := f[0].ListDate
			st.ListDate, st.Rows = &date, f[0].Rows
			st.Truncated = len(f) > 1 && IsTruncated(f[0].Rows, f[1].Rows)
		}
		ov.UFs = append(ov.UFs, st)
	}
	if ov.Modes, err = a.r.SaleModeCounts(ctx); err != nil {
		return Overview{}, err
	}
	if ov.UnknownModes, err = a.r.UnknownSaleModes(ctx); err != nil {
		return Overview{}, err
	}
	return ov, nil
}
