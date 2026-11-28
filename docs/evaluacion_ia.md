# Evaluación reproducible IA vs tradicional

Opción oficial 4: análisis de impacto y precios. Backend calcula cantidades, costos y márgenes; la IA interpreta el snapshot agregado y recomienda. `POST /api/v1/analisis/comparar` ejecuta ambos métodos con la misma entrada, almacena resultados con duración y registra modelo/versión del prompt cuando hay IA real. Si no hay proveedor, devuelve `ia.estado=no_disponible` y respaldo tradicional, sin fingir IA. Prompt exacto: `backend/internal/aplicacion/ia.go`, constante SystemPrompt, versión impacto-v1.

Para comparar, ejecutar el escenario oficial en una base demo limpia. Configurar una API HTTPS compatible con `/chat/completions` y `response_format=json_object`. Usar un modelo habilitado por el proveedor. Ejecutar comparar antes y después del aumento y pedidos; guardar respuestas reales sin secretos. Evaluar: cifras correctas vs referencia, cobertura de carne/naranja y platos afectados, viabilidad de alternativas, tiempo, intervención humana. Las recomendaciones no son órdenes. La validación verifica esquema, IDs y prioridades, no garantiza exactitud factual de texto libre. El administrador debe revisar números y justificar elección. No se han medido resultados de IA real en este entorno.

| Caso | Referencia esperada | Tradicional/IA a medir |
|---|---|---|
| Carne | 440 g, faltante 1060 g, reposición mínima Bs 59.36 | detección, cantidad correcta |
| Naranja | 500 g, faltante 1500 g, reposición mínima Bs 10.80 | detección, cantidad correcta |
| Precios | clásico 12.52 / especial 17.00 / tranca 10.43 | costos y márgenes correctos |
| Alternativas | revisar precio o compra, no cambios autónomos | utilidad y factibilidad humana |

## Evidencia visible en la web

La comparación presenta duración de ambos métodos y cobertura de referencias: IDs únicos de insumos/productos señalados por reglas que aparecen como referencia de una recomendación de IA, divididos entre los IDs únicos señalados por reglas. Si no existen alertas ni ajustes, la cobertura no aplica. No mide exactitud de texto libre, no evalúa recomendaciones adicionales y no demuestra superioridad. Solo aparece cuando ambos métodos terminan con éxito. Revisar manualmente las cantidades y costos frente a la tabla de referencia.
