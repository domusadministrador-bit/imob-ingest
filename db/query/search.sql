-- Busca de imóveis ativos (GET /listings e GET /listings/map). Todo filtro é opcional:
-- parâmetro nulo não filtra. Uma consulta por ordenação, para a paginação por cursor
-- (keyset) ficar simples.

-- name: SearchRecent :many
SELECT l.id, l.caixa_id, l.uf, l.city, l.district, l.city_ibge, coalesce(c.name, '')::text AS city_name,
       l.price_cents, l.appraisal_cents, l.discount_bp, l.accepts_financing, l.property_type,
       l.area_total_dm2, l.area_private_dm2, l.area_land_dm2, l.bedrooms, l.parking_spots, l.sale_mode,
       l.first_seen_on, l.from_initial_load, l.lat, l.lon, l.geo_precision, l.geo_radius_m, l.source_url,
       EXISTS (SELECT 1 FROM listing_events e WHERE e.listing_id = l.id AND e.kind = 'price_down'
               AND e.list_generated_on >= sqlc.arg(recent_since)::date) AS price_dropped
FROM listings l
LEFT JOIN cities c ON c.ibge_code = l.city_ibge
WHERE l.status = 'active' AND NOT l.hidden
  AND (sqlc.narg(uf)::text IS NULL OR l.uf = sqlc.narg(uf)::text)
  AND (sqlc.narg(city)::text IS NULL OR l.city = sqlc.narg(city)::text)
  AND (sqlc.narg(district)::text IS NULL OR l.district = sqlc.narg(district)::text)
  AND (sqlc.narg(types)::text[] IS NULL OR l.property_type = ANY(sqlc.narg(types)::text[]))
  AND (sqlc.narg(modes)::text[] IS NULL OR l.sale_mode = ANY(sqlc.narg(modes)::text[]))
  AND (sqlc.narg(min_price)::bigint IS NULL OR l.price_cents >= sqlc.narg(min_price)::bigint)
  AND (sqlc.narg(max_price)::bigint IS NULL OR l.price_cents <= sqlc.narg(max_price)::bigint)
  AND (sqlc.narg(min_discount)::int IS NULL OR l.discount_bp >= sqlc.narg(min_discount)::int)
  AND (sqlc.narg(financing)::boolean IS NULL OR l.accepts_financing = sqlc.narg(financing)::boolean)
  AND (sqlc.narg(min_area)::bigint IS NULL OR coalesce(l.area_private_dm2, l.area_total_dm2, l.area_land_dm2) >= sqlc.narg(min_area)::bigint)
  AND (sqlc.narg(max_area)::bigint IS NULL OR coalesce(l.area_private_dm2, l.area_total_dm2, l.area_land_dm2) <= sqlc.narg(max_area)::bigint)
  AND (sqlc.narg(min_bedrooms)::int IS NULL OR l.bedrooms >= sqlc.narg(min_bedrooms)::int)
  AND (sqlc.narg(min_lat)::float8 IS NULL OR (l.lat BETWEEN sqlc.narg(min_lat)::float8 AND sqlc.narg(max_lat)::float8
       AND l.lon BETWEEN sqlc.narg(min_lon)::float8 AND sqlc.narg(max_lon)::float8))
  AND (sqlc.narg(after_date)::date IS NULL OR (l.first_seen_on, l.id) < (sqlc.narg(after_date)::date, sqlc.narg(after_id)::uuid))
ORDER BY l.first_seen_on DESC, l.id DESC
LIMIT sqlc.arg(page_size);

-- name: SearchCheapest :many
SELECT l.id, l.caixa_id, l.uf, l.city, l.district, l.city_ibge, coalesce(c.name, '')::text AS city_name,
       l.price_cents, l.appraisal_cents, l.discount_bp, l.accepts_financing, l.property_type,
       l.area_total_dm2, l.area_private_dm2, l.area_land_dm2, l.bedrooms, l.parking_spots, l.sale_mode,
       l.first_seen_on, l.from_initial_load, l.lat, l.lon, l.geo_precision, l.geo_radius_m, l.source_url,
       EXISTS (SELECT 1 FROM listing_events e WHERE e.listing_id = l.id AND e.kind = 'price_down'
               AND e.list_generated_on >= sqlc.arg(recent_since)::date) AS price_dropped
