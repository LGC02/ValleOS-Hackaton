# Estado de la primera entrega — v0.1.0

## Implementado en código
- Migraciones y datos oficiales: 5 productos, 13 insumos, 8 proveedores, recetas, 10 históricos de precios (PH-04 no aplicado), 3 pedidos históricos y 6 mermas históricas.
- Sesión con Argon2id, hash del token, expiración, cierre, alta y suspensión de usuario; cinco roles y limitación de login por proceso.
- Pedidos con nombre y apellido obligatorios, modalidad, UUID idempotente, transacción de stock, snapshots de costos, comandas por área, movimientos, alertas, cancelación restringida y entrega.
- Precios de compra/venta, costos, márgenes, compra y recepción, mermas, reportes básicos, efectivo, QR simulado, eventos SSE persistentes, lote de sincronización, análisis tradicional y adaptador IA externo, revisión de análisis.
- 55 operaciones REST/SSE, documentación OpenAPI y scripts Debian; 3 binarios Linux amd64 compilados.

## Evidencia real
`go test -v ./...`, `go vet ./...`, `go test -race ./...` y `go build` ejecutados con éxito. Test PostgreSQL omitido por falta de servidor en el entorno. Caso oficial verificado a nivel de reglas deterministas con los datos transcritos, no a nivel de la API conectada a la DB. La carrera detectada por Go no equivale a prueba de concurrencia en PostgreSQL. Ver `pruebas_aceptacion.md` y `evidencia/`.

## Bloqueos y decisiones no confirmadas
- El proxy Go no resolvía DNS; no se pudo descargar pgx. Se sustituyó temporalmente por libpq/CGo para entregar código y binario compilados sin dependencias Go externas. Es un adaptador de conexiones acotadas, no pgxpool; migración pendiente si se mantiene la exigencia original.
- No hay postgres/psql local en el contenedor. No se pudieron verificar SQL, transacciones, permisos de base, ni flujo HTTP autenticado con DB real. Ejecutar `make verify` en Debian antes de dar el backend por listo. El binario se enlazó dinámicamente; recompilar en Debian si hay incompatibilidad de librerías.
- Sin credenciales IA ni acceso externo, no se ejecutó inferencia ni comparación empírica. El adaptador usa Chat Completions compatible, valida estructura e IDs, no demuestra exactitud factual. La regla tradicional usa margen objetivo 55% propuesto; se puede ajustar. QR es simulación, no integración bancaria, y no consulta automáticamente a proveedor real.
- Catálogo de recetas y proveedores se consulta; CRUD completo de productos, recetas, mesas, proveedores, permisos granulares y filtros de fecha avanzados no incluidos. Roles fijos; efectivo total por caja/admin. Reportes básicos agregados, sin contabilidad completa ni utilidad neta. No se implementa registro público ni devolución automática de platos preparados.
- Se crean 10 mesas como supuesto de demo, no dato oficial. La numeración se asigna por orden de aceptación concurrente; IDs de fixtures no obligan a números exactos en concurrencia. Datos históricos sin cliente ni pago verificable se conservan como desconocidos. No hay historial Git en ZIP ni commits inventados.
- SSE utiliza consulta de eventos cada dos segundos; no es mensajería distribuida. No hay prueba física de la red en este entorno. Restauración, servicio systemd activo y HTTPS de producción pendientes de configuración y prueba. No se modifica ninguna red ni se instala nada en el equipo del usuario.
- La APK SQLite, frontend React, Wails Windows/Linux y sus compilaciones todavía no se implementan; se preparó el contrato para hacerlo después de validar el backend.

## Siguiente paso
1. Descomprimir en Debian; revisar README; construir; crear roles y base de pruebas. Ejecutar `make verify` y corregir cualquier error real.
2. Migrar base demo separada y comprobar /ready y login. Registrar commits auténticos.
3. Configurar IA y evaluar con los mismos datos. Construir frontend de los cinco roles y empaquetar clientes después.
