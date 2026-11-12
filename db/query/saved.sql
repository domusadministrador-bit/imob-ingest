-- Imóveis salvos de uma organização. Rodam com SET LOCAL ROLE imob_app e app.org_id
-- (Row Level Security); o filtro por org_id fica explícito também.

-- name: ListSavedListings :many
SELECT s.listing_id, s.created_at AS saved_at,
       l.caixa_id, l.uf, l.city, coalesce(c.name, '')::text AS city_name, l.district, l.price_cents, l.appraisal_cents, l.discount_bp,
       l.property_type, l.sale_mode, l.accepts_financing, l.area_private_dm2, l.area_total_dm2, l.bedrooms,
       l.status, l.missing_since, l.removed_on, l.source_url, l.lat, l.lon, l.geo_precision
FROM saved_listings s
JOIN listings l ON l.id = s.listing_id
LEFT JOIN cities c ON c.ibge_code = l.city_ibge
WHERE s.org_id = $1
ORDER BY s.created_at DESC, s.id;

-- name: ListingIsVisible :one
SELECT EXISTS (SELECT 1 FROM listings WHERE id = $1 AND NOT hidden);

-- name: SaveListing :exec
INSERT INTO saved_listings (org_id, listing_id, added_by) VALUES ($1, $2, $3)
ON CONFLICT (org_id, listing_id) DO NOTHING;

-- name: UnsaveListing :execrows
DELETE FROM saved_listings WHERE org_id = $1 AND listing_id = $2;
