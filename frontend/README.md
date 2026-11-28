# ValleOS — interfaz web V1

Complemento independiente del backend Silpanchería v0.1.0. No modifica su código, sus migraciones ni la base de datos. Requiere que el backend esté corriendo en 127.0.0.1:8080. No requiere npm ni acceso a Internet.

## Ejecutar

Descomprimir el ZIP en la raíz del proyecto (la carpeta que contiene backend, dist y .env). Abrir otra terminal, dejando el backend activo.

```bash
cd ~/ValleOS/silpancheria-hackathon/frontend
go run . -addr 127.0.0.1:5173
```

Abrir http://127.0.0.1:5173 e iniciar sesión con las cuentas existentes. Para RESTO-LOCAL, comprobar primero `ip -4 addr show ap0`; si 10.42.0.1 está activa, dejar el proceso local en ejecución y en otra terminal iniciar:

```bash
cd ~/ValleOS/silpancheria-hackathon/frontend
go run . -addr 10.42.0.1:5173
```

Los clientes abren http://10.42.0.1:5173 desde RESTO-LOCAL. El proxy Go sirve los archivos y reenvía solicitudes API al backend loopback; no hay que cambiar CORS ni exponer PostgreSQL. No usar 0.0.0.0 en la red pública. Solo HTTP en la demo privada con datos y credenciales ficticios; producción requiere HTTPS y revisión de seguridad. El limitador por IP del backend verá al proxy, por lo que comparte ese límite entre clientes.

Opcionalmente compilar un servidor web con recursos incorporados:

```bash
CGO_ENABLED=0 go build -trimpath -o valleos-web .
./valleos-web -addr 127.0.0.1:5173
```

Este binario es un servidor HTTP, no una aplicación gráfica nativa.

## Alcance

- Administración: resumen, pedidos, comandas, stock, costos, precios, compras (un insumo por operación), mermas, usuarios, reportes, comparación de reglas e IA, revisión de resultados.
- Caja: menú, pedidos, cobros en efectivo, entrega, comandas de consulta y cola de sincronización.
- Mesero: menú, nombre y apellido, modalidad, mesa, cantidades, observaciones, historial y sincronización.
- Cocina y barra: tarjetas de comandas propias y actualización de preparación. Refresco de pedidos/comandas cada 6 segundos cuando no se está interactuando con un pedido abierto.
- Cola de pedidos en localStorage por usuario/origen, preserva UUID en reintentos. Los conflictos definitivos se muestran y requieren revisión. El catálogo permanece disponible en memoria durante la sesión; no se garantiza iniciar la aplicación o iniciar sesión sin conectividad. Los tokens se mantienen en memoria, no en localStorage. Usar datos ficticios y no borrar el almacenamiento mientras haya pedidos pendientes. No utilizar varias pestañas con la misma cuenta simultáneamente; no hay coordinación transaccional entre pestañas. Se priorizará almacenamiento web persistente y PWA si el tiempo lo permite; no se desarrollará APK.

## Pruebas

```bash
go test -v ./...
go vet ./...
node --check web/app.js
node pruebas/logica.cjs
```

Las cuatro comprobaciones pasaron en el entorno de generación. El test Go utiliza un servidor simulado para validar el proxy y los orígenes; Node verifica renderizado lógico, UUID, cola, reintento, conflictos y los cinco roles. No son pruebas de navegador ni de integración con PostgreSQL. Se intentó ejecutar `python pruebas/navegador.py`, pero Chromium bloqueó la navegación local con ERR_BLOCKED_BY_ADMINISTRATOR; el test queda como experimental para un entorno con Python, Playwright y Chromium. La prueba con el backend real deberá hacerse en Debian, preferiblemente en una base separada antes de consumir existencias de la demostración.

## Decisiones y pendientes

HTML/CSS/JavaScript sin paquetes externos debido al bloqueo de descarga npm (EAI_AGAIN). Esta interfaz es una alternativa web funcional para la demo; una eventual migración a React/TypeScript/Vite es opcional; aplicaciones nativas están fuera del alcance. Refresco periódico en vez de SSE en esta versión. QR no tiene pantalla todavía. La IA usa la API del backend y no simula resultados; requiere configuración real en el backend. Las operaciones de compra/merma no tienen cola offline; solo pedidos. Los pagos requieren conexión al servidor. No se ha comprobado el acceso físico Android/Windows.
