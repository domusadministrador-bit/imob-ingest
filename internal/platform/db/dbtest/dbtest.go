// Package dbtest sobe um Postgres com PostGIS num contêiner para os testes de integração.
//
// Um contêiner por pacote de teste, criado na primeira chamada e removido pelo
// testcontainers no fim. Cada teste recebe um banco próprio. Com `go test -short`, os
// testes que usam este pacote são pulados.
package dbtest

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"imob/internal/platform/db"
)

// Image é a mesma imagem do docker compose.
const Image = "postgis/postgis:18-3.7"

var (
	startOnce sync.Once
	adminURL  string // banco "imob" do contêiner, usado para criar os bancos de teste
	startErr  error
	seq       atomic.Int64
)

// New devolve um banco novo, com todas as migrações aplicadas, exclusivo do teste.
func New(t testing.TB) *pgxpool.Pool {
	t.Helper()
	pool := NewEmpty(t)
	if err := Migrator(t, pool).Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("migrar o banco de teste: %v", err)
	}
	return pool
}

// NewEmpty devolve um banco novo, sem migrações.
func NewEmpty(t testing.TB) *pgxpool.Pool {
	t.Helper()
	if testing.Short() {
		t.Skip("teste de integração: precisa de Docker (rode sem -short)")
	}
	startOnce.Do(start)
	if startErr != nil {
		t.Fatalf("não foi possível subir o Postgres de teste: %v", startErr)
	}

	ctx := context.Background()
	name := fmt.Sprintf("t_%d", seq.Add(1))
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("criar o banco de teste: %v", err)
	}

	pool, err := db.Open(ctx, withDatabase(adminURL, name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// Migrator devolve o golang-migrate apontado para o banco do pool, para os testes que
// sobem e descem migrações.
func Migrator(t testing.TB, pool *pgxpool.Pool) *migrate.Migrate {
	t.Helper()
	m, err := migrate.New("file://"+MigrationsDir(), URL(pool))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.Close() })
	return m
}

// URL devolve o endereço de conexão do banco do pool.
func URL(pool *pgxpool.Pool) string {
	return pool.Config().ConnString()
}

// MigrationsDir é o caminho absoluto de db/migration.
func MigrationsDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "..", "db", "migration")
}

func start() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	container, err := postgres.Run(ctx, Image,
		postgres.WithDatabase("imob"),
		postgres.WithUsername("imob"),
		postgres.WithPassword("imob"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		startErr = err
		return
	}
	adminURL, startErr = container.ConnectionString(ctx, "sslmode=disable")
}

func withDatabase(rawURL, name string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		panic(err) // a URL vem do testcontainers; se não for válida, nada funciona
	}
	u.Path = "/" + name
	return u.String()
}
