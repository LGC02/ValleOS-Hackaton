# ValleOS QR simulado V2

No es un pago bancario. El QR contiene únicamente una referencia `SIMULACION:NO_PAGAR:<uuid>`. Caja o Administración inicia sesión y confirma manualmente la simulación. El backend existente registra el estado de pago en PostgreSQL. No envíe dinero real ni use una aplicación bancaria para pagar.

## Instalación
Extraer ZIP en raíz del repositorio. Ejecutar `bash instalar-qr-v2.sh`. Agrega acceso a index.html sin editar app.js. El enlace directo `/qr-demo.html` sigue disponible incluso si la integración del menú no es compatible con una modificación de terceros. El enlace por pedido usa `data-action=cash` de la interfaz V1; si el nuevo frontend cambia dicho selector, usar el acceso fijo y seleccionar el pedido manualmente. La pantalla QR solicita una sesión independiente, no copia tokens entre páginas.

Configurar `QR_SIMULADO=true` en .env (no subir a Git), reiniciar backend y frontend. La página muestra la bandera real devuelta por `/api/v1/estado/servicios`. Si está deshabilitada, no genera ni confirma. En una sesión autorizada, seleccionar pedido nuevo pendiente, generar, escanear y simular confirmación. El escaneo no confirma por sí mismo. Reabrir la pantalla recupera QR pendientes; consultar estado si se pierde conexión. Una vez confirmado, verificar estado en Caja / Pedidos. El reporte de caja debe distinguir el método `qr_simulado` de efectivo.

Pruebas: `cd frontend && node pruebas/qr-demo.cjs && node pruebas/qr-demo-flujo.cjs && go test ./...`. Prueba del navegador con backend simulado: `python3 pruebas/qr-demo-browser.py` (requiere playwright y Chromium local). Validación con PostgreSQL real pendiente en el equipo del restaurante. No se modifican migraciones ni el backend.

Verificación del paquete: pasaron la sintaxis JS, generación y decodificación de QR, flujo con DOM/API simulados, pruebas Go del frontend e instalación repetida sin duplicar enlaces. Chromium no pudo acceder a localhost por restricciones del entorno de desarrollo. La compatibilidad con la última versión de Caja del equipo y el flujo con PostgreSQL real deben comprobarse en Debian.