FROM listings l
LEFT JOIN cities c ON c.ibge_code = l.city_ibge
WHERE l.status = 'active' AND NOT l.hidden
  AND (sqlc.narg(uf)::text IS NULL OR l.uf = sqlc.narg(uf)::text)
  AND (sqlc.narg(city)::text IS NULL OR l.city = sqlc.narg(city)::text)
  AND (sqlc.narg(district)::text IS NULL OR l.district = sqlc.narg(district)::text)
  AND (sqlc.narg(types)::text[] IS NULL OR l.property_type = ANY(sqlc.narg(types)::text[]))
  AND (sqlc.narg(modes)::text[] IS NULL OR l.sale_mode = ANY(sqlc.narg(modes)::text[]))
  AND (sqlc.narg(min_price)::bigint IS NULL OR l.price_cents >= sqlc.narg(min_price)::bigint)
  AND (sqlc.narg(max_price)::bigint IS NULL OR l.price_cents <= sqlc.narg(max_price)::bigint)
  AND (sqlc.narg(min_discount)::int IS NULL OR l.discount_bp >= sqlc.narg(min_discount)::int)
  AND (sqlc.narg(financing)::boolean IS NULL OR l.accepts_financing = sqlc.narg(financing)::boolean)
  AND (sqlc.narg(min_area)::bigint IS NULL OR coalesce(l.area_private_dm2, l.area_total_dm2, l.area_land_dm2) >= sqlc.narg(min_area)::bigint)
  AND (sqlc.narg(max_area)::bigint IS NULL OR coalesce(l.area_private_dm2, l.area_total_dm2, l.area_land_dm2) <= sqlc.narg(max_area)::bigint)
  AND (sqlc.narg(min_bedrooms)::int IS NULL OR l.bedrooms >= sqlc.narg(min_bedrooms)::int)
  AND (sqlc.narg(min_lat)::float8 IS NULL OR (l.lat BETWEEN sqlc.narg(min_lat)::float8 AND sqlc.narg(max_lat)::float8
       AND l.lon BETWEEN sqlc.narg(min_lon)::float8 AND sqlc.narg(max_lon)::float8))
  AND (sqlc.narg(after_price)::bigint IS NULL OR (l.price_cents, l.id) > (sqlc.narg(after_price)::bigint, sqlc.narg(after_id)::uuid))
ORDER BY l.price_cents, l.id
LIMIT sqlc.arg(page_size);

-- name: SearchDiscount :many
SELECT l.id, l.caixa_id, l.uf, l.city, l.district, l.city_ibge, coalesce(c.name, '')::text AS city_name,
       l.price_cents, l.appraisal_cents, l.discount_bp, l.accepts_financing, l.property_type,
       l.area_total_dm2, l.area_private_dm2, l.area_land_dm2, l.bedrooms, l.parking_spots, l.sale_mode,
       l.first_seen_on, l.from_initial_load, l.lat, l.lon, l.geo_precision, l.geo_radius_m, l.source_url,
       EXISTS (SELECT 1 FROM listing_events e WHERE e.listing_id = l.id AND e.kind = 'price_down'
               AND e.list_generated_on >= sqlc.arg(recent_since)::date) AS price_dropped
