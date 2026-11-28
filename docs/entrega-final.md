# ValleOS Web — entrega de hackathon

Alcance: web responsive, cinco roles, Go + PostgreSQL, acceso LAN y HTTPS por túnel. Sin APK ni .exe. QR es una simulación sin dinero real. IA externa solo si se configura y responde; respaldo por reglas sin inventar resultados. No enviar datos de clientes al modelo. Toda decisión es del administrador.

## Recorrido y resultados esperados

En una base recién sembrada, cambiar INS-01 de 0.0480 a 0.0560 Bs/g (48 a 56 Bs/kg). Registrar pedidos con nombres ficticios:

- Mesa 3: 6 clásicos, 4 jugos, Bs 208.
- Para llevar: 4 clásicos, 4 trancapechos, 2 sodas, Bs 216; 8 envases.
- Mesa 1: 2 trancapechos, 2 jugos, 2 sodas, Bs 80.

Total pedido Bs 504 (no implica cobro), 26 unidades de menú. Carne 440 g, naranja 500 g, envases 92; dos alertas. Costos clásicos 12.52, especial 17.00, trancapecho 10.43. Márgenes 55.3%, 51.4%, 52.6%. Son resultados esperados y verificados anteriormente por el equipo en PostgreSQL con V1; repetir en la versión entregada antes de afirmar resultados nuevos. Números de pedido pueden asignarse en distinto orden bajo concurrencia.

Mostrar comandas, cobro efectivo y QR simulado en pedidos distintos. En /ia-final.html comparar sobre el mismo estado; registrar modelo, duración, recomendaciones y si responde o cae. Coincidencia de referencias no es exactitud. No afirmar superioridad sin evaluación humana. Probar reconexión de pedidos en una sesión ya abierta (no se garantiza arranque web offline completo).

## Evidencia por completar en el equipo

| Prueba | Resultado observado / fecha |
|---|---|
| Inicio de sesión cinco roles | Pendiente de registrar |
| Escenario oficial (BD separada) | Pendiente de repetir |
| Efectivo / QR simulado | Pendiente de repetir |
| Comparación IA externa | Pendiente de verificar |
| Acceso HTTPS desde datos móviles / Windows | Pendiente de verificar |
| Reintento offline | Pendiente de verificar |

Entrega: enlace HTTPS real probado, repo público, credenciales demo por canal privado, pitch máximo 5 diapositivas, video de respaldo. Revisar declaración de uso de IA; añadir herramientas realmente usadas y participación de ambos integrantes. No publicar secretos, nombres reales, volcados ni contraseñas. Mantener laptop despierta, Internet, backend, web y túnel activos. Túnel temporal no garantiza URL estable ni disponibilidad. No usar datos reales en esta demo.
