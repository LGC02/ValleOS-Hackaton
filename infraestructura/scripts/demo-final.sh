#!/usr/bin/env bash
# Ejecutar desde el repo. No elimina bases ni detiene procesos ajenos.
set -euo pipefail
cd "$(dirname "$0")/../.."
cmd=${1:-ayuda}
case "$cmd" in
 preparar)
  test -f .env || { echo 'Falta .env'; exit 1; }
  if [[ -e .env.demo ]]; then echo 'Ya existe .env.demo; no se reemplaza.'; exit 1; fi
  sudo -v
  existe=$(sudo -u postgres psql -XAt -d postgres -c "SELECT count(*) FROM pg_database WHERE datname='silpan_demo'")
  [[ "$existe" == 0 ]] || { echo 'silpan_demo ya existe; no se borra ni se reinicia.'; exit 1; }
  n=$(sudo -u postgres psql -XAt -d silpan -c "SELECT count(*) FROM usuarios WHERE usuario=rol AND activo AND rol IN ('administrador','cajero','mesero','cocina','barra')")
  [[ "$n" == 5 ]] || { echo 'Se requieren las cinco cuentas demo originales activas en silpan.'; exit 1; }
  read -rsp 'Contraseña silpan_owner: ' PGPASSWORD; echo; export PGPASSWORD
  psql -XAt -h 127.0.0.1 -U silpan_owner -d silpan -c 'SELECT 1' >/dev/null
  sudo -u postgres createdb -O silpan_owner silpan_demo
  sudo -u postgres psql -X -v ON_ERROR_STOP=1 -d postgres -c 'REVOKE CONNECT ON DATABASE silpan_demo FROM PUBLIC; GRANT CONNECT ON DATABASE silpan_demo TO silpan_app;'
  DATABASE_URL='host=127.0.0.1 port=5432 dbname=silpan_demo user=silpan_owner sslmode=disable connect_timeout=5' GRANT_APP_ROLE=silpan_app ./dist/migrar
  unset PGPASSWORD
  # Copiar únicamente las cinco cuentas de demo (hashes, nunca contraseñas ni sesiones).
  sudo -u postgres psql -Xq -v ON_ERROR_STOP=1 -d silpan -c "COPY (SELECT id,usuario,nombre,rol,password_hash,activo,creado FROM usuarios WHERE usuario=rol AND activo AND rol IN ('administrador','cajero','mesero','cocina','barra')) TO STDOUT" | sudo -u postgres psql -Xq -v ON_ERROR_STOP=1 -d silpan_demo -c 'COPY usuarios(id,usuario,nombre,rol,password_hash,activo,creado) FROM STDIN'
  umask 077
  cp .env .env.demo
  printf '\n# Configuración de demostración aislada\nDATABASE_URL=%q\nHTTP_ADDRS=%q\nQR_SIMULADO=true\n' 'host=127.0.0.1 port=5432 dbname=silpan_demo user=silpan_app sslmode=disable connect_timeout=5' '127.0.0.1:8080' >> .env.demo
  chmod 600 .env.demo
  echo 'Base silpan_demo creada con inventario inicial y cinco cuentas. silpan intacta.'
  ;;
 ia)
  f=${2:-.env.demo}; [[ "$f" == .env || "$f" == .env.demo ]] && [[ -f "$f" ]] || { echo 'Configure .env o .env.demo'; exit 1; }
  read -rp 'URL base HTTPS compatible con OpenAI (sin /chat/completions): ' base
  [[ "$base" == https://* ]] || { echo 'Se requiere HTTPS'; exit 1; }
  read -rp 'Modelo habilitado en tu cuenta API: ' model
  read -rsp 'Clave API: ' key; echo
  [[ -n "$model" && -n "$key" ]] || { echo 'Modelo y clave obligatorios'; exit 1; }
  chmod 600 "$f"
  printf '\n# Configuración IA\nIA_HABILITADA=true\nIA_BASE_URL=%q\nIA_MODELO=%q\nIA_API_KEY=%q\nIA_TIMEOUT=45s\n' "$base" "$model" "$key" >> "$f"
  unset key; echo 'Configurado; reinicie backend y compruebe respuesta real.'
  ;;
 iniciar)
  f=${2:-.env.demo}; [[ "$f" == .env || "$f" == .env.demo ]] && [[ -f "$f" ]] || { echo 'Falta archivo de configuración'; exit 1; }
  for p in 8080 5173; do
    if [[ -n $(ss -H -ltn "sport = :$p") ]]; then echo "Puerto $p ocupado. Detenga su servidor anterior con Ctrl+C; no se mata ningún proceso."; exit 1; fi
  done
  set -a; source "./$f"; set +a
  export QR_SIMULADO=true HTTP_ADDRS=127.0.0.1:8080
  read -rsp 'Contraseña silpan_app: ' PGPASSWORD; echo; export PGPASSWORD
  b=''; w=''; l=''
  limpiar(){ for p in "$l" "$w" "$b"; do if [[ -n "$p" ]]; then kill "$p" 2>/dev/null || true; fi; done; wait 2>/dev/null || true; }
  trap limpiar EXIT; trap 'exit 130' INT; trap 'exit 143' TERM
  ./dist/silpancheria-servidor-linux-amd64 & b=$!
  for i in {1..30}; do if curl -fsS --max-time 2 http://127.0.0.1:8080/ready >/dev/null 2>&1; then break; fi; kill -0 "$b" 2>/dev/null || exit 1; sleep 1; done
  curl -fsS --max-time 3 http://127.0.0.1:8080/ready; echo
  unset PGPASSWORD IA_API_KEY DATABASE_URL
  ./dist/valleos-web -addr 127.0.0.1:5173 & w=$!
  if ip -4 addr show ap0 2>/dev/null | grep -q '10\.42\.0\.1/'; then ./dist/valleos-web -addr 10.42.0.1:5173 & l=$!; fi
  echo 'Web: http://127.0.0.1:5173 | QR: /qr-demo.html | IA: /ia-final.html'
  echo 'Conserve esta terminal. Si ya existe un túnel público, no lo cierre.'
  wait -n "$b" "$w"
  ;;
 publicar)
  curl -fsS --max-time 5 http://127.0.0.1:5173/ready >/dev/null
  command -v cloudflared >/dev/null || { echo 'cloudflared no instalado'; exit 1; }
  exec cloudflared tunnel --url http://127.0.0.1:5173
  ;;
 *) echo 'Uso: demo-final.sh preparar | ia [.env.demo|.env] | iniciar [.env.demo|.env] | publicar';;
esac
