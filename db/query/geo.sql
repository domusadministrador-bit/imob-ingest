-- Imóveis sem tarefa de localização ou alterados depois da última vez na fila.
-- name: ListListingsToGeocode :many
SELECT l.id, l.uf, l.city, l.district, l.address, l.city_ibge, coalesce(c.name, '')::text AS city_name
FROM listings l
LEFT JOIN cities c ON c.ibge_code = l.city_ibge
LEFT JOIN geocode_jobs j ON j.listing_id = l.id
WHERE l.status <> 'removed' AND (j.listing_id IS NULL OR l.updated_at > j.queued_at)
ORDER BY l.id
LIMIT $1;

-- Cria a tarefa, ou atualiza. Com o mesmo endereço (mesmo hash), a tarefa não volta para
-- a fila: só queued_at muda.
-- name: UpsertGeocodeJob :batchexec
INSERT INTO geocode_jobs (listing_id, input, input_hash)
VALUES ($1, $2, $3)
ON CONFLICT (listing_id) DO UPDATE SET
    queued_at  = now(),
    input      = EXCLUDED.input,
    input_hash = EXCLUDED.input_hash,
    status     = CASE WHEN geocode_jobs.input_hash = EXCLUDED.input_hash THEN geocode_jobs.status ELSE 'pending' END,
    result     = CASE WHEN geocode_jobs.input_hash = EXCLUDED.input_hash THEN geocode_jobs.result END,
    error      = CASE WHEN geocode_jobs.input_hash = EXCLUDED.input_hash THEN geocode_jobs.error END,
    attempts   = CASE WHEN geocode_jobs.input_hash = EXCLUDED.input_hash THEN geocode_jobs.attempts ELSE 0 END,
    applied_at = CASE WHEN geocode_jobs.input_hash = EXCLUDED.input_hash THEN geocode_jobs.applied_at END,
    updated_at = CASE WHEN geocode_jobs.input_hash = EXCLUDED.input_hash THEN geocode_jobs.updated_at ELSE now() END;

-- name: SetBuildingKey :batchexec
UPDATE listings SET building_key = sqlc.narg(building_key)
WHERE id = $1 AND building_key IS DISTINCT FROM sqlc.narg(building_key);

-- name: ListFinishedGeocodeJobs :many
SELECT listing_id, status, result FROM geocode_jobs
WHERE status IN ('done', 'failed') AND applied_at IS NULL
ORDER BY updated_at
LIMIT $1;

-- name: ApplyLocation :batchexec
UPDATE listings SET
    lat = $2, lon = $3, geo_precision = $4, geo_radius_m = $5, geo_matched_address = $6,
    geo_found = $7, census_sector = $8, address_count = $9
WHERE id = $1;

-- name: MarkGeocodeJobsApplied :exec
UPDATE geocode_jobs SET applied_at = now()
WHERE listing_id = ANY(sqlc.arg(ids)::uuid[]);

-- name: RequeueStuckGeocodeJobs :execrows
UPDATE geocode_jobs SET status = 'pending', updated_at = now()
WHERE status = 'running' AND updated_at < $1;

-- Tela de qualidade da localização: imóveis ativos por UF e precisão.
-- name: CountListingsByPrecision :many
SELECT uf, geo_precision, count(*)::int AS listings
FROM listings
WHERE status = 'active'
GROUP BY uf, geo_precision
ORDER BY uf, geo_precision;

-- name: CountGeocodeJobsByStatus :many
SELECT status, count(*)::int AS jobs
FROM geocode_jobs
GROUP BY status
ORDER BY status;
