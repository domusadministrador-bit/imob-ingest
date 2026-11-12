-- Catálogo: imóveis, histórico de preço e eventos (docs/03-arquitetura.md, seção 5.1).
-- As regras de comparação entre dias estão em docs/04-dados-caixa.md, seção 4.

CREATE TABLE listings (
    id                uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    -- Número do imóvel tirado do link da lista. Texto: há IDs de 5, 8 e 13 dígitos.
    caixa_id          text        NOT NULL UNIQUE CHECK (caixa_id ~ '^[0-9]+$'),
    uf                text        NOT NULL CHECK (uf ~ '^[A-Z]{2}$'),
    city              text        NOT NULL,
    district          text        NOT NULL,
    address           text        NOT NULL,
    -- Nulo quando o nome da cidade na lista não casa com nenhum município do IBGE.
    city_ibge         integer     REFERENCES cities (ibge_code),
    price_cents       bigint      NOT NULL CHECK (price_cents >= 0),
    appraisal_cents   bigint      NOT NULL CHECK (appraisal_cents >= 0),
    -- Centésimos de ponto percentual: 60,39% = 6039.
    discount_bp       integer     NOT NULL,
    accepts_financing boolean     NOT NULL,
    description       text        NOT NULL,
    property_type     text        NOT NULL CHECK (property_type IN ('house', 'apartment', 'land', 'commercial', 'other')),
    -- Áreas em dm² (52,01 m² = 5201). Nulas quando a lista traz 0,00.
    area_total_dm2    bigint,
    area_private_dm2  bigint,
    area_land_dm2     bigint,
    bedrooms          integer,
    parking_spots     integer,
    sale_mode         text        NOT NULL CHECK (sale_mode IN ('direct_online', 'online', 'sfi_auction', 'open_bid', 'other')),
    -- O texto da modalidade como veio na lista.
    sale_mode_text    text        NOT NULL,
    source_url        text        NOT NULL,
    -- Colunas da lista que o leitor não conhece.
    extra             jsonb,
    -- Datas de geração da lista, não do relógio.
    first_seen_on     date        NOT NULL,
    last_seen_on      date        NOT NULL,
    -- Já estava na lista na primeira coleta da UF: a entrada real é desconhecida.
    from_initial_load boolean     NOT NULL,
    status            text        NOT NULL CHECK (status IN ('active', 'missing', 'removed')),
    missing_since     date,
    removed_on        date,
    hidden            boolean     NOT NULL DEFAULT false,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX listings_uf_status_idx ON listings (uf, status);

-- Uma linha na primeira aparição e a cada mudança de preço, desconto ou modalidade.
CREATE TABLE listing_history (
    listing_id        uuid    NOT NULL REFERENCES listings (id),
    list_generated_on date    NOT NULL,
    price_cents       bigint  NOT NULL,
    discount_bp       integer NOT NULL,
    sale_mode         text    NOT NULL,
    PRIMARY KEY (listing_id, list_generated_on)
);

CREATE TABLE listing_events (
    id                bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    listing_id        uuid        NOT NULL REFERENCES listings (id),
    kind              text        NOT NULL CHECK (kind IN ('new', 'price_down', 'price_up', 'mode_changed', 'missing', 'removed', 'returned')),
    detail            jsonb       NOT NULL DEFAULT '{}',
    list_generated_on date        NOT NULL,
    -- Copia o valor do imóvel: o Relógio separa entradas observadas das desconhecidas.
    from_initial_load boolean     NOT NULL,
    created_at        timestamptz NOT NULL DEFAULT now(),
    -- Rede de segurança: reaplicar o mesmo arquivo não duplica eventos.
    UNIQUE (listing_id, kind, list_generated_on)
);
CREATE INDEX listing_events_date_kind_idx ON listing_events (list_generated_on, kind);

-- Arquivos brutos: quantos imóveis válidos, quando foram coletados e quando foram aplicados.
ALTER TABLE source_files
    ADD COLUMN rows         integer,
    ADD COLUMN collected_at timestamptz,
    ADD COLUMN applied_at   timestamptz;
CREATE INDEX source_files_uf_date_idx ON source_files (uf, list_generated_on);
