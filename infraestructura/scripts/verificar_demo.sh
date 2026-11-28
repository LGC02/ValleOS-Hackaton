#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../../backend"
if [[ -z "${SILPAN_TEST_DATABASE_URL:-}" ]]; then echo 'Defina SILPAN_TEST_DATABASE_URL hacia una base vacía terminada en _test. No se borra ninguna base.' >&2; exit 1; fi
go test -count=1 -v ./internal/aplicacion -run '^TestPostgresEscenario$'
