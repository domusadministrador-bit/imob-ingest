// Package postgres guarda os imóveis salvos, pelo código do sqlc.
//
// Toda operação roda numa transação com o papel imob_app e app.org_id da organização: a
// Row Level Security do banco garante o isolamento mesmo que uma consulta esqueça o filtro
// (docs/03-arquitetura.md, seção 5.6).
package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"imob/db/sqlc"
	"imob/internal/saved"
)

// Repository implementa saved.Repository.
type Repository struct {
	pool *pgxpool.Pool
}

// NewRepository monta o repositório sobre o pool.
func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

// inScope abre a transação da organização.
func (r *Repository) inScope(ctx context.Context, s saved.Scope, fn func(q *sqlc.Queries, org pgtype.UUID) error) error {
	var org pgtype.UUID
	if err := org.Scan(s.OrgID); err != nil {
		return saved.ErrNoScope
	}
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SET LOCAL ROLE imob_app"); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "SELECT set_config('app.org_id', $1, true)", s.OrgID); err != nil {
			return err
		}
		return fn(sqlc.New(tx), org)
	})
}

func (r *Repository) List(ctx context.Context, s saved.Scope) ([]saved.Item, error) {
	var items []saved.Item
	err := r.inScope(ctx, s, func(q *sqlc.Queries, org pgtype.UUID) error {
		rows, err := q.ListSavedListings(ctx, org)
		if err != nil {
			return err
		}
		items = make([]saved.Item, len(rows))
		for i, row := range rows {
			area := row.AreaPrivateDm2
			if area == nil {
				area = row.AreaTotalDm2
			}
			items[i] = saved.Item{
				ListingID: row.ListingID.String(), SavedAt: row.SavedAt, CaixaID: row.CaixaID, UF: row.Uf,
				City: row.City, CityName: row.CityName, District: row.District, PriceCents: row.PriceCents,
				AppraisalCents: row.AppraisalCents, DiscountBP: row.DiscountBp, PropertyType: row.PropertyType,
				SaleMode: row.SaleMode, AcceptsFinancing: row.AcceptsFinancing, AreaDM2: area, Bedrooms: row.Bedrooms,
				ListingStatus: row.Status, MissingSince: row.MissingSince, RemovedOn: row.RemovedOn,
				SourceURL: row.SourceUrl, Lat: row.Lat, Lon: row.Lon, Precision: row.GeoPrecision,
			}
		}
		return nil
	})
	return items, err
}

func (r *Repository) Save(ctx context.Context, s saved.Scope, listingID string) error {
	var listing, user pgtype.UUID
	if listing.Scan(listingID) != nil {
		return saved.ErrListingNotFound
	}
	if user.Scan(s.UserID) != nil {
		return saved.ErrNoScope
	}
	return r.inScope(ctx, s, func(q *sqlc.Queries, org pgtype.UUID) error {
		visible, err := q.ListingIsVisible(ctx, listing)
		if err != nil {
			return err
		}
		if !visible {
			return saved.ErrListingNotFound
		}
		return q.SaveListing(ctx, sqlc.SaveListingParams{OrgID: org, ListingID: listing, AddedBy: user})
	})
}

func (r *Repository) Remove(ctx context.Context, s saved.Scope, listingID string) error {
	var listing pgtype.UUID
	if listing.Scan(listingID) != nil {
		return saved.ErrNotFound
	}
	return r.inScope(ctx, s, func(q *sqlc.Queries, org pgtype.UUID) error {
		n, err := q.UnsaveListing(ctx, sqlc.UnsaveListingParams{OrgID: org, ListingID: listing})
		if err != nil {
			return err
		}
		if n == 0 {
			return saved.ErrNotFound
		}
		return nil
	})
}
