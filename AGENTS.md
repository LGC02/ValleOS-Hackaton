# Instrucciones para agentes de desarrollo
- Proyecto nuevo de la Hackathon Cochabamba 2026: Silpanchería El Valle. No mezclar proyectos anteriores.
- Backend Go, PostgreSQL, API REST `/api/v1`, SSE. Monolito modular: dominio independiente, aplicación, adaptador PostgreSQL, transporte HTTP.
- V1 usa libpq + Argon2id nativos por falta de dependencias descargables en el entorno inicial. Mantener el contrato del adaptador si se migra a pgx.
- Fuente oficial: `datos/oficiales/datos.json`, `datos/evaluacion/escenario.json`, migraciones 001/002. No alterar para forzar pruebas.
- Todos los pedidos nuevos requieren nombre y apellido separados; el cliente no tiene cuenta. No inventar identidades de históricos.
- BOB exacto en enteros de 1/10000 Bs y NUMERIC en DB. Redondear half-up al presentar centavos. El stock se descuenta al aceptar, no al cocinar ni pagar.
- Operaciones de pedido, inventario, precio y pago dentro de transacciones; idempotencia UUID y locks. No hacer llamadas externas en transacciones.
- Cocina y barra por área; mesero solo sus pedidos; efectivo por caja/admin. IA externa opcional en disponibilidad pero obligatoria para completar la evaluación. Nunca cambia datos; no enviar nombres de clientes.
- No modificar red local, bases ajenas, ni requerir sudo sin autorización. No publicar secretos. Usar test DB independiente y registrar pruebas realmente ejecutadas.
- Mantener `docs/api.openapi.yaml` sincronizado. No generar GUI hasta revisar y estabilizar contrato. Registrar commits reales durante desarrollo; no falsificar evidencia.

- Alcance actualizado: exclusivamente web responsive. No crear APK, .exe ni aplicaciones gráficas nativas. Conservar el backend Go y el frontend actual; priorizar IA real, evidencia comparativa y acceso público HTTPS.
