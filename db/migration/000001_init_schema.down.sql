DROP TABLE IF EXISTS probe_requests;
DROP TABLE IF EXISTS source_files;
DROP TABLE IF EXISTS collection_runs;
DROP FUNCTION IF EXISTS immutable_unaccent(text);

-- As extensões ficam. postgis é criada pela própria imagem do banco e tem dependentes;
-- as outras duas são inofensivas e voltam sem erro graças ao IF NOT EXISTS.
