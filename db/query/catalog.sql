-- Trava a UF até o fim da transação: worker, importador e admin nunca aplicam a mesma
-- UF ao mesmo tempo.
-- name: LockUF :exec
SELECT pg_advisory_xact_lock(hashtext(sqlc.arg(uf)::text));

-- name: GetLastAppliedFile :one
SELECT list_generated_on, rows
FROM source_files
WHERE uf = $1 AND applied_at IS NOT NULL
ORDER BY list_generated_on DESC
LIMIT 1;

-- name: ListListingsInUF :many
SELECT * FROM listings
WHERE uf = $1 AND status IN ('active', 'missing');

-- name: ListListingsByCaixaID :many
SELECT * FROM listings
WHERE caixa_id = ANY(sqlc.arg(ids)::text[]);

-- name: ListCitiesByUF :many
SELECT ibge_code, uf, name FROM cities WHERE uf = $1;

-- name: InsertListings :copyfrom
INSERT INTO listings (
    caixa_id, uf, city, district, address, city_ibge, price_cents, appraisal_cents,
    discount_bp, accepts_financing, description, property_type, area_total_dm2,
    area_private_dm2, area_land_dm2, bedrooms, parking_spots, sale_mode, sale_mode_text,
    source_url, extra, first_seen_on, last_seen_on, from_initial_load, status,
    missing_since, removed_on
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18,
    $19, $20, $21, $22, $23, $24, $25, $26, $27
);

-- name: UpdateListing :batchexec
UPDATE listings SET
    uf = $2, city = $3, district = $4, address = $5, city_ibge = $6, price_cents = $7,
    appraisal_cents = $8, discount_bp = $9, accepts_financing = $10, description = $11,
    property_type = $12, area_total_dm2 = $13, area_private_dm2 = $14, area_land_dm2 = $15,
    bedrooms = $16, parking_spots = $17, sale_mode = $18, sale_mode_text = $19,
    source_url = $20, extra = $21, last_seen_on = $22, status = $23, missing_since = $24,
    removed_on = $25, updated_at = now()
WHERE caixa_id = $1;

-- Todos os imóveis presentes no arquivo, de uma vez só.
-- name: TouchListings :exec
UPDATE listings SET last_seen_on = sqlc.arg(list_date)
WHERE caixa_id = ANY(sqlc.arg(ids)::text[]) AND last_seen_on < sqlc.arg(list_date);

-- name: ListListingIDs :many
SELECT id, caixa_id FROM listings
WHERE caixa_id = ANY(sqlc.arg(ids)::text[]);

-- name: InsertHistory :copyfrom
INSERT INTO listing_history (listing_id, list_generated_on, price_cents, discount_bp, sale_mode)
VALUES ($1, $2, $3, $4, $5);

-- name: InsertEvents :copyfrom
INSERT INTO listing_events (listing_id, kind, detail, list_generated_on, from_initial_load)
VALUES ($1, $2, $3, $4, $5);

-- name: MarkSourceFileApplied :execrows
UPDATE source_files SET applied_at = now(), rows = $2
WHERE sha256 = $1;

-- name: RegisterSourceFile :exec
INSERT INTO source_files (sha256, uf, list_generated_on, path, bytes, collected_at)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (sha256) DO NOTHING;

-- name: InsertCollectionRun :exec
INSERT INTO collection_runs (
    uf, started_at, finished_at, status, http_status, bytes, file_sha256,
    list_generated_on, rows, error, is_initial_load
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: ListCollectionRunsBetween :many
SELECT * FROM collection_runs
WHERE uf = $1 AND started_at >= sqlc.arg(from_time) AND started_at < sqlc.arg(to_time)
ORDER BY started_at;

-- Bloqueio mais recente visto pela coleta ou pelo probe: os dois saem do mesmo IP.
-- name: GetLastBlockAt :one
SELECT at FROM (
    SELECT started_at AS at FROM collection_runs WHERE status = 'blocked'
    UNION ALL
    SELECT requested_at FROM probe_requests WHERE blocked
) blocks
ORDER BY at DESC
LIMIT 1;

-- Admin: a última tentativa de coleta de cada UF.
-- name: AdminLastRuns :many
SELECT DISTINCT ON (uf) uf, started_at, status, error
FROM collection_runs
ORDER BY uf, started_at DESC;

-- Admin: os dois últimos arquivos aplicados de cada UF (o domínio decide se está truncado).
-- name: AdminLastAppliedFiles :many
SELECT uf, list_generated_on, rows FROM (
    SELECT uf, list_generated_on, rows,
           row_number() OVER (PARTITION BY uf ORDER BY list_generated_on DESC) AS n
    FROM source_files WHERE applied_at IS NOT NULL
) f
WHERE n <= 2
ORDER BY uf, list_generated_on DESC;

-- Admin: imóveis ativos e ausentes por UF.
-- name: AdminListingCounts :many
SELECT uf,
       count(*) FILTER (WHERE status = 'active')::int AS active,
       count(*) FILTER (WHERE status = 'missing')::int AS missing
FROM listings
GROUP BY uf;

-- name: AdminSaleModeCounts :many
SELECT sale_mode, count(*)::int AS listings
FROM listings WHERE status = 'active'
GROUP BY sale_mode ORDER BY listings DESC;

-- Textos de modalidade que o leitor não conhece (seção 3.4 do doc 04).
-- name: AdminUnknownSaleModes :many
SELECT sale_mode_text, count(*)::int AS listings
FROM listings WHERE sale_mode = 'other' AND status <> 'removed'
GROUP BY sale_mode_text ORDER BY listings DESC;
