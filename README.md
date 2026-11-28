# Silpanchería El Valle — backend v0.1.0

Hackathon Cochabamba 2026. Núcleo para pedidos, comandas, inventario, costos y apoyo a decisiones. **ValleOS es una aplicación exclusivamente web responsive para celulares y computadoras.** El frontend V1 se encuentra en `frontend/`; usa HTML, CSS y JavaScript y un proxy Go hacia la API. APK y aplicaciones de escritorio nativas quedan fuera del alcance.

## 1. Dependencias e instalación (Debian amd64)
Desde la carpeta descomprimida:

```bash
bash infraestructura/scripts/comprobar.sh
```

Si faltan dependencias, instale solo las necesarias:

```bash
sudo apt install build-essential pkg-config libpq-dev libargon2-1 postgresql-client make
```

Requiere Go 1.23+ y PostgreSQL local (previsto PostgreSQL 18). Por falta de red para descargar dependencias, v0.1 usa libpq mediante CGo, no pgxpool, y Argon2id mediante libargon2. No descarga módulos Go. Los binarios incluidos son Linux dinámicos (libpq5, libargon2-1 y libc compatible); se recomienda reconstruir en Debian:

```bash
make build
make test
```

No usar root salvo para tareas de administración explícitas. No se modifica hostapd, dnsmasq, NetworkManager, Tailscale ni bases ajenas.

## 2. Base y roles dedicados (una sola vez)

```bash
bash infraestructura/scripts/preparar_db.sh
```

Solicita sudo y contraseñas para `silpan_owner` y `silpan_app`. Si ya existe algún rol o base, se detiene sin modificar. Si se interrumpió la creación, inspeccionar los roles/base existentes antes de continuar manualmente. No borrar nada por defecto. El servidor no usa el superusuario postgres.

## 3. Migraciones y datos oficiales
En Bash, contraseña sin mostrarla:

```bash
read -rsp 'Contraseña silpan_owner: ' PGPASSWORD; echo
export PGPASSWORD
export DATABASE_URL='host=127.0.0.1 port=5432 dbname=silpan user=silpan_owner sslmode=disable connect_timeout=5'
GRANT_APP_ROLE=silpan_app ./dist/migrar
unset PGPASSWORD DATABASE_URL
```

Las dos migraciones se aplican una vez, transaccionalmente, e incluyen los datos oficiales. Si migró sin `GRANT_APP_ROLE`, repetir con esa variable aplica los permisos sin recargar. Mantener la base demo limpia hasta la presentación. Probar en una base separada.

## 4. Configuración y usuarios

```bash
cp -n .env.example .env
chmod 600 .env
nano .env
```

Reemplazar `REEMPLAZAR` por la contraseña de silpan_app. Si tiene caracteres especiales, utilizar URI con percent-encoding o PGPASSWORD y DSN sin contraseña. Para una prueba solo local, `HTTP_ADDRS='127.0.0.1:8080'`. Con ap0 activa, `HTTP_ADDRS='127.0.0.1:8080,10.42.0.1:8080'`. No usar 0.0.0.0 en Wi-Fi público. `.env` es un archivo local confiable que se carga con `source`; no ejecutar archivos .env de origen desconocido.

```bash
set -a; source .env; set +a
for rol in administrador cajero mesero cocina barra; do
  read -rsp "Contraseña (mínimo 12 caracteres) para $rol: " NUEVA_PASSWORD; echo
  export NUEVA_PASSWORD
  ./dist/crear_usuario -usuario "$rol" -nombre "Demo $rol" -rol "$rol" || break
  unset NUEVA_PASSWORD
done
unset NUEVA_PASSWORD DATABASE_URL IA_API_KEY
```

Las cuentas se crean una vez. No hay contraseñas operativas predeterminadas. Las contraseñas de los tests son fixtures exclusivamente.

## 5. Arrancar y comprobar

```bash
bash infraestructura/scripts/iniciar.sh
```

En otra terminal:

```bash
curl -fsS http://127.0.0.1:8080/health
curl -fsS http://127.0.0.1:8080/ready
curl -fsS http://10.42.0.1:8080/ready  # solo si ap0 está activa
```

Ctrl+C detiene el servidor. Verifica que PostgreSQL y las migraciones están disponibles. Si falla, revisar DSN, permisos y red. No necesita Internet para funciones locales. No expone PostgreSQL a los clientes. HTTP solo para demo privada con usuarios/datos ficticios; en producción usar HTTPS.

## 6. Prueba de integración en PostgreSQL real
Crear una base **nueva y vacía** con nombre terminado en `_test`. El test se niega a trabajar en otro nombre o si existe tabla usuarios. No borra ni resetea bases.

