#!/usr/bin/env bash
set -euo pipefail
for c in go gcc pkg-config make psql; do command -v "$c" || { echo "Falta $c" >&2; exit 1; }; done
go version
pkg-config --modversion libpq
/sbin/ldconfig -p | grep -F 'libargon2.so.1' || { echo 'Falta libargon2-1'; exit 1; }
pg_isready -h 127.0.0.1 -p 5432 || { echo 'PostgreSQL no responde'; exit 1; }
