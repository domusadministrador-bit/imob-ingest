package catalog

import (
	"context"
	"fmt"
	"time"
)

// SourceFile é um arquivo bruto aceito, registrado em source_files.
type SourceFile struct {
	SHA256      string
	UF          string
	ListDate    time.Time
	Path        string // relativo à pasta de dados
	Bytes       int64
	CollectedAt time.Time
}

// ApplyResult resume a aplicação de um arquivo.
type ApplyResult struct {
	Applied   bool
	Skipped   string // motivo, quando não foi aplicado
	Initial   bool
	Truncated bool
	New       int
	Changed   int
	Events    int
	Rows      int
}

// Service reúne os casos de uso do catálogo.
type Service struct {
	raw  RawStore
	repo Repository
}

// NewService monta os casos de uso com as portas.
func NewService(raw RawStore, repo Repository) *Service {
	return &Service{raw: raw, repo: repo}
}

// ApplyFile aplica um arquivo bruto ao catálogo da UF dele. Só aplica arquivo com data de
// lista maior que a do último aplicado: arquivo repetido, da mesma data ou mais antigo é
// ignorado, então reaplicar nunca duplica nada.
func (s *Service) ApplyFile(ctx context.Context, f SourceFile) (ApplyResult, error) {
	body, err := s.raw.Read(ctx, f.Path)
	if err != nil {
		return ApplyResult{}, fmt.Errorf("ler %s: %w", f.Path, err)
	}
	list, err := ParseList(body)
	if err != nil {
		return ApplyResult{}, fmt.Errorf("%s: %w", f.Path, err)
	}

	var result ApplyResult
	err = s.repo.WithUF(ctx, f.UF, func(tx UFTx) error {
		last, found, err := tx.LastApplied(ctx)
		if err != nil {
			return err
		}
		if found && !list.GeneratedOn.After(last.ListDate) {
			result.Skipped = fmt.Sprintf("lista de %s não é mais nova que a última aplicada (%s)",
				list.GeneratedOn.Format(time.DateOnly), last.ListDate.Format(time.DateOnly))
			return nil
		}

		inUF, err := tx.ListingsInUF(ctx)
		if err != nil {
			return err
		}
		elsewhere, err := tx.ListingsByCaixaID(ctx, unknownIDs(list.Items, inUF))
		if err != nil {
			return err
		}
		cities, err := tx.Cities(ctx)
		if err != nil {
			return err
		}

		file := FileInfo{UF: f.UF, ListDate: list.GeneratedOn, Initial: !found, PrevRows: last.Rows}
		ch := Compare(file, list.Items, inUF, elsewhere, NewCityIndex(cities))
		if err := tx.Save(ctx, file, ch); err != nil {
			return err
		}
		if err := tx.MarkApplied(ctx, f.SHA256, len(list.Items)); err != nil {
			return err
		}
		result = ApplyResult{Applied: true, Initial: file.Initial, Truncated: ch.Truncated,
			New: len(ch.New), Changed: len(ch.Changed), Events: len(ch.Events), Rows: len(list.Items)}
		return nil
	})
	return result, err
}

// unknownIDs devolve os números do arquivo que não estão entre os imóveis da UF.
func unknownIDs(items []Item, inUF []Listing) []string {
	have := make(map[string]bool, len(inUF))
	for _, l := range inUF {
		have[l.CaixaID] = true
	}
	var ids []string
	for _, it := range items {
		if !have[it.CaixaID] {
			ids = append(ids, it.CaixaID)
		}
	}
	return ids
}
