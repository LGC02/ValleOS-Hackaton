# Contrato offline para la futura APK

SQLite local (a implementar en el cliente, no en este backend):
- `sesion_local`: referencia segura a credencial (no guardar contraseña), usuario, rol y vencimiento.
- `menu_cache`: versión, producto, nombre, área y precio decimal; `mesas_cache`.
- `pedidos_locales`: UUID, nombre_cliente, apellido_cliente, modalidad, mesa, creado_local, estado.
- `detalles_pedido_local`: UUID del pedido, producto, cantidad, precio esperado y observación.
- `cola_sincronizacion`: UUID, payload JSON, estado, intentos, último error, próxima ejecución.
- `configuracion_servidor`: URL base configurable, por defecto `http://10.42.0.1:8080` en red demo.

POST `/api/v1/sincronizacion/pedidos` con `{"pedidos":[...]}` (1–50). Cada pedido usa su propia transacción. HTTP 200 del lote no implica aceptación de todos: revisar cada `resultados[].estado`. `sincronizado` incluye el pedido aceptado; `rechazado` incluye código y mensaje. Conservar local ante conflicto o error. Repetir exactamente el mismo UUID y contenido ante pérdida de respuesta. Si es `precio_cambiado`, descargar menú nuevo y solicitar confirmación antes de reenviar; `stock_insuficiente` requiere ajustar o descartar el pedido con intervención humana. Mientras no haya conexión local el pedido no está aceptado ni reservado ni enviado a cocina. Si expiró la sesión, reautenticar al recuperar conexión.

GET `/api/v1/sincronizacion/menu` devuelve `{version,productos}`. GET `/api/v1/pedidos/{id}` consulta por UUID. SSE `/api/v1/eventos` requiere `Authorization: Bearer ...` y admite `Last-Event-ID`. Usar fetch streaming o cliente nativo, no EventSource estándar que no permite Bearer. El servidor cierra streams cada 50 segundos; reconectar con último ID y refrescar REST. Si la red local vuelve, no se necesita Internet para sincronizar. Usar backoff y persistencia de cola. Guardar tokens con Keystore/Keychain; datos personales locales solo el tiempo operativo necesario.
