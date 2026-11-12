-- Contas e imóveis salvos (Etapa 4, primeira parte; docs/03-arquitetura.md, seções 5.5 e 5.6).
--
-- O tenant é a organização: todo cadastro cria uma organização pessoal de um membro.

CREATE TABLE users (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    email      text        NOT NULL UNIQUE CHECK (email = lower(email) AND email LIKE '%_@_%'),
    name       text,
    google_sub text        UNIQUE,
    is_staff   boolean     NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Código de 6 dígitos por e-mail: 15 minutos, uso único, só o hash fica no banco.
CREATE TABLE login_codes (
    id         bigint      GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email      text        NOT NULL,
    code_hash  text        NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at    timestamptz,
    attempts   integer     NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX login_codes_email_idx ON login_codes (email, created_at DESC);

CREATE TABLE orgs (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    kind       text        NOT NULL CHECK (kind IN ('personal', 'agency')),
    name       text        NOT NULL,
    creci      text,
    city       text,
    uf         text,
    created_by uuid        NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE memberships (
    org_id     uuid        NOT NULL REFERENCES orgs (id) ON DELETE CASCADE,
    user_id    uuid        NOT NULL REFERENCES users (id),
    role       text        NOT NULL CHECK (role IN ('owner', 'admin', 'member')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, user_id)
);
CREATE INDEX memberships_user_idx ON memberships (user_id);

CREATE TABLE saved_listings (
    id                 uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id             uuid        NOT NULL REFERENCES orgs (id) ON DELETE CASCADE,
    listing_id         uuid        NOT NULL REFERENCES listings (id),
    status             text        NOT NULL DEFAULT 'watching'
        CHECK (status IN ('watching', 'analyzing', 'bid_sent', 'bought', 'discarded')),
    target_price_cents bigint      CHECK (target_price_cents > 0),
    added_by           uuid        NOT NULL REFERENCES users (id),
    assignee_id        uuid        REFERENCES users (id),
    created_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (org_id, listing_id)
);

-- Sessões do scs (formato do pgxstore).
CREATE TABLE sessions (
    token  text        PRIMARY KEY,
    data   bytea       NOT NULL,
    expiry timestamptz NOT NULL
);
CREATE INDEX sessions_expiry_idx ON sessions (expiry);

-- Isolamento por organização (seção 5.6). As consultas de organização rodam numa transação
-- com SET LOCAL ROLE imob_app e SET LOCAL app.org_id. O papel não é superusuário nem tem
-- BYPASSRLS, então a política vale mesmo que uma consulta esqueça o filtro por org_id.
-- O papel é do cluster inteiro: pode já existir (outro banco, migração refeita).
DO $$
BEGIN
    CREATE ROLE imob_app NOLOGIN NOBYPASSRLS;
EXCEPTION WHEN duplicate_object THEN
    NULL;
END
$$;

GRANT USAGE ON SCHEMA public TO imob_app;
GRANT SELECT ON listings, cities TO imob_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON saved_listings TO imob_app;

ALTER TABLE saved_listings ENABLE ROW LEVEL SECURITY;
ALTER TABLE saved_listings FORCE ROW LEVEL SECURITY;
-- Sem app.org_id definido, current_setting falha: sem escopo, nenhuma linha.
CREATE POLICY saved_listings_org ON saved_listings
    USING (org_id = current_setting('app.org_id')::uuid)
    WITH CHECK (org_id = current_setting('app.org_id')::uuid);
