// Package files guarda e lê os arquivos brutos da lista em dados/bruto/.
//
// Nunca apaga nem sobrescreve um arquivo (AGENTS.md, seção 2, regra 4).
package files

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Store é a pasta de dados brutos.
type Store struct {
	dir string
}

// New abre a pasta de dados brutos (DATA_DIR).
func New(dir string) *Store {
	return &Store{dir: dir}
}

// Read devolve o conteúdo de um arquivo pelo caminho relativo à pasta de dados.
func (s *Store) Read(_ context.Context, path string) ([]byte, error) {
	full, err := s.resolve(path)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(full)
}

// resolve recusa caminho absoluto ou que saia da pasta de dados.
func (s *Store) resolve(path string) (string, error) {
	clean := filepath.Clean(filepath.FromSlash(path))
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("caminho fora da pasta de dados: %q", path)
	}
	return filepath.Join(s.dir, clean), nil
}
