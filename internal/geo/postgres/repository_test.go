package postgres

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"imob/internal/geo"
	"imob/internal/platform/clock"
	"imob/internal/platform/db/dbtest"
)

func insertListing(t *testing.T, pool *pgxpool.Pool, caixaID, address string) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO listings (caixa_id, uf, city, district, address, city_ibge, price_cents, appraisal_cents,
			discount_bp, accepts_financing, description, property_type, sale_mode, sale_mode_text, source_url,
			first_seen_on, last_seen_on, from_initial_load, status)
		VALUES ($1, 'RJ', 'ARARUAMA', 'CENTRO (MORRO GRANDE)', $2, 3300209, 10000000, 20000000, 5000, false, 'Casa',
			'house', 'direct_online', 'Venda Direta Online', 'https://x', '2026-11-06', '2026-11-06', true, 'active')`,
		caixaID, address)
	if err != nil {
		t.Fatal(err)
	}
}

func scalar(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) string {
	t.Helper()
	var s string
	if err := pool.QueryRow(context.Background(), sql, args...).Scan(&s); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return s
}

func TestSyncThroughPostgres(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	svc := geo.NewService(NewRepository(pool), clock.System{})
	insertListing(t, pool, "1", "R REX, N. 100, QD17-A, LT375")
	insertListing(t, pool, "2", "RUA A, N. SN, LT 5")

	rep, err := svc.Sync(ctx)
	if err != nil || rep.Queued != 2 || rep.Applied != 0 {
		t.Fatalf("primeira passada = %+v, %v", rep, err)
	}
	input := scalar(t, pool, `SELECT j.input::text FROM geocode_jobs j JOIN listings l ON l.id = j.listing_id WHERE l.caixa_id = '1'`)
	if input != `{"estado": "RJ", "numero": 100, "municipio": "ARARUAMA", "localidade": "CENTRO", "logradouro": "RUA REX"}` {
		t.Errorf("entrada = %s", input)
	}
	if got := scalar(t, pool, `SELECT coalesce(building_key, '-') || ',' || (SELECT coalesce(building_key, '-') FROM listings WHERE caixa_id = '2') FROM listings WHERE caixa_id = '1'`); got != "3300209|RUA REX|100,-" {
		t.Errorf("chaves do prédio = %s", got)
	}

	// O contêiner Python termina as tarefas.
	if _, err := pool.Exec(ctx, `UPDATE geocode_jobs SET status = 'done', updated_at = now(),
		result = '{"lat": -22.87, "lon": -42.33, "precisao": "numero", "desvio_metros": 9.6, "endereco_encontrado": "RUA REX, 100", "cod_setor": "330020905000012", "contagem_cnefe": 1}'
		WHERE listing_id = (SELECT id FROM listings WHERE caixa_id = '1')`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE geocode_jobs SET status = 'failed', error = 'erro', updated_at = now()
		WHERE listing_id = (SELECT id FROM listings WHERE caixa_id = '2')`); err != nil {
		t.Fatal(err)
	}
	if rep, err = svc.Sync(ctx); err != nil || rep.Applied != 2 || rep.Queued != 0 {
		t.Fatalf("segunda passada = %+v, %v", rep, err)
	}
	if got := scalar(t, pool, `SELECT geo_precision || '|' || geo_found || '|' || geo_radius_m || '|' || round(lat::numeric, 2) || '|' || census_sector || '|' || address_count FROM listings WHERE caixa_id = '1'`); got != "number|true|10|-22.87|330020905000012|1" {
		t.Errorf("imóvel 1 = %s", got)
	}
	if got := scalar(t, pool, `SELECT geo_precision || '|' || geo_found || '|' || coalesce(lat::text, '-') FROM listings WHERE caixa_id = '2'`); got != "none|false|-" {
		t.Errorf("imóvel 2 = %s", got)
	}

	// Mudança de preço não refaz a localização; mudança de endereço refaz.
	if _, err := pool.Exec(ctx, `UPDATE listings SET price_cents = 1, updated_at = now() WHERE caixa_id = '1'`); err != nil {
		t.Fatal(err)
	}
	if rep, _ = svc.Sync(ctx); rep.Queued != 1 {
		t.Errorf("terceira passada = %+v", rep)
	}
	if got := scalar(t, pool, `SELECT status || '|' || (applied_at IS NOT NULL) FROM geocode_jobs WHERE listing_id = (SELECT id FROM listings WHERE caixa_id = '1')`); got != "done|true" {
		t.Errorf("mudança de preço mexeu na tarefa: %s", got)
	}
	if _, err := pool.Exec(ctx, `UPDATE listings SET address = 'R REX, N. 102', updated_at = now() WHERE caixa_id = '1'`); err != nil {
		t.Fatal(err)
	}
	svc.Sync(ctx)
	if got := scalar(t, pool, `SELECT status || '|' || (result IS NULL) || '|' || (applied_at IS NULL) FROM geocode_jobs WHERE listing_id = (SELECT id FROM listings WHERE caixa_id = '1')`); got != "pending|true|true" {
		t.Errorf("mudança de endereço deveria voltar a tarefa para a fila: %s", got)
	}
	if got := scalar(t, pool, `SELECT building_key FROM listings WHERE caixa_id = '1'`); got != "3300209|RUA REX|102" {
		t.Errorf("chave do prédio depois da mudança = %s", got)
	}
}

func TestQualityCounts(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	repo := NewRepository(pool)
	for _, id := range []string{"1", "2", "3", "4"} {
		insertListing(t, pool, id, "R REX, N. "+id)
	}
	if _, err := pool.Exec(ctx, `
		UPDATE listings SET geo_precision = CASE caixa_id WHEN '1' THEN 'number' WHEN '2' THEN 'number' ELSE 'district' END;
		UPDATE listings SET status = 'removed', removed_on = '2026-11-08' WHERE caixa_id = '4';
		INSERT INTO geocode_jobs (listing_id, input, input_hash, status)
		SELECT id, '{}', caixa_id, CASE caixa_id WHEN '1' THEN 'done' ELSE 'pending' END FROM listings`); err != nil {
		t.Fatal(err)
	}

	counts, err := repo.PrecisionCounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := []geo.PrecisionCount{{UF: "RJ", Precision: "district", Listings: 1}, {UF: "RJ", Precision: "number", Listings: 2}}
	if len(counts) != 2 || counts[0] != want[0] || counts[1] != want[1] {
		t.Errorf("contagem por precisão (sem o removido) = %+v", counts)
	}
	queue, err := repo.QueueCounts(ctx)
	if err != nil || queue["done"] != 1 || queue["pending"] != 3 {
		t.Errorf("fila = %+v, %v", queue, err)
	}
}
