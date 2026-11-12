package catalog

import (
	"context"
	"fmt"
	"sort"
)

// ImportedFile é o resultado de um arquivo no importador.
type ImportedFile struct {
	File   SourceFile
	Result ApplyResult
}

// Import aplica, em ordem, todos os arquivos guardados na pasta de dados: os dias já
// coletados entram no banco pelo mesmo caminho da coleta ao vivo (ApplyFile), então o
// estado final é o mesmo. É idempotente: arquivo já aplicado é ignorado. Para no
// primeiro erro, porque arquivo guardado já foi validado na coleta.
func (s *Service) Import(ctx context.Context) ([]ImportedFile, error) {
	files, err := s.raw.List(ctx)
	if err != nil {
		return nil, err
	}
	SortForImport(files)

	out := make([]ImportedFile, 0, len(files))
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		if err := s.repo.RegisterSourceFile(ctx, f); err != nil {
			return out, fmt.Errorf("registrar %s: %w", f.Path, err)
		}
		res, err := s.ApplyFile(ctx, f)
		if err != nil {
			return out, err
		}
		out = append(out, ImportedFile{File: f, Result: res})
	}
	return out, nil
}

// SortForImport põe os arquivos na ordem em que foram coletados: data da lista, hora da
// coleta e, por último, o caminho. Numa data repetida, vale o arquivo coletado primeiro,
// como na coleta ao vivo.
func SortForImport(files []SourceFile) {
	sort.SliceStable(files, func(i, j int) bool {
		a, b := files[i], files[j]
		if !a.ListDate.Equal(b.ListDate) {
			return a.ListDate.Before(b.ListDate)
		}
		if !a.CollectedAt.Equal(b.CollectedAt) {
			return a.CollectedAt.Before(b.CollectedAt)
		}
		return a.Path < b.Path
	})
}
