package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"imob/internal/platform/db/dbtest"
	"imob/internal/saved"
)

// seed cria um usuário com organização pessoal e devolve o escopo.
func seed(t *testing.T, pool *pgxpool.Pool, email string) saved.Scope {
	t.Helper()
	var s saved.Scope
	err := pool.QueryRow(context.Background(), `
		WITH u AS (INSERT INTO users (email) VALUES ($1) RETURNING id),
		     o AS (INSERT INTO orgs (kind, name, created_by) SELECT 'personal', 'Conta pessoal', id FROM u RETURNING id, created_by),
		     m AS (INSERT INTO memberships (org_id, user_id, role) SELECT id, created_by, 'owner' FROM o)
		SELECT o.id::text, o.created_by::text FROM o`, email).Scan(&s.OrgID, &s.UserID)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func insertListing(t *testing.T, pool *pgxpool.Pool, caixaID string) string {
	t.Helper()
	var id string
	err := pool.QueryRow(context.Background(), `
		INSERT INTO listings (caixa_id, uf, city, district, address, city_ibge, price_cents, appraisal_cents,
			discount_bp, accepts_financing, description, property_type, sale_mode, sale_mode_text, source_url,
			first_seen_on, last_seen_on, from_initial_load, status, area_total_dm2)
		VALUES ($1, 'RJ', 'ARARUAMA', 'CENTRO (MORRO GRANDE)', 'R REX, N. 1', 3300209, 10000000, 20000000, 5000, false,
			'Casa', 'house', 'direct_online', 'Venda Direta Online', 'https://x', '2026-11-06', '2026-11-06', true, 'active', 5201)
		RETURNING id::text`, caixaID).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestSavedIsolatedByOrg(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	repo := NewRepository(pool)
	a, b := seed(t, pool, "a@exemplo.com"), seed(t, pool, "b@exemplo.com")
	x, y := insertListing(t, pool, "1"), insertListing(t, pool, "2")

	if err := repo.Save(ctx, a, x); err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(ctx, a, x); err != nil { // repetir não duplica
		t.Fatal(err)
	}
	if err := repo.Save(ctx, b, y); err != nil {
		t.Fatal(err)
	}

	items, err := repo.List(ctx, a)
	if err != nil || len(items) != 1 || items[0].ListingID != x {
		t.Fatalf("salvos de A = %+v, %v", items, err)
	}
	it := items[0]
	if it.CityName != "Araruama" || it.AreaDM2 == nil || *it.AreaDM2 != 5201 || it.ListingStatus != saved.ListingActive {
		t.Errorf("item = %+v", it)
	}

	if err := repo.Remove(ctx, a, y); !errors.Is(err, saved.ErrNotFound) {
		t.Errorf("A removendo o salvo de B: erro = %v, esperado ErrNotFound", err)
	}
	if items, _ := repo.List(ctx, b); len(items) != 1 {
		t.Errorf("o salvo de B sumiu: %+v", items)
	}
	if err := repo.Save(ctx, a, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, saved.ErrListingNotFound) {
		t.Errorf("imóvel inexistente: erro = %v", err)
	}
	if err := repo.Save(ctx, a, "nao-e-uuid"); !errors.Is(err, saved.ErrListingNotFound) {
		t.Errorf("ID inválido: erro = %v", err)
	}
	if err := repo.Remove(ctx, a, x); err != nil {
		t.Fatal(err)
	}
	if items, _ := repo.List(ctx, a); len(items) != 0 {
		t.Errorf("depois de remover: %+v", items)
	}
}

// A política do banco vale mesmo sem o filtro por org_id na consulta.
func TestRowLevelSecurity(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	repo := NewRepository(pool)
	a, b := seed(t, pool, "a@exemplo.com"), seed(t, pool, "b@exemplo.com")
	if err := repo.Save(ctx, a, insertListing(t, pool, "1")); err != nil {
		t.Fatal(err)
	}

	count := func(orgID string) (int, error) {
		var n int
		err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, "SET LOCAL ROLE imob_app"); err != nil {
				return err
			}
			if orgID != "" {
				if _, err := tx.Exec(ctx, "SELECT set_config('app.org_id', $1, true)", orgID); err != nil {
					return err
				}
			}
			return tx.QueryRow(ctx, "SELECT count(*) FROM saved_listings").Scan(&n)
		})
		return n, err
	}
	if n, err := count(a.OrgID); err != nil || n != 1 {
		t.Errorf("A vê %d linhas (%v), esperado 1", n, err)
	}
	if n, err := count(b.OrgID); err != nil || n != 0 {
		t.Errorf("B vê %d linhas (%v), esperado 0", n, err)
	}
	if _, err := count(""); err == nil {
		t.Error("sem app.org_id a consulta deveria falhar")
	}

	// Gravar na organização de outro também é recusado pelo banco.
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		tx.Exec(ctx, "SET LOCAL ROLE imob_app")
		tx.Exec(ctx, "SELECT set_config('app.org_id', $1, true)", b.OrgID)
		_, err := tx.Exec(ctx, `INSERT INTO saved_listings (org_id, listing_id, added_by)
			SELECT $1, id, $2 FROM listings LIMIT 1`, a.OrgID, b.UserID)
		return err
	})
	if err == nil {
		t.Error("o banco aceitou gravar na organização de outro")
	}
}
