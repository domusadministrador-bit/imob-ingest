DROP TABLE IF EXISTS saved_listings;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS memberships;
DROP TABLE IF EXISTS orgs;
DROP TABLE IF EXISTS login_codes;
DROP TABLE IF EXISTS users;

-- O papel imob_app é do cluster e pode ter permissões em outros bancos; aqui só saem as
-- permissões deste banco.
DO $$
BEGIN
    IF EXISTS (SELECT FROM pg_roles WHERE rolname = 'imob_app') THEN
        REVOKE ALL ON SCHEMA public FROM imob_app;
        REVOKE ALL ON listings, cities FROM imob_app;
    END IF;
END
$$;
