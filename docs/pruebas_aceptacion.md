# Pruebas ejecutadas — backend v0.1.0

Entorno: Go 1.23.2 linux/amd64, libpq y libargon2 disponibles; sin servidor PostgreSQL y sin descarga de dependencias. Logs reales en `evidencia/`.

| Prueba | Resultado |
|---|---|
| Caso oficial determinista: 13 existencias, 5 costos, 3 pedidos y totales | PASS |
| Validaciones de nombre/apellido, mesa, precio desactualizado y stock insuficiente | PASS |
| Decimal exacto y estados de comanda | PASS |
| Regla tradicional: faltantes y precio objetivo | PASS |
| IA inactiva y validación de ID de recomendación | PASS |
| Argon2id: correcta/incorrecta y salt aleatorio | PASS |
| HTTP básico: salud, CORS, JSON inválido y 401 | PASS |
| `go vet ./...` | PASS |
| `go test -race ./...` | PASS (solo pruebas disponibles) |
| `go build` API, migrar y crear_usuario | PASS |
| `TestPostgresEscenario` | SKIP: falta servidor PostgreSQL |
| API autenticada real, migraciones, concurrencia SQL, pago y SSE en red | Pendiente |
| Inferencia IA real y comparación empírica | Pendiente |

## Resultados del cálculo, no de una ejecución DB

Los tests cargan las fixtures oficiales y llaman las mismas funciones de dominio que el servicio usa. Precio carne 0.0480 → 0.0560 Bs/g. Totales: 208.00, 216.00, 80.00; consolidado 504.00 Bs en pedidos. Costo agregado exacto 233.75 Bs (incluye envases). Margen bruto teórico agregado 270.25 Bs de diferencia, no utilidad neta ni cobro confirmado.

| Insumo | Final |
|---|---:|
| INS-01 | 440 |
| INS-02 | 3440 |
| INS-03 | 3720 |
| INS-04 | 44 |
| INS-05 | 1550 |
| INS-06 | 24 |
| INS-07 | 1820 |
| INS-08 | 1580 |
| INS-09 | 470 |
| INS-10 | 3500 |
| INS-11 | 500 |
| INS-12 | 44 |
| INS-13 | 92 |

Alertas exactamente INS-01 e INS-11. Costos base 11.40/15.40/9.55/3.60/4.50 y nuevos 12.52/17.00/10.43/3.60/4.50. Márgenes de platos 55.3%, 51.4%, 52.6%.

El test de integración preparado usa una DB NUEVA cuyo nombre termine en `_test`; nunca elimina datos. Ejecutar instrucciones del README. No confundir PASS del dominio con aceptación de todo el sistema.
