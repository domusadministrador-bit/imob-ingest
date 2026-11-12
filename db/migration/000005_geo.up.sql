-- Localização dos imóveis (Etapa 2; docs/04-dados-caixa.md, seção 6.1).
--
-- Coordenadas como lat/lon, em SIRGAS 2000 (o que o geocodebr devolve; difere do WGS 84
-- em menos de um metro). A geometria PostGIS é montada na consulta quando precisar,
-- como no cruzamento com as camadas de risco da Etapa 3.

ALTER TABLE listings
    ADD COLUMN lat                 double precision,
    ADD COLUMN lon                 double precision,
    ADD COLUMN geo_precision       text    NOT NULL DEFAULT 'none'
        CHECK (geo_precision IN ('number', 'number_approx', 'street', 'district', 'city', 'none')),
    -- Incerteza estimada da posição, em metros (desvio_metros do geocodebr).
    ADD COLUMN geo_radius_m        integer,
    ADD COLUMN geo_matched_address text,
    -- Falso quando o cadastro do IBGE não confirma nem a rua.
    ADD COLUMN geo_found           boolean NOT NULL DEFAULT false,
    ADD COLUMN census_sector       text,
    -- Endereços no mesmo número, segundo o cadastro (contagem_cnefe).
    ADD COLUMN address_count       integer,
    -- Município + logradouro normalizado + número; nulo sem número (Radar do Prédio).
    ADD COLUMN building_key        text;

CREATE INDEX listings_building_key_idx ON listings (building_key) WHERE building_key IS NOT NULL;
CREATE INDEX listings_active_lat_lon_idx ON listings (lat, lon) WHERE status = 'active';
-- Busca tolerante de cidade e bairro (GET /places).
CREATE INDEX listings_city_trgm_idx ON listings USING gin (lower(immutable_unaccent(city)) gin_trgm_ops);
CREATE INDEX listings_district_trgm_idx ON listings USING gin (lower(immutable_unaccent(district)) gin_trgm_ops);

-- Fila do geocodificador. O contêiner Python (workers-py/geocode) só lê e grava aqui;
-- o worker Go cria as tarefas e aplica os resultados em listings.
CREATE TABLE geocode_jobs (
    listing_id uuid        PRIMARY KEY REFERENCES listings (id),
    -- {logradouro, numero, localidade, municipio, estado}
    input      jsonb       NOT NULL,
    input_hash text        NOT NULL,
    status     text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'done', 'failed')),
    -- {lat, lon, precisao, desvio_metros, endereco_encontrado, cod_setor, contagem_cnefe, tipo_resultado}
    result     jsonb,
    error      text,
    attempts   integer     NOT NULL DEFAULT 0,
    queued_at  timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    applied_at timestamptz
);
CREATE INDEX geocode_jobs_pending_idx ON geocode_jobs (queued_at) WHERE status = 'pending';
CREATE INDEX geocode_jobs_to_apply_idx ON geocode_jobs (updated_at)
    WHERE status IN ('done', 'failed') AND applied_at IS NULL;
