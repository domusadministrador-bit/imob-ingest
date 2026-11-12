// Package postgres guarda o catálogo no banco, pelo código do sqlc.
//
// Só traduz: linhas do banco (db/sqlc) de um lado, tipos do domínio (catalog) do outro.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"imob/db/sqlc"
	"imob/internal/catalog"
)

// batchSize é o tamanho dos lotes de atualização (docs/04-dados-caixa.md, seção 3.6).
const batchSize = 500

// Repository implementa catalog.Repository.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository monta o repositório sobre o pool.
func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

// WithUF abre uma transação, trava a UF e executa fn. Erro em fn desfaz tudo.
func (r *Repository) WithUF(ctx context.Context, uf string, fn func(catalog.UFTx) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := sqlc.New(tx)
		if err := q.LockUF(ctx, uf); err != nil {
			return err
		}
		return fn(&ufTx{q: q, uf: uf})
	})
}

type ufTx struct {
	q  *sqlc.Queries
	uf string
}

func (t *ufTx) LastApplied(ctx context.Context) (catalog.AppliedFile, bool, error) {
	row, err := t.q.GetLastAppliedFile(ctx, t.uf)
	if errors.Is(err, pgx.ErrNoRows) {
		return catalog.AppliedFile{}, false, nil
	}
	if err != nil {
		return catalog.AppliedFile{}, false, err
	}
	last := catalog.AppliedFile{ListDate: row.ListGeneratedOn}
	if row.Rows != nil {
		last.Rows = int(*row.Rows)
	}
	return last, true, nil
}

func (t *ufTx) ListingsInUF(ctx context.Context) ([]catalog.Listing, error) {
	rows, err := t.q.ListListingsInUF(ctx, t.uf)
	return toListings(rows), err
}

func (t *ufTx) ListingsByCaixaID(ctx context.Context, ids []string) ([]catalog.Listing, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := t.q.ListListingsByCaixaID(ctx, ids)
	return toListings(rows), err
}

func (t *ufTx) Cities(ctx context.Context) ([]catalog.City, error) {
	rows, err := t.q.ListCitiesByUF(ctx, t.uf)
	if err != nil {
		return nil, err
	}
	cities := make([]catalog.City, len(rows))
	for i, c := range rows {
		cities[i] = catalog.City{IBGECode: c.IbgeCode, UF: c.Uf, Name: c.Name}
	}
	return cities, nil
}

// Save grava novos (um COPY), mudados (lotes de 500), vistos (um UPDATE), histórico e
// eventos (um COPY cada).
func (t *ufTx) Save(ctx context.Context, file catalog.FileInfo, ch catalog.Changes) error {
	if len(ch.New) > 0 {
		params := make([]sqlc.InsertListingsParams, len(ch.New))
		for i, l := range ch.New {
			params[i] = toInsert(l)
		}
		if _, err := t.q.InsertListings(ctx, params); err != nil {
			return fmt.Errorf("inserir imóveis: %w", err)
		}
	}
	for start := 0; start < len(ch.Changed); start += batchSize {
		end := min(start+batchSize, len(ch.Changed))
		params := make([]sqlc.UpdateListingParams, 0, end-start)
		for _, l := range ch.Changed[start:end] {
			params = append(params, toUpdate(l))
		}
		var batchErr error
		results := t.q.UpdateListing(ctx, params)
		results.Exec(func(_ int, err error) {
			if err != nil && batchErr == nil {
				batchErr = err
			}
		})
		if err := results.Close(); err != nil && batchErr == nil {
			batchErr = err
		}
		if batchErr != nil {
			return fmt.Errorf("atualizar imóveis: %w", batchErr)
		}
	}
	if len(ch.Seen) > 0 {
		if err := t.q.TouchListings(ctx, sqlc.TouchListingsParams{Ids: ch.Seen, ListDate: file.ListDate}); err != nil {
			return fmt.Errorf("marcar imóveis vistos: %w", err)
		}
	}
	return t.saveHistoryAndEvents(ctx, ch)
}

func (t *ufTx) saveHistoryAndEvents(ctx context.Context, ch catalog.Changes) error {
	if len(ch.History) == 0 && len(ch.Events) == 0 {
		return nil
	}
	ids, err := t.listingIDs(ctx, ch)
	if err != nil {
		return err
	}
	if len(ch.History) > 0 {
		params := make([]sqlc.InsertHistoryParams, len(ch.History))
		for i, h := range ch.History {
			params[i] = sqlc.InsertHistoryParams{ListingID: ids[h.CaixaID], ListGeneratedOn: h.ListDate,
				PriceCents: h.PriceCents, DiscountBp: h.DiscountBP, SaleMode: h.SaleMode}
		}
		if _, err := t.q.InsertHistory(ctx, params); err != nil {
			return fmt.Errorf("inserir histórico: %w", err)
		}
	}
	if len(ch.Events) > 0 {
		params := make([]sqlc.InsertEventsParams, len(ch.Events))
		for i, e := range ch.Events {
			detail, err := toJSON(e.Detail)
			if err != nil {
				return err
			}
			params[i] = sqlc.InsertEventsParams{ListingID: ids[e.CaixaID], Kind: e.Kind, Detail: detail,
				ListGeneratedOn: e.ListDate, FromInitialLoad: e.FromInitialLoad}
		}
		if _, err := t.q.InsertEvents(ctx, params); err != nil {
			return fmt.Errorf("inserir eventos: %w", err)
		}
	}
	return nil
}

// listingIDs traduz os números da Caixa citados no histórico e nos eventos para os IDs
// do banco, inclusive dos imóveis que acabaram de entrar.
func (t *ufTx) listingIDs(ctx context.Context, ch catalog.Changes) (map[string]pgtype.UUID, error) {
	wanted := map[string]bool{}
	for _, h := range ch.History {
		wanted[h.CaixaID] = true
	}
	for _, e := range ch.Events {
		wanted[e.CaixaID] = true
	}
	list := make([]string, 0, len(wanted))
	for id := range wanted {
		list = append(list, id)
	}
	rows, err := t.q.ListListingIDs(ctx, list)
	if err != nil {
		return nil, err
	}
	ids := make(map[string]pgtype.UUID, len(rows))
	for _, r := range rows {
		ids[r.CaixaID] = r.ID
	}
	if len(ids) != len(wanted) {
		return nil, fmt.Errorf("%d imóveis citados no histórico ou nos eventos não estão no banco", len(wanted)-len(ids))
	}
	return ids, nil
}

func (t *ufTx) MarkApplied(ctx context.Context, sha256 string, rows int) error {
	n := int32(rows)
	affected, err := t.q.MarkSourceFileApplied(ctx, sqlc.MarkSourceFileAppliedParams{Sha256: sha256, Rows: &n})
	if err != nil {
		return err
	}
	if affected != 1 {
		return fmt.Errorf("arquivo %s não está registrado em source_files", sha256)
	}
	return nil
}

// RegisterSourceFile registra o arquivo bruto; registrar de novo não muda nada.
func (r *Repository) RegisterSourceFile(ctx context.Context, f catalog.SourceFile) error {
	collected := f.CollectedAt
	return sqlc.New(r.pool).RegisterSourceFile(ctx, sqlc.RegisterSourceFileParams{
		Sha256: f.SHA256, Uf: f.UF, ListGeneratedOn: f.ListDate, Path: f.Path, Bytes: f.Bytes, CollectedAt: &collected,
	})
}
