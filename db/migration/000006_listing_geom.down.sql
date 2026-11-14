DROP INDEX IF EXISTS listings_visible_geom_idx;
ALTER TABLE listings DROP COLUMN IF EXISTS geom;