FROM listings l
LEFT JOIN cities c ON c.ibge_code = l.city_ibge
WHERE l.status = 'active' AND NOT l.hidden
  AND (sqlc.narg(uf)::text IS NULL OR l.uf = sqlc.narg(uf)::text)
  AND (sqlc.narg(city)::text IS NULL OR l.city = sqlc.narg(city)::text)
  AND (sqlc.narg(district)::text IS NULL OR l.district = sqlc.narg(district)::text)
  AND (sqlc.narg(types)::text[] IS NULL OR l.property_type = ANY(sqlc.narg(types)::text[]))
  AND (sqlc.narg(modes)::text[] IS NULL OR l.sale_mode = ANY(sqlc.narg(modes)::text[]))
  AND (sqlc.narg(min_price)::bigint IS NULL OR l.price_cents >= sqlc.narg(min_price)::bigint)
  AND (sqlc.narg(max_price)::bigint IS NULL OR l.price_cents <= sqlc.narg(max_price)::bigint)
  AND (sqlc.narg(min_discount)::int IS NULL OR l.discount_bp >= sqlc.narg(min_discount)::int)
  AND (sqlc.narg(financing)::boolean IS NULL OR l.accepts_financing = sqlc.narg(financing)::boolean)
  AND (sqlc.narg(min_area)::bigint IS NULL OR coalesce(l.area_private_dm2, l.area_total_dm2, l.area_land_dm2) >= sqlc.narg(min_area)::bigint)
  AND (sqlc.narg(max_area)::bigint IS NULL OR coalesce(l.area_private_dm2, l.area_total_dm2, l.area_land_dm2) <= sqlc.narg(max_area)::bigint)
  AND (sqlc.narg(min_bedrooms)::int IS NULL OR l.bedrooms >= sqlc.narg(min_bedrooms)::int)
  AND (sqlc.narg(min_lat)::float8 IS NULL OR (l.lat BETWEEN sqlc.narg(min_lat)::float8 AND sqlc.narg(max_lat)::float8
       AND l.lon BETWEEN sqlc.narg(min_lon)::float8 AND sqlc.narg(max_lon)::float8))
  AND (sqlc.narg(after_discount)::int IS NULL OR (l.discount_bp, l.id) < (sqlc.narg(after_discount)::int, sqlc.narg(after_id)::uuid))
ORDER BY l.discount_bp DESC, l.id DESC
LIMIT sqlc.arg(page_size);

-- Pontos do mapa: os mesmos filtros, só imóveis com localização.
-- name: SearchMapPoints :many
SELECT l.id, l.lat::float8 AS lat, l.lon::float8 AS lon, l.geo_precision, l.geo_radius_m,
       l.price_cents, l.discount_bp, l.property_type
FROM listings l
WHERE l.status = 'active' AND NOT l.hidden AND l.lat IS NOT NULL AND l.lon IS NOT NULL
  AND (sqlc.narg(uf)::text IS NULL OR l.uf = sqlc.narg(uf)::text)
  AND (sqlc.narg(city)::text IS NULL OR l.city = sqlc.narg(city)::text)
  AND (sqlc.narg(district)::text IS NULL OR l.district = sqlc.narg(district)::text)
  AND (sqlc.narg(types)::text[] IS NULL OR l.property_type = ANY(sqlc.narg(types)::text[]))
  AND (sqlc.narg(modes)::text[] IS NULL OR l.sale_mode = ANY(sqlc.narg(modes)::text[]))
  AND (sqlc.narg(min_price)::bigint IS NULL OR l.price_cents >= sqlc.narg(min_price)::bigint)
  AND (sqlc.narg(max_price)::bigint IS NULL OR l.price_cents <= sqlc.narg(max_price)::bigint)
  AND (sqlc.narg(min_discount)::int IS NULL OR l.discount_bp >= sqlc.narg(min_discount)::int)
  AND (sqlc.narg(financing)::boolean IS NULL OR l.accepts_financing = sqlc.narg(financing)::boolean)
  AND (sqlc.narg(min_area)::bigint IS NULL OR coalesce(l.area_private_dm2, l.area_total_dm2, l.area_land_dm2) >= sqlc.narg(min_area)::bigint)
  AND (sqlc.narg(max_area)::bigint IS NULL OR coalesce(l.area_private_dm2, l.area_total_dm2, l.area_land_dm2) <= sqlc.narg(max_area)::bigint)
  AND (sqlc.narg(min_bedrooms)::int IS NULL OR l.bedrooms >= sqlc.narg(min_bedrooms)::int);