```bash
sudo -u postgres createdb -O silpan_owner silpan_test
read -rsp 'Contraseña silpan_owner: ' PGPASSWORD; echo
export PGPASSWORD
export SILPAN_TEST_DATABASE_URL='host=127.0.0.1 port=5432 dbname=silpan_test user=silpan_owner sslmode=disable connect_timeout=5'
make verify
unset PGPASSWORD SILPAN_TEST_DATABASE_URL
```

Crea esquema en la DB vacía, ejecuta los tres pedidos concurrentes y comprueba inventario, costos, roles, idempotencia y cobros. Para repetir, crear otra base vacía con sufijo `_test`. **Esta prueba no se ejecutó en el entorno de generación por falta de servidor PostgreSQL.** Consulte `docs/pruebas_aceptacion.md` para las pruebas ejecutadas.

## 7. Demostración por API (solo DB de demo)
Con el servidor arrancado y cuentas creadas. Requiere curl y Python 3.

```bash
read -rsp 'Contraseña administrador: ' PW; echo
TOKEN=$(printf '%s' "$PW" | python3 -c 'import json,sys; print(json.dumps({"usuario":"administrador","password":sys.stdin.read()}))' | curl -fsS -H 'Content-Type: application/json' --data-binary @- http://127.0.0.1:8080/api/v1/auth/login | python3 -c 'import json,sys; print(json.load(sys.stdin)["token"])')
unset PW
BASE=http://127.0.0.1:8080/api/v1
curl -fsS -H "Authorization: Bearer $TOKEN" "$BASE/menu"
curl -fsS -H "Authorization: Bearer $TOKEN" "$BASE/inventario"
curl -fsS -H "Authorization: Bearer $TOKEN" "$BASE/costos/productos"
```

Cuando corresponda al caso de demostración, cambiar carne de 48 a 56 Bs/kg (0.0560 Bs/g):

```bash
curl -fsS -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  -d '{"precio_unitario":"0.0560","observacion":"Aumento caso oficial"}' "$BASE/insumos/INS-01/precios"
```

Desde la raíz, registrar pedidos de demo en secuencia para obtener los números 101, 102, 103 en ese orden (la prueba de integración los envía concurrentemente):

```bash
for i in 0 1 2; do
  python3 -c 'import json,sys; print(json.dumps(json.load(open("datos/evaluacion/escenario.json"))["pedidos"][int(sys.argv[1])]))' "$i" | \
    curl -fsS -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' --data-binary @- "$BASE/pedidos" || break
done
curl -fsS -H "Authorization: Bearer $TOKEN" "$BASE/inventario/alertas"
curl -fsS -H "Authorization: Bearer $TOKEN" "$BASE/costos/productos"
curl -fsS -H "Authorization: Bearer $TOKEN" -X POST "$BASE/analisis/comparar"
```

No repetir con nuevos UUID ni consumir stock de la base que se va a presentar. Bs 504 representa pedidos, no dinero cobrado. `reportes/ventas` separa ambos. Cocina/barra: iniciar sesión con su propio rol, GET `/comandas`, PATCH `/comandas/{id}/estado` con `{"estado":"en_preparacion"}`, luego `{"estado":"listo"}`. Efectivo: POST `/pedidos/{id}/pagos/efectivo` con `{"uuid":"UUID de pago válido","recibido":"210.00"}`. Entrega: POST `/pedidos/{id}/entrega` cuando todas las comandas estén listas.

## 8. IA y contratos
Editar `.env`: `IA_HABILITADA=true`, `IA_BASE_URL` HTTPS compatible con `/chat/completions`, `IA_MODELO` válido, `IA_API_KEY` propia. El proveedor debe aceptar `response_format=json_object`. Reiniciar. La suscripción ChatGPT no concede por sí misma API. POST `/analisis/comparar` compara sobre el mismo snapshot. Sin proveedor devuelve `no_disponible` y método tradicional, nunca simula IA. QR simulado opcional, deshabilitado por defecto, no bancario.

- `docs/api.openapi.yaml`: contratos reales.
- `docs/arquitectura.md`, `docs/reglas_negocio.md`: decisiones, diagramas.
- `docs/sincronizacion_offline.md`: contrato de sincronización web.
- `docs/evaluacion_ia.md`: protocolo de evidencia IA.
- `docs/progreso.md`: limitaciones.
- `datos/oficiales/datos.json` y `datos/evaluacion/escenario.json`: referencia.

No se incluyen secretos, historial Git fabricado ni código de otro reto. Revisar y registrar cambios reales en el repositorio del equipo durante la competencia.

## 9. Acceso web para la evaluación

Ver `frontend/README.md` para ejecutar el servidor web. Backend en loopback `127.0.0.1:8080`; frontend en `127.0.0.1:5173`, o en `10.42.0.1:5173` dentro de RESTO-LOCAL. La operación en LAN no requiere Internet; la IA externa y el acceso público sí. El enlace HTTPS público es un entregable pendiente de verificación desde otro dispositivo. No exponer PostgreSQL ni el backend directamente. Utilizar cuentas y datos ficticios exclusivos de demostración.
