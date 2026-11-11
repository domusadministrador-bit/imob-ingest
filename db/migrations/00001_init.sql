-- Fundação do banco: extensões, a função de texto sem acento e as tabelas da coleta e
-- do teste de viabilidade (docs/03-arquitetura.md, seção 5.1; docs/04-dados-caixa.md, seção 5).

-- +goose Up

CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS unaccent;

-- unaccent() é STABLE, porque depende do dicionário em uso, e por isso não entra em índice
-- nem em coluna gerada. Esta versão fixa o dicionário e pode ser marcada IMMUTABLE.
CREATE FUNCTION immutable_unaccent(input text) RETURNS text
    LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT
    RETURN public.unaccent('public.unaccent'::regdictionary, input);

-- Uma tentativa de coleta de uma UF. Preenchida a partir da Etapa 1.
CREATE TABLE collection_runs (
    id                bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    uf                text        NOT NULL CHECK (uf ~ '^[A-Z]{2}$'),
    started_at        timestamptz NOT NULL,
    finished_at       timestamptz,
    status            text        NOT NULL CHECK (status IN ('ok', 'unchanged', 'failed', 'blocked')),
    http_status       integer,
    bytes             bigint,
    file_sha256       text CHECK (file_sha256 ~ '^[0-9a-f]{64}$'),
    list_generated_on date,
    rows              integer,
    error             text,
    is_initial_load   boolean     NOT NULL DEFAULT false
);
CREATE INDEX collection_runs_uf_started_at_idx ON collection_runs (uf, started_at DESC);

-- O arquivo bruto de cada coleta aceita. NUNCA apagar: é a matéria-prima do Relógio.
CREATE TABLE source_files (
    sha256            text        PRIMARY KEY CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    uf                text        NOT NULL CHECK (uf ~ '^[A-Z]{2}$'),
    list_generated_on date        NOT NULL,
    path              text        NOT NULL UNIQUE,
    bytes             bigint      NOT NULL CHECK (bytes > 0),
    created_at        timestamptz NOT NULL DEFAULT now()
);

-- Uma requisição do teste de viabilidade de 7 dias (app probe).
CREATE TABLE probe_requests (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    requested_at timestamptz NOT NULL,
    uf           text        NOT NULL CHECK (uf ~ '^[A-Z]{2}$'),
    url          text        NOT NULL,
    -- IP público do servidor, informado pelo operador em PROBE_SOURCE_IP.
    source_ip    inet,
    -- Nulo quando não houve resposta (erro de rede, tempo esgotado).
    http_status  integer,
    bytes        bigint      NOT NULL DEFAULT 0 CHECK (bytes >= 0),
    content_type text,
    blocked      boolean     NOT NULL,
    -- Verdadeiro quando veio uma lista aceita pela validação. Base da taxa de sucesso.
    valid        boolean     NOT NULL,
    latency_ms   integer     NOT NULL CHECK (latency_ms >= 0),
    error        text,
    CHECK (NOT (blocked AND valid))
);
CREATE INDEX probe_requests_requested_at_idx ON probe_requests (requested_at);
CREATE INDEX probe_requests_blocked_idx ON probe_requests (requested_at DESC) WHERE blocked;

-- +goose Down

DROP TABLE probe_requests;
DROP TABLE source_files;
DROP TABLE collection_runs;
DROP FUNCTION immutable_unaccent(text);
-- As extensões ficam. postgis é criada pela própria imagem do banco e tem dependentes;
-- as outras duas são inofensivas e voltam sem erro graças ao IF NOT EXISTS.
