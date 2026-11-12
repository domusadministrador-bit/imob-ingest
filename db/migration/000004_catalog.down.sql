DROP INDEX IF EXISTS source_files_uf_date_idx;
ALTER TABLE source_files
    DROP COLUMN IF EXISTS applied_at,
    DROP COLUMN IF EXISTS collected_at,
    DROP COLUMN IF EXISTS rows;

DROP TABLE IF EXISTS listing_events;
DROP TABLE IF EXISTS listing_history;
DROP TABLE IF EXISTS listings;
