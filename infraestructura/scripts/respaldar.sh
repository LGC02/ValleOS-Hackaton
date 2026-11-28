#!/usr/bin/env bash
set -euo pipefail
umask 077
# Configure PGHOST PGPORT PGUSER PGDATABASE y un archivo ~/.pgpass con modo 600.
: "${PGDATABASE:?Defina PGDATABASE de la base silpan}"
[[ "$PGDATABASE" == silpan ]] || { echo 'Solo se permite respaldar silpan'; exit 1; }
out="silpan-$(date -u +%Y%m%dT%H%M%SZ).dump"
pg_dump --format=custom --file="$out"
echo "Respaldo: $out"
