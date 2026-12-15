-- Preserve a separate break-glass administrator credential, then remove
-- cluster-wide privileges from the app/backup role. The app keeps ownership of
-- its database because it applies numbered schema migrations at startup.
\getenv admin_password POSTGRES_ADMIN_PASSWORD
CREATE ROLE ticket_admin WITH LOGIN SUPERUSER PASSWORD :'admin_password';
ALTER ROLE ticket_app WITH NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS;
