package db

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// Migrator aplica as migrações do goose. Usa um bloqueio consultivo do Postgres, então
// dois processos migrando ao mesmo tempo não se atropelam.
type Migrator struct {
	sqlDB    *sql.DB
	provider *goose.Provider
}

// MigrationState é a situação de uma migração.
type MigrationState struct {
	Version int64
	Name    string
	Applied bool
}

// NewMigrator prepara o goose sobre o pool. Feche com Close.
func NewMigrator(pool *pgxpool.Pool, migrations fs.FS, logger *slog.Logger) (*Migrator, error) {
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return nil, err
	}
	sqlDB := stdlib.OpenDBFromPool(pool)
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations,
		goose.WithSessionLocker(locker),
		goose.WithDisableGlobalRegistry(true),
		goose.WithSlog(logger),
	)
	if err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("preparar as migrações: %w", err)
	}
	return &Migrator{sqlDB: sqlDB, provider: provider}, nil
}

// Up aplica todas as migrações pendentes e devolve quantas aplicou.
func (m *Migrator) Up(ctx context.Context) (int, error) {
	results, err := m.provider.Up(ctx)
	return len(results), err
}

// Down desfaz a última migração aplicada.
func (m *Migrator) Down(ctx context.Context) error {
	_, err := m.provider.Down(ctx)
	return err
}

// Reset desfaz todas as migrações. Só para testes.
func (m *Migrator) Reset(ctx context.Context) error {
	_, err := m.provider.DownTo(ctx, 0)
	return err
}

// Status devolve a situação de cada migração conhecida.
func (m *Migrator) Status(ctx context.Context) ([]MigrationState, error) {
	statuses, err := m.provider.Status(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]MigrationState, 0, len(statuses))
	for _, s := range statuses {
		out = append(out, MigrationState{
			Version: s.Source.Version,
			Name:    s.Source.Path,
			Applied: s.State == goose.StateApplied,
		})
	}
	return out, nil
}

// Close libera a conexão usada pelo goose. Não fecha o pool.
func (m *Migrator) Close() error {
	return m.sqlDB.Close()
}
