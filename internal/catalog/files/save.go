package files

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"imob/internal/catalog"
)

// breakerName é a suspensão gravada pelo coletor mínimo (cmd/coletor).
const breakerName = "bloqueado-ate.txt"

// Save guarda o arquivo no mesmo formato do coletor:
// <UF>/<AAAA-MM-DD>_Lista_imoveis_<UF>_<hash8>.csv. Nunca sobrescreve: se o arquivo já
// existe com o mesmo conteúdo, devolve created falso; com conteúdo diferente, erro.
func (s *Store) Save(_ context.Context, uf string, listDate time.Time, body []byte) (catalog.SourceFile, bool, error) {
	sum := sha256.Sum256(body)
	sha := hex.EncodeToString(sum[:])
	rel := fmt.Sprintf("%s/%s_Lista_imoveis_%s_%s.csv", uf, listDate.Format(time.DateOnly), uf, sha[:8])
	f := catalog.SourceFile{SHA256: sha, UF: uf, ListDate: listDate, Path: rel, Bytes: int64(len(body))}
	full := filepath.Join(s.dir, filepath.FromSlash(rel))

	existing, err := os.ReadFile(full)
	switch {
	case err == nil && bytes.Equal(existing, body):
		return f, false, nil
	case err == nil:
		return catalog.SourceFile{}, false, fmt.Errorf("já existe %s com outro conteúdo; nada foi sobrescrito", rel)
	case !errors.Is(err, os.ErrNotExist):
		return catalog.SourceFile{}, false, err
	}
	if err := writeFileAtomic(full, body); err != nil {
		return catalog.SourceFile{}, false, err
	}
	return f, true, nil
}

// CollectorBlockedUntil lê bloqueado-ate.txt, gravado pelo coletor mínimo.
func (s *Store) CollectorBlockedUntil(_ context.Context, now time.Time) (time.Time, bool, error) {
	raw, err := os.ReadFile(filepath.Join(s.dir, breakerName))
	if errors.Is(err, os.ErrNotExist) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	until, err := time.Parse(time.RFC3339, strings.TrimSpace(string(raw)))
	if err != nil {
		return time.Time{}, false, fmt.Errorf("%s ilegível: %w", breakerName, err)
	}
	return until, now.Before(until), nil
}

// writeFileAtomic grava num temporário e renomeia: nunca fica arquivo pela metade.
func writeFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
