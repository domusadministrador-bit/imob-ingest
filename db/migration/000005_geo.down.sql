DROP TABLE IF EXISTS geocode_jobs;

DROP INDEX IF EXISTS listings_district_trgm_idx;
DROP INDEX IF EXISTS listings_city_trgm_idx;
DROP INDEX IF EXISTS listings_active_lat_lon_idx;
DROP INDEX IF EXISTS listings_building_key_idx;
ALTER TABLE listings
    DROP COLUMN IF EXISTS building_key,
    DROP COLUMN IF EXISTS address_count,
    DROP COLUMN IF EXISTS census_sector,
    DROP COLUMN IF EXISTS geo_found,
    DROP COLUMN IF EXISTS geo_matched_address,
    DROP COLUMN IF EXISTS geo_radius_m,
    DROP COLUMN IF EXISTS geo_precision,
    DROP COLUMN IF EXISTS lon,
    DROP COLUMN IF EXISTS lat;
