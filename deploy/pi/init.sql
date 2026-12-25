-- Local peer auth maps the Core container's uid 65534 to Alpine's nobody.
-- New installs create POSTGRES_DB=wumode. Existing volumes keep witchup until
-- the operator rename documented in MIGRATE.md.
CREATE ROLE nobody LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE;
REVOKE ALL ON DATABASE wumode FROM PUBLIC;
GRANT CONNECT ON DATABASE wumode TO nobody;
REVOKE ALL ON SCHEMA public FROM PUBLIC;
GRANT USAGE, CREATE ON SCHEMA public TO nobody;
