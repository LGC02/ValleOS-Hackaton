# IA real: cuatro tareas de ValleOS

La API real de Gemini (o proveedor compatible) recibe datos agregados de PostgreSQL: inventario y mínimos, recetas, costos y márgenes, precios históricos aplicados, pedidos por día y mermas. No recibe nombres de clientes ni contraseñas. Mantener `IA_HABILITADA=true` y las credenciales privadas en `.env.demo`.

- Compras inteligentes: regla mínima `max(0, mínimo-stock)` y propuesta de cantidad, momento y proveedor por IA. El administrador decide.
- Predicción de demanda: media de hasta 14 jornadas cerradas observadas, comparada con estimaciones por producto de IA. No se imputan días sin registros. Con una sola jornada histórica no hay evidencia suficiente para afirmar precisión; no hay validación fuera de muestra.
- Detección de anomalías: consumo teórico y merma registrada para misma fecha/insumo. Umbral ilustrativo de revisión del 20% (no estándar); ausencia de registro no es cero. Sin conteo físico independiente no se confirma desviación física ni fraude.
- Impacto y precios: costo y margen actuales deterministas, comparación con último precio aplicado distinto por insumo manteniendo los otros costos actuales; regla de margen 55% como referencia, IA recomienda acciones. No estima utilidad neta.

La respuesta estructurada exige cuatro tareas y un pronóstico para cada producto activo, con referencias verificadas. Ante error externo se informa y se conserva el método tradicional, sin simular IA. No ejecuta compras o cambios de precio automáticamente.

QR: pago de prueba sin dinero real, acceso desde Caja o `/qr-demo.html`; recuperación de operación pendiente, confirmación manual autorizada y consulta de comprobante confirmado para el pedido seleccionado. El QR contiene referencia de prueba y no es bancario.

Pruebas del paquete: compilación Go, pruebas unitarias, flujo QR con API/DOM simulados y pruebas del servidor web. Pendiente: integración de estas consultas con PostgreSQL real, respuesta del proveedor con la clave del equipo y prueba pública. Documentar resultados reales de esas comprobaciones, no afirmar métricas sin evidencia.
