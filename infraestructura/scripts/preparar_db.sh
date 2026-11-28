#!/usr/bin/env bash
# Crea únicamente roles y base nuevos. Nunca elimina ni modifica otros proyectos.
set -euo pipefail
for cmd in psql sudo; do command -v "$cmd" >/dev/null; done
existing=$(sudo -u postgres psql -X -At -v ON_ERROR_STOP=1 -d postgres -c "SELECT (EXISTS (SELECT 1 FROM pg_roles WHERE rolname IN ('silpan_owner','silpan_app')) OR EXISTS (SELECT 1 FROM pg_database WHERE datname='silpan'))::int")
if [[ "$existing" != 0 ]]; then echo 'Ya existe alguno de los roles o la base silpan; detengo sin modificar nada. Consulte README.' >&2; exit 1; fi
sudo -u postgres psql -X -v ON_ERROR_STOP=1 -d postgres <<'SQL'
CREATE ROLE silpan_owner LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE;
CREATE ROLE silpan_app LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE;
CREATE DATABASE silpan OWNER silpan_owner;
REVOKE CONNECT ON DATABASE silpan FROM PUBLIC;
GRANT CONNECT ON DATABASE silpan TO silpan_app;
SQL
echo 'Defina una contraseña distinta para cada rol (entrada interactiva de psql).'
sudo -u postgres psql -X -d postgres -c '\password silpan_owner'
sudo -u postgres psql -X -d postgres -c '\password silpan_app'
echo 'Base creada. Ejecute las migraciones como silpan_owner y GRANT_APP_ROLE=silpan_app según README.'
