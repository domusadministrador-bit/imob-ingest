-- Localização como geometria do PostGIS, calculada a partir de lat e lon, para os tiles
-- vetoriais do mapa (ST_AsMVT) e os cruzamentos espaciais da Etapa 3. WGS 84 (4326): o
-- geocodebr devolve SIRGAS 2000, que difere menos de um metro.
ALTER TABLE listings
    ADD COLUMN geom geometry(Point, 4326) GENERATED ALWAYS AS (
        CASE WHEN lat IS NOT NULL AND lon IS NOT NULL THEN ST_SetSRID(ST_MakePoint(lon, lat), 4326) END
    ) STORED;

CREATE INDEX listings_visible_geom_idx ON listings USING gist (geom) WHERE status = 'active' AND NOT hidden;
