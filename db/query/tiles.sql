-- Tiles vetoriais do mapa (Mapbox Vector Tile), gerados pelo PostGIS. Mesmos filtros da busca.
-- O tile cobre a área z/x/y; um imóvel entra no tile em que está (sem margem), para a
-- contagem dos grupos não repetir imóveis entre tiles vizinhos.

-- Imóveis um a um (zoom de perto). exact vem das precisões que o domínio considera ponto.
-- name: ListingsTile :one
WITH bounds AS (
    SELECT ST_TileEnvelope(sqlc.arg(z)::int, sqlc.arg(x)::int, sqlc.arg(y)::int) AS b
), features AS (
    SELECT ST_AsMVTGeom(ST_Transform(l.geom, 3857), bounds.b, 4096, 64, true) AS geom,
           l.id::text AS id, l.price_cents, l.discount_bp, l.property_type, l.geo_precision AS precision,
           l.geo_radius_m AS radius_m, l.geo_precision = ANY(sqlc.arg(exact_precisions)::text[]) AS exact
    FROM listings l, bounds
    WHERE l.status = 'active' AND NOT l.hidden AND l.geom && ST_Transform(bounds.b, 4326)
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
)
SELECT coalesce((SELECT ST_AsMVT(features, 'listings', 4096, 'geom') FROM features), ''::bytea)::bytea AS tile;

-- Grupos (zoom de longe): imóveis somados numa grade de cell_m metros; o ponto do grupo é o
-- centro dos imóveis da célula.
-- name: ClustersTile :one
WITH bounds AS (
    SELECT ST_TileEnvelope(sqlc.arg(z)::int, sqlc.arg(x)::int, sqlc.arg(y)::int) AS b
), points AS (
    SELECT ST_Transform(l.geom, 3857) AS g
    FROM listings l, bounds
    WHERE l.status = 'active' AND NOT l.hidden AND l.geom && ST_Transform(bounds.b, 4326)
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
), cells AS (
    SELECT count(*)::int AS count, ST_Centroid(ST_Collect(g)) AS g
    FROM points
    GROUP BY ST_SnapToGrid(g, sqlc.arg(cell_m)::float8)
), features AS (
    SELECT ST_AsMVTGeom(cells.g, bounds.b, 4096, 64, true) AS geom, cells.count
    FROM cells, bounds
)
SELECT coalesce((SELECT ST_AsMVT(features, 'clusters', 4096, 'geom') FROM features), ''::bytea)::bytea AS tile;
