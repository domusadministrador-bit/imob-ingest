package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"imob/internal/platform/db/dbtest"
	"imob/internal/search"
)

func idOf(t *testing.T, pool *pgxpool.Pool, caixaID string) string {
	t.Helper()
	var id string
	if err := pool.QueryRow(context.Background(), `SELECT id::text FROM listings WHERE caixa_id = $1`, caixaID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func exec(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func TestDetailsAnyStatus(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	insert(t, pool, seed{caixaID: "1", uf: "RJ", city: "ARARUAMA", district: "CENTRO", cityIBGE: code(3300209), price: 100, lat: -22.8, lon: -42.3})
	insert(t, pool, seed{caixaID: "2", uf: "RJ", city: "ARARUAMA", district: "CENTRO", price: 200, precision: "none"})
	insert(t, pool, seed{caixaID: "3", uf: "RJ", city: "ARARUAMA", district: "CENTRO", price: 300})
	exec(t, pool, `UPDATE listings SET status = 'removed', missing_since = '2026-11-07', removed_on = '2026-11-07' WHERE caixa_id = '2'`)
	exec(t, pool, `UPDATE listings SET hidden = true WHERE caixa_id = '3'`)
	a, b, hidden := idOf(t, pool, "1"), idOf(t, pool, "2"), idOf(t, pool, "3")
	d := search.NewDetails(NewReader(pool))

	got, err := d.GetMany(ctx, []string{b, a, hidden, "nao-e-uuid"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != b || got[1].ID != a {
		t.Fatalf("lote = %+v", got)
	}
	if got[0].Status != search.StatusRemoved || got[0].RemovedOn == nil || got[0].Location != nil {
		t.Errorf("fora da lista = %+v", got[0])
	}
	if got[1].Address != "RUA A, N. 1" || got[1].CityLabel != "Araruama" || got[1].Location == nil || !got[1].Location.Exact() {
		t.Errorf("ativo = %+v", got[1])
	}
	if _, err := d.Get(ctx, hidden); !errors.Is(err, search.ErrNotFound) {
		t.Errorf("oculto: erro = %v", err)
	}
}

func TestHistoryAndEventFeed(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	insert(t, pool, seed{caixaID: "1", uf: "RJ", city: "ARARUAMA", district: "CENTRO", price: 100})
	insert(t, pool, seed{caixaID: "2", uf: "RJ", city: "ARARUAMA", district: "CENTRO", price: 200})
	a, b := idOf(t, pool, "1"), idOf(t, pool, "2")
	exec(t, pool, `INSERT INTO listing_history (listing_id, list_generated_on, price_cents, discount_bp, sale_mode) VALUES
		($1, '2026-11-06', 12000, 4000, 'direct_online'), ($1, '2026-11-08', 10000, 5000, 'direct_online')`, a)
	// Eventos gravados há mais de um minuto entram no feed; o recente ainda não.
	exec(t, pool, `INSERT INTO listing_events (listing_id, kind, detail, list_generated_on, from_initial_load, created_at) VALUES
		($1, 'price_down', '{"from": 12000, "to": 10000}', '2026-11-08', true, now() - interval '10 minutes'),
		($2, 'missing', '{}', '2026-11-08', false, now() - interval '9 minutes'),
		($2, 'removed', '{"missing_since": "2026-11-08"}', '2026-11-09', false, now())`, a, b)
	d := search.NewDetails(NewReader(pool))

	h, err := d.History(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	if len(h.Entries) != 2 || h.Entries[1].PriceCents != 10000 || len(h.Events) != 1 || h.Events[0].Kind != "price_down" {
		t.Errorf("histórico = %+v", h)
	}
	if _, err := d.History(ctx, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, search.ErrNotFound) {
		t.Errorf("imóvel inexistente: erro = %v", err)
	}

	page, err := d.Events(ctx, "", 1)
	if err != nil || len(page.Events) != 1 || page.Events[0].ListingID != a || !page.HasMore {
		t.Fatalf("primeira página = %+v, %v", page, err)
	}
	page, err = d.Events(ctx, page.NextCursor, 10)
	if err != nil || len(page.Events) != 1 || page.Events[0].Kind != "missing" || page.HasMore {
		t.Fatalf("segunda página = %+v, %v", page, err)
	}
	last := page.NextCursor
	page, _ = d.Events(ctx, last, 10)
	if len(page.Events) != 0 || page.NextCursor != last {
		t.Errorf("o evento recente não deveria aparecer ainda: %+v", page)
	}
}
