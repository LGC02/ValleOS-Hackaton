# Contrato de sincronización web

Modelo lógico de almacenamiento local web (objetivo futuro IndexedDB; la V1 usa localStorage para la cola y memoria para el menú):
- `sesion_local`: referencia segura a credencial (no guardar contraseña), usuario, rol y vencimiento.
- `menu_cache`: versión, producto, nombre, área y precio decimal; `mesas_cache`.
- `pedidos_locales`: UUID, nombre_cliente, apellido_cliente, modalidad, mesa, creado_local, estado.
- `detalles_pedido_local`: UUID del pedido, producto, cantidad, precio esperado y observación.
- `cola_sincronizacion`: UUID, payload JSON, estado, intentos, último error, próxima ejecución.
- `configuracion_servidor`: API a través del mismo origen del frontend; en LAN `http://10.42.0.1:5173`.

POST `/api/v1/sincronizacion/pedidos` con `{"pedidos":[...]}` (1–50). Cada pedido usa su propia transacción. HTTP 200 del lote no implica aceptación de todos: revisar cada `resultados[].estado`. `sincronizado` incluye el pedido aceptado; `rechazado` incluye código y mensaje. Conservar local ante conflicto o error. Repetir exactamente el mismo UUID y contenido ante pérdida de respuesta. Si es `precio_cambiado`, descargar menú nuevo y solicitar confirmación antes de reenviar; `stock_insuficiente` requiere ajustar o descartar el pedido con intervención humana. Mientras no haya conexión local el pedido no está aceptado ni reservado ni enviado a cocina. Si expiró la sesión, reautenticar al recuperar conexión.

GET `/api/v1/sincronizacion/menu` devuelve `{version,productos}`. GET `/api/v1/pedidos/{id}` consulta por UUID. SSE `/api/v1/eventos` requiere `Authorization: Bearer ...` y admite `Last-Event-ID`. La V1 usa consultas periódicas REST; para SSE futuro usar fetch streaming, no EventSource estándar que no permite Bearer. El servidor cierra streams cada 50 segundos; reconectar con último ID y refrescar REST. Si la red local vuelve, no se necesita Internet para sincronizar. Usar backoff y persistencia de cola. En web mantener tokens en memoria y no guardar contraseñas; datos personales locales solo el tiempo operativo necesario. No se garantiza iniciar o recargar la aplicación sin servidor. PWA y caché de recursos pendientes; service workers requieren un contexto seguro HTTPS (localhost es una excepción).
