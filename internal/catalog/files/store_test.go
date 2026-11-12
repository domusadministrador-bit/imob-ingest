package files

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestReadStaysInsideDataDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "RJ"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "RJ", "lista.csv"), []byte("conteúdo"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := New(dir)

	got, err := s.Read(context.Background(), "RJ/lista.csv")
	if err != nil || string(got) != "conteúdo" {
		t.Fatalf("Read = %q, %v", got, err)
	}
	for _, bad := range []string{"../fora.csv", "/etc/passwd", "RJ/../../fora.csv"} {
		if _, err := s.Read(context.Background(), bad); err == nil {
			t.Errorf("Read(%q) deveria recusar caminho fora da pasta de dados", bad)
		}
	}
}
