package files

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSaveNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	date := time.Date(2026, 11, 12, 0, 0, 0, 0, time.UTC)

	f, created, err := s.Save(context.Background(), "RJ", date, []byte("lista"))
	if err != nil || !created {
		t.Fatalf("primeira gravação: created %v, erro %v", created, err)
	}
	if want := "RJ/2026-11-12_Lista_imoveis_RJ_" + f.SHA256[:8] + ".csv"; f.Path != want || f.Bytes != 5 {
		t.Errorf("arquivo = %+v, esperado caminho %s", f, want)
	}
	again, created, err := s.Save(context.Background(), "RJ", date, []byte("lista"))
	if err != nil || created || again.Path != f.Path {
		t.Errorf("mesmo conteúdo: created %v, erro %v", created, err)
	}

	// Conteúdo diferente no mesmo nome (não acontece na prática): erro, nada sobrescrito.
	if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(f.Path)), []byte("outro"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Save(context.Background(), "RJ", date, []byte("lista")); err == nil {
		t.Error("deveria recusar sobrescrever")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f.Path))); string(b) != "outro" {
		t.Error("o arquivo existente foi alterado")
	}
}

func TestCollectorBlockedUntil(t *testing.T) {
	dir := t.TempDir()
	s := New(dir)
	now := time.Date(2026, 11, 12, 7, 0, 0, 0, time.UTC)
	if _, blocked, err := s.CollectorBlockedUntil(context.Background(), now); blocked || err != nil {
		t.Errorf("sem arquivo: blocked %v, erro %v", blocked, err)
	}
	if err := os.WriteFile(filepath.Join(dir, breakerName), []byte(now.Add(time.Hour).Format(time.RFC3339)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, blocked, err := s.CollectorBlockedUntil(context.Background(), now); !blocked || err != nil {
		t.Errorf("suspensão em vigor: blocked %v, erro %v", blocked, err)
	}
	if _, blocked, _ := s.CollectorBlockedUntil(context.Background(), now.Add(2*time.Hour)); blocked {
		t.Error("suspensão vencida ainda bloqueia")
	}
}
