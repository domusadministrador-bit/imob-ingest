package files

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"imob/internal/catalog"
)

// manifestName é o registro de coletas do coletor (cmd/coletor).
const manifestName = "coletas.jsonl"

// Formato do nome gravado pelo coletor: <UF>/<AAAA-MM-DD>_Lista_imoveis_<UF>_<hash8>.csv
var reListFile = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})_Lista_imoveis_([A-Z]{2})_[0-9a-f]{8}\.csv$`)

// List devolve os arquivos da lista guardados na pasta. A hora da coleta vem de
// coletas.jsonl quando o arquivo está lá; senão, da data de modificação do arquivo.
func (s *Store) List(_ context.Context) ([]catalog.SourceFile, error) {
	collected, err := s.manifestTimes()
	if err != nil {
		return nil, err
	}
	dirs, err := os.ReadDir(s.dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var out []catalog.SourceFile
	for _, d := range dirs {
		if !d.IsDir() || len(d.Name()) != 2 {
			continue
		}
		entries, err := os.ReadDir(filepath.Join(s.dir, d.Name()))
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			m := reListFile.FindStringSubmatch(e.Name())
			if e.IsDir() || m == nil || m[2] != d.Name() {
				continue
			}
			rel := d.Name() + "/" + e.Name()
			f, err := s.describe(rel, m[2], m[1], collected)
			if err != nil {
				return nil, err
			}
			out = append(out, f)
		}
	}
	return out, nil
}

func (s *Store) describe(rel, uf, date string, collected map[string]time.Time) (catalog.SourceFile, error) {
	full := filepath.Join(s.dir, filepath.FromSlash(rel))
	body, err := os.ReadFile(full)
	if err != nil {
		return catalog.SourceFile{}, err
	}
	listDate, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return catalog.SourceFile{}, err
	}
	at, ok := collected[rel]
	if !ok {
		info, err := os.Stat(full)
		if err != nil {
			return catalog.SourceFile{}, err
		}
		at = info.ModTime().UTC()
	}
	sum := sha256.Sum256(body)
	return catalog.SourceFile{SHA256: hex.EncodeToString(sum[:]), UF: uf, ListDate: listDate, Path: rel,
		Bytes: int64(len(body)), CollectedAt: at}, nil
}

// manifestTimes lê coletas.jsonl: caminho do arquivo → hora em que foi gravado.
func (s *Store) manifestTimes() (map[string]time.Time, error) {
	times := map[string]time.Time{}
	f, err := os.Open(filepath.Join(s.dir, manifestName))
	if errors.Is(err, os.ErrNotExist) {
		return times, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		var rec struct {
			At     time.Time `json:"at"`
			Status string    `json:"status"`
			File   string    `json:"file"`
		}
		if json.Unmarshal(scanner.Bytes(), &rec) != nil || rec.Status != "ok" || rec.File == "" {
			continue
		}
		times[filepath.ToSlash(rec.File)] = rec.At.UTC()
	}
	return times, scanner.Err()
}
