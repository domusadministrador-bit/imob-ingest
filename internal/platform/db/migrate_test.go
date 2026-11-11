package db_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"imob/db/migrations"
	"imob/internal/platform/db"
	"imob/internal/platform/db/dbtest"
	applog "imob/internal/platform/log"
)

var initTables = []string{"collection_runs", "source_files", "probe_requests"}

// Ida, volta e ida de novo da migração inicial, num banco vazio.
func TestMigrationsUpDownUp(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.NewEmpty(t)
	migrator, err := db.NewMigrator(pool, migrations.FS, applog.Discard())
	if err != nil {
		t.Fatal(err)
	}
	defer migrator.Close()

	if n, err := migrator.Up(ctx); err != nil || n == 0 {
		t.Fatalf("up: %d migrações, erro %v", n, err)
	}
	assertInitSchema(t, pool, true)

	status, err := migrator.Status(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range status {
		if !s.Applied {
			t.Errorf("migração %d (%s) não aplicada", s.Version, s.Name)
		}
	}

	if err := migrator.Reset(ctx); err != nil {
		t.Fatalf("down: %v", err)
	}
	assertInitSchema(t, pool, false)

	if _, err := migrator.Up(ctx); err != nil {
		t.Fatalf("up depois do down: %v", err)
	}
	assertInitSchema(t, pool, true)

	if n, err := migrator.Up(ctx); err != nil || n != 0 {
		t.Errorf("segundo up: %d migrações, erro %v; esperado nada a fazer", n, err)
	}
}

func TestExtensionsAndUnaccent(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)

	for _, ext := range []string{"postgis", "pg_trgm", "unaccent"} {
		var ok bool
		if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_extension WHERE extname = $1)`, ext).Scan(&ok); err != nil || !ok {
			t.Errorf("extensão %s ausente (erro %v)", ext, err)
		}
	}

	var got string
	if err := pool.QueryRow(ctx, `SELECT immutable_unaccent('São José do Rio Preto - CONCEIÇÃO')`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if want := "Sao Jose do Rio Preto - CONCEICAO"; got != want {
		t.Errorf("immutable_unaccent = %q, esperado %q", got, want)
	}

	var volatility string
	if err := pool.QueryRow(ctx, `SELECT provolatile FROM pg_proc WHERE proname = 'immutable_unaccent'`).Scan(&volatility); err != nil {
		t.Fatal(err)
	}
	if volatility != "i" {
		t.Errorf("immutable_unaccent tem volatilidade %q, esperado i (imutável)", volatility)
	}

	// O motivo de existir: poder ser usada em índice de trigramas sobre texto sem acento.
	if _, err := pool.Exec(ctx, `
		CREATE TEMP TABLE places (name text);
		CREATE INDEX ON places USING gin (lower(immutable_unaccent(name)) gin_trgm_ops);
	`); err != nil {
		t.Errorf("índice com immutable_unaccent recusado: %v", err)
	}
}

func TestProbeRequestsRejectsBlockedAndValid(t *testing.T) {
	pool := dbtest.New(t)
	_, err := pool.Exec(context.Background(), `
		INSERT INTO probe_requests (requested_at, uf, url, blocked, valid, latency_ms)
		VALUES (now(), 'RJ', 'http://x', true, true, 10)`)
	if err == nil {
		t.Error("uma tentativa não pode ser bloqueada e válida ao mesmo tempo")
	}
}

func assertInitSchema(t *testing.T, pool *pgxpool.Pool, present bool) {
	t.Helper()
	ctx := context.Background()
	for _, table := range initTables {
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, table).Scan(&exists); err != nil {
			t.Fatal(err)
		}
		if exists != present {
			t.Errorf("tabela %s: existe = %v, esperado %v", table, exists, present)
		}
	}
	var fn bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_proc WHERE proname = 'immutable_unaccent')`).Scan(&fn); err != nil {
		t.Fatal(err)
	}
	if fn != present {
		t.Errorf("função immutable_unaccent: existe = %v, esperado %v", fn, present)
	}
}
