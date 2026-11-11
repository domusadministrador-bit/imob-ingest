// Package dbtest sobe um Postgres com PostGIS num contêiner para os testes de integração.
//
// Um contêiner por pacote de teste, criado na primeira chamada. Cada teste recebe um banco
// próprio, copiado de um modelo já migrado, então os testes não enxergam os dados uns
// dos outros. Com `go test -short`, os testes que usam este pacote são pulados.
package dbtest

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"imob/db/migrations"
	"imob/internal/platform/db"
	applog "imob/internal/platform/log"
)

// Image é a mesma imagem do docker compose.
const Image = "postgis/postgis:18-3.7"

const templateDB = "migrated_template"

// Migration é um passo extra aplicado ao banco-modelo, depois das migrações do goose
// (por exemplo, as tabelas do River).
type Migration func(ctx context.Context, pool *pgxpool.Pool) error

type server struct {
	adminURL string // banco "imob", usado para criar os bancos de teste
	err      error
}

var (
	startOnce sync.Once
	shared    server
	createMu  sync.Mutex // CREATE DATABASE ... TEMPLATE não aceita cópias simultâneas
	seq       atomic.Int64
	extras    []Migration
)

// Register acrescenta um passo ao banco-modelo. Chame em TestMain, antes de New.
func Register(m Migration) { extras = append(extras, m) }

// New devolve um banco novo, já migrado, exclusivo do teste.
func New(t testing.TB) *pgxpool.Pool {
	t.Helper()
	return create(t, templateDB)
}

// NewEmpty devolve um banco novo, sem nenhuma migração aplicada.
func NewEmpty(t testing.TB) *pgxpool.Pool {
	t.Helper()
	return create(t, "template1")
}

// URL devolve o endereço de conexão do banco de um pool criado por New ou NewEmpty.
func URL(pool *pgxpool.Pool) string {
	return pool.Config().ConnString()
}

func create(t testing.TB, template string) *pgxpool.Pool {
	t.Helper()
	if testing.Short() {
		t.Skip("teste de integração: precisa de Docker (rode sem -short)")
	}
	startOnce.Do(start)
	if shared.err != nil {
		t.Fatalf("não foi possível subir o Postgres de teste: %v", shared.err)
	}

	ctx := context.Background()
	name := fmt.Sprintf("t_%d_%d", os.Getpid(), seq.Add(1))
	createMu.Lock()
	err := adminExec(ctx, shared.adminURL, fmt.Sprintf("CREATE DATABASE %s TEMPLATE %s",
		pgx.Identifier{name}.Sanitize(), pgx.Identifier{template}.Sanitize()))
	createMu.Unlock()
	if err != nil {
		t.Fatalf("criar o banco de teste: %v", err)
	}

	pool, err := db.Open(ctx, withDatabase(shared.adminURL, name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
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
		shared.err = err
		return
	}
	// O contêiner é removido pelo testcontainers quando o processo de teste termina.
	adminURL, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		shared.err = err
		return
	}
	shared.adminURL = adminURL
	shared.err = buildTemplate(ctx, adminURL)
}

// buildTemplate cria o banco-modelo e aplica as migrações uma única vez.
func buildTemplate(ctx context.Context, adminURL string) error {
	if err := adminExec(ctx, adminURL, "CREATE DATABASE "+templateDB); err != nil {
		return err
	}
	pool, err := db.Open(ctx, withDatabase(adminURL, templateDB))
	if err != nil {
		return err
	}
	defer pool.Close()

	migrator, err := db.NewMigrator(pool, migrations.FS, applog.Discard())
	if err != nil {
		return err
	}
	defer migrator.Close()
	if _, err := migrator.Up(ctx); err != nil {
		return fmt.Errorf("migrar o banco-modelo: %w", err)
	}
	for _, m := range extras {
		if err := m(ctx, pool); err != nil {
			return fmt.Errorf("passo extra no banco-modelo: %w", err)
		}
	}
	return nil
}

func adminExec(ctx context.Context, adminURL, sql string) error {
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	_, err = conn.Exec(ctx, sql)
	return err
}

func withDatabase(rawURL, name string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		panic(err) // a URL vem do testcontainers; se não for válida, nada funciona
	}
	u.Path = "/" + name
	return u.String()
}