-- Cidades e bairros com imóveis ativos, por trigramas sobre o texto sem acento e em
-- minúsculas. "sao joze" acha São José.
-- name: SearchPlaces :many
SELECT kind::text AS kind, uf, city, district, ibge_name::text AS ibge_name, listings::int AS listings
FROM (
    SELECT 'city' AS kind, l.uf, l.city, ''::text AS district, coalesce(max(c.name), '') AS ibge_name,
           count(*) AS listings, similarity(lower(immutable_unaccent(l.city)), lower(immutable_unaccent(sqlc.arg(q)::text))) AS score
    FROM listings l
    LEFT JOIN cities c ON c.ibge_code = l.city_ibge
    WHERE l.status = 'active' AND NOT l.hidden
      AND lower(immutable_unaccent(l.city)) % lower(immutable_unaccent(sqlc.arg(q)::text))
    GROUP BY l.uf, l.city
    UNION ALL
    SELECT 'district' AS kind, l.uf, l.city, l.district, coalesce(max(c.name), '') AS ibge_name,
           count(*) AS listings, similarity(lower(immutable_unaccent(l.district)), lower(immutable_unaccent(sqlc.arg(q)::text))) AS score
    FROM listings l
    LEFT JOIN cities c ON c.ibge_code = l.city_ibge
    WHERE l.status = 'active' AND NOT l.hidden AND l.district <> ''
      AND lower(immutable_unaccent(l.district)) % lower(immutable_unaccent(sqlc.arg(q)::text))
    GROUP BY l.uf, l.city, l.district
) places
ORDER BY score DESC, listings DESC, uf, city, district
LIMIT sqlc.arg(page_size);

-- Data da lista mais recente já aplicada: vai no rodapé de toda tela.
-- name: GetLatestListDate :one
SELECT list_generated_on FROM source_files WHERE applied_at IS NOT NULL
ORDER BY list_generated_on DESC LIMIT 1;

-- Detalhe de imóveis por ID, em qualquer situação (ativo, ausente ou fora da lista), para o
-- app mostrar o que foi salvo mesmo depois de sair da lista. Ocultos não aparecem.
-- name: GetListingsByIDs :many
SELECT l.id, l.caixa_id, l.uf, l.city, l.district, l.city_ibge, coalesce(c.name, '')::text AS city_name,
       l.address, l.description, l.price_cents, l.appraisal_cents, l.discount_bp, l.accepts_financing,
       l.property_type, l.area_total_dm2, l.area_private_dm2, l.area_land_dm2, l.bedrooms, l.parking_spots,
       l.sale_mode, l.sale_mode_text, l.first_seen_on, l.last_seen_on, l.from_initial_load, l.status,
       l.missing_since, l.removed_on, l.lat, l.lon, l.geo_precision, l.geo_radius_m, l.geo_matched_address,
       l.census_sector, l.address_count, l.source_url,
       EXISTS (SELECT 1 FROM listing_events e WHERE e.listing_id = l.id AND e.kind = 'price_down'
               AND e.list_generated_on >= sqlc.arg(recent_since)::date) AS price_dropped
FROM listings l
LEFT JOIN cities c ON c.ibge_code = l.city_ibge
WHERE l.id = ANY(sqlc.arg(ids)::uuid[]) AND NOT l.hidden;

-- name: ListingExists :one
SELECT EXISTS (SELECT 1 FROM listings WHERE id = $1 AND NOT hidden);

-- Preço, desconto e modalidade a cada mudança, do mais antigo para o mais novo.
-- name: GetListingHistory :many
SELECT list_generated_on, price_cents, discount_bp, sale_mode
FROM listing_history WHERE listing_id = $1
ORDER BY list_generated_on;

-- name: GetListingEvents :many
SELECT kind, list_generated_on, detail, from_initial_load
FROM listing_events WHERE listing_id = $1
ORDER BY list_generated_on, id;

-- Feed de mudanças para o app, na ordem em que foram gravadas. Só entram eventos gravados há
-- mais de um minuto: uma aplicação de arquivo ainda aberta não deixa buraco no feed.
-- name: GetEventsAfter :many
SELECT e.id, e.listing_id, e.kind, e.list_generated_on, e.detail, e.from_initial_load, e.created_at
FROM listing_events e
JOIN listings l ON l.id = e.listing_id
WHERE e.id > sqlc.arg(after_id) AND e.created_at < now() - interval '1 minute' AND NOT l.hidden
ORDER BY e.id
LIMIT sqlc.arg(page_size);
