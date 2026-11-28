# Arquitectura v0.1

```mermaid
flowchart TD
  A[Navegadores móviles y de escritorio] -->|HTTP privado LAN o HTTPS público| W[Servidor web y proxy Go]
  W -->|REST loopback| B[API Go]
  B --> D[Aplicación y dominio determinista]
  D --> E[(PostgreSQL local)]
  D --> F[Adaptador IA externo HTTPS]
  D --> G[QR de simulación deshabilitado por defecto]
```

Go 1.23+, CGo, libpq, libargon2.so.1. El adaptador abre una conexión por operación, acotada a 12 simultáneas; no reutiliza conexiones. `pg_advisory_xact_lock(28061128)` serializa escrituras de negocio en el MVP entre instancias del servidor. El pedido además bloquea las 13 filas de insumos en orden ID antes de leer el catálogo y descontar. Las lecturas de catálogo completo/IA usan snapshot repeatable read. El enfoque sacrifica rendimiento a favor de simplicidad para una silpanchería; no es un ERP distribuido. Las operaciones SQL son parametrizadas mediante libpq; solo migraciones y consultas internas fijas contienen texto SQL. Dependencias nativas por falta de red para pgx; migración a pgxpool pendiente.

## Secuencia de pedidos
```mermaid
sequenceDiagram
  participant M as Mesero
  participant A as API
  participant P as PostgreSQL
  M->>A: POST pedido + UUID + nombre/apellido
  A->>P: BEGIN + lock + verificar idempotencia
  A->>P: Bloquear insumos, leer precios y recetas
  A->>A: Calcular y validar
  alt stock o precio en conflicto
    A->>P: ROLLBACK
    A-->>M: 409 conflicto
  else aceptado
    A->>P: Pedido + detalles + stock + movimientos + comandas + eventos
    A->>P: COMMIT
    A-->>M: Pedido aceptado
  end
```

## Estados
```mermaid
stateDiagram-v2
  [*] --> aceptado
  aceptado --> entregado: todas las comandas listas
  aceptado --> cancelado: solo sin preparación ni pago activo
  entregado --> finalizado: pago confirmado
```
Comanda: pendiente → en_preparacion → listo. Cancelación solo antes de preparar. Pago independiente: pendiente → confirmado (efectivo) o esperando_confirmacion → por_verificar / confirmado / vencido (simulado). Pedido entregado y pagado termina finalizado, sin importar orden de esos eventos.

## DFD lógico
P01/P02 pedidos y totales, P03 pagos, P04 comandas/eventos, P05/P06 stock/alertas, P07 costos, P08 compras/mermas, P09 informes/IA, P10 precios venta, P11 sesión y permisos, P12 sincronización, P13 precios compra/margen, P14 resiliencia servicios externos. Se separan los almacenes pedidos/detalles, productos/recetas, comandas, insumos/movimientos, proveedores/precios/compras, mermas, pagos, usuarios/sesiones, análisis, auditoría y eventos. No hay acceso directo desde los clientes a DB.
