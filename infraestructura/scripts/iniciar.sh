#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
if [[ ! -f .env ]]; then echo 'Cree .env a partir de .env.example' >&2; exit 1; fi
set -a
source ./.env
set +a
exec ./dist/silpancheria-servidor-linux-amd64
