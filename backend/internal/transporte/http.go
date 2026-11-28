package transporte

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"silpancheria.local/backend/internal/aplicacion"
	"silpancheria.local/backend/internal/dominio"
	"strconv"
	"strings"
	"sync"
	"time"
)

type API struct {
	S          *aplicacion.Servicio
	Origenes   map[string]bool
	QR         bool
	mu         sync.Mutex
	intentos   map[string]limite
	loginSlots chan struct{}
	eventSlots chan struct{}
}
type limite struct {
	n     int
	hasta time.Time
}

func New(s *aplicacion.Servicio, orig string, qr bool) *API {
	m := map[string]bool{}
	for _, o := range strings.Split(orig, ",") {
		if o = strings.TrimSpace(o); o != "" {
			m[o] = true
		}
	}
	return &API{S: s, Origenes: m, QR: qr, intentos: map[string]limite{}, loginSlots: make(chan struct{}, 3), eventSlots: make(chan struct{}, 32)}
}
func responder(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("respuesta interrumpida: %v", err)
	}
}
func fallo(w http.ResponseWriter, e error) {
	var d *dominio.Error
	if errors.As(e, &d) {
		responder(w, d.HTTP, map[string]any{"error": map[string]string{"codigo": d.Codigo, "mensaje": d.Mensaje}})
		return
	}
	if aplicacion.IsConflict(e) {
		responder(w, 409, map[string]any{"error": map[string]string{"codigo": "conflicto", "mensaje": "restricción de integridad o registro duplicado"}})
		return
	}
	log.Printf("operación fallida: %T", e)
	responder(w, 500, map[string]any{"error": map[string]string{"codigo": "interno", "mensaje": "error interno o base de datos no disponible"}})
}
func body(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return aplicacion.Invalid("JSON inválido: " + e.Error())
	}
	var extra any
	if e := d.Decode(&extra); e != io.EOF {
		return aplicacion.Invalid("se esperaba un único objeto JSON")
	}
	return nil
}
func token(r *http.Request) string {
	a := r.Header.Get("Authorization")
	if !strings.HasPrefix(a, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(a, "Bearer ")
}
func page(r *http.Request) (int, int) {
	l, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	o, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if l < 1 || l > 200 {
		l = 100
	}
	if o < 0 || o > 100000 {
		o = 0
	}
	return l, o
}

type handler func(http.ResponseWriter, *http.Request, aplicacion.Usuario) (any, error)

func (a *API) auth(h handler, roles ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, e := a.S.Usuario(r.Context(), token(r))
		if e != nil {
			fallo(w, e)
			return
		}
		if len(roles) > 0 && !u.Es(roles...) {
			fallo(w, aplicacion.Denegado())
			return
		}
		v, e := h(w, r, u)
		if e != nil {
			fallo(w, e)
			return
		}
		if v == nil {
			v = map[string]bool{"ok": true}
		}
		responder(w, 200, v)
	}
}
func (a *API) limited(r *http.Request, usuario string) bool {
	host, _, e := net.SplitHostPort(r.RemoteAddr)
	if e != nil {
		host = r.RemoteAddr
	}
	now := time.Now()
	a.mu.Lock()
	defer a.mu.Unlock()
	for k, v := range a.intentos {
		if now.After(v.hasta) {
			delete(a.intentos, k)
		}
	}
	if len(a.intentos) > 10000 {
		return true
	}
	blocked := false
	for _, k := range []string{"ip:" + host, "usuario:" + strings.ToLower(usuario)} {
		v := a.intentos[k]
		if v.n == 0 {
			v.hasta = now.Add(time.Minute)
		}
		v.n++
		a.intentos[k] = v
		max := 10
		if strings.HasPrefix(k, "ip:") {
			max = 30
		}
		if v.n > max {
			blocked = true
		}
	}
	return blocked
}
func (a *API) Handler() http.Handler {
	m := http.NewServeMux()
	s := a.S
	admin := []string{"administrador"}
	ops := []string{"administrador", "cajero", "mesero"}
	m.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		responder(w, 200, map[string]any{"estado": "ok", "version": "0.1.0"})
	})
	m.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		if s.Health(r.Context()) != nil {
			responder(w, 503, map[string]string{"estado": "postgres_no_disponible"})
			return
		}
		responder(w, 200, map[string]string{"estado": "listo"})
	})
	m.HandleFunc("POST /api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Usuario  string `json:"usuario"`
			Password string `json:"password"`
		}
		if e := body(w, r, &b); e != nil {
			fallo(w, e)
			return
		}
		if a.limited(r, b.Usuario) {
			fallo(w, dominio.E(429, "limite", "demasiados intentos; inténtelo en un minuto"))
			return
		}
		select {
		case a.loginSlots <- struct{}{}:
			defer func() { <-a.loginSlots }()
		default:
			fallo(w, dominio.E(429, "limite", "servidor ocupado"))
			return
		}
		v, e := s.Login(r.Context(), b.Usuario, b.Password)
		if e != nil {
			fallo(w, e)
			return
		}
		responder(w, 200, v)
	})
	m.HandleFunc("POST /api/v1/auth/logout", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		return nil, s.Logout(r.Context(), token(r))
	}))
	m.HandleFunc("GET /api/v1/usuarios/me", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) { return u, nil }))
	m.HandleFunc("POST /api/v1/usuarios", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		var b struct{ Usuario, Nombre, Rol, Password string }
		if e := body(w, r, &b); e != nil {
			return nil, e
		}
		return s.CrearUsuario(r.Context(), u.ID, b.Usuario, b.Nombre, b.Rol, b.Password)
	}, admin...))
	m.HandleFunc("PATCH /api/v1/usuarios/{id}/estado", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		var b struct {
			Activo *bool `json:"activo"`
		}
		if e := body(w, r, &b); e != nil {
			return nil, e
		}
		if b.Activo == nil {
			return nil, aplicacion.Invalid("activo obligatorio")
		}
		return nil, s.EstadoUsuario(r.Context(), u, r.PathValue("id"), *b.Activo)
	}, admin...))
	// Read-only endpoints, queries chosen by server; no query interpolation from request.
	type lectura struct {
		path, sql string
		roles     []string
	}
	for _, l := range []lectura{
		{"usuarios", `SELECT id,usuario,nombre,rol,activo FROM usuarios ORDER BY usuario`, admin},
		{"mesas", `SELECT numero,activo FROM mesas WHERE activo ORDER BY numero`, ops},
		{"recetas", `SELECT producto_id,insumo_id,cantidad FROM recetas ORDER BY producto_id,insumo_id`, admin},
		{"inventario", `SELECT id,nombre,unidad,proveedor_id,costo_unitario::text AS costo_unitario,stock,stock_minimo,stock<stock_minimo AS alerta FROM insumos ORDER BY id`, admin},
		{"inventario/alertas", `SELECT id,nombre,unidad,stock,stock_minimo,stock_minimo-stock AS faltante,round((stock_minimo-stock)*costo_unitario,2)::text AS costo_reposicion FROM insumos WHERE stock<stock_minimo ORDER BY id`, admin},
		{"proveedores", `SELECT p.id,p.nombre,(SELECT COALESCE(json_agg(i.id ORDER BY i.id),'[]') FROM insumos i WHERE i.proveedor_id=p.id) AS insumos FROM proveedores p ORDER BY p.id`, admin},
		{"compras", `SELECT c.id,c.proveedor_id,c.estado,c.creado,c.recibido,(SELECT COALESCE(json_agg(d),'[]') FROM (SELECT insumo_id,cantidad,costo_unitario::text AS costo_unitario FROM detalles_compra WHERE compra_id=c.id) d) AS detalles FROM compras c ORDER BY c.creado DESC LIMIT 200`, admin},
		{"mermas", `SELECT id,insumo_id,cantidad,motivo,fecha,historico FROM mermas ORDER BY fecha DESC LIMIT 200`, admin},
		{"inventario/movimientos", `SELECT id,insumo_id,tipo,cantidad,stock_anterior,stock_resultante,referencia,fecha FROM movimientos_inventario ORDER BY id DESC LIMIT 200`, admin},
		{"analisis", `SELECT id,metodo,resultado,modelo,version_prompt,duracion_ms,revision,nota_revision,creado FROM analisis ORDER BY creado DESC LIMIT 100`, admin},
		{"auditoria", `SELECT id,usuario_id,accion,referencia,fecha FROM registros_auditoria ORDER BY id DESC LIMIT 200`, admin},
		{"reportes/ventas", `SELECT count(*) FILTER (WHERE estado<>'cancelado') AS pedidos,COALESCE(sum(total) FILTER(WHERE estado<>'cancelado'),0)::text AS importe_pedido,COALESCE(sum(total) FILTER(WHERE estado_pago='confirmado'),0)::text AS importe_cobrado,COALESCE(sum(total) FILTER(WHERE historico),0)::text AS historico_entregado_sin_pago_verificado,COALESCE(sum(total) FILTER(WHERE NOT historico AND estado<>'cancelado'),0)::text AS pedidos_nuevos FROM pedidos`, admin},
		{"reportes/rentabilidad", `SELECT COALESCE(sum(total) FILTER(WHERE NOT historico AND estado<>'cancelado'),0)::text AS importe_pedido,round(COALESCE(sum(costo_total) FILTER(WHERE NOT historico AND estado<>'cancelado'),0),2)::text AS costo_teorico,round(COALESCE(sum(total-costo_total) FILTER(WHERE NOT historico AND estado<>'cancelado'),0),2)::text AS ganancia_bruta_teorica FROM pedidos`, admin},
		{"reportes/caja", `SELECT metodo,count(*) AS pagos,COALESCE(sum(importe),0)::text AS importe FROM pagos WHERE estado='confirmado' GROUP BY metodo ORDER BY metodo`, admin},
		{"reportes/mermas", `SELECT insumo_id,historico,sum(cantidad)::bigint AS cantidad FROM mermas GROUP BY insumo_id,historico ORDER BY insumo_id,historico`, admin},
		{"reportes/inventario", `SELECT id,nombre,unidad,stock,stock_minimo,stock<stock_minimo AS alerta FROM insumos ORDER BY id`, admin},
	} {
		m.HandleFunc("GET /api/v1/"+l.path, a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
			return s.JSON(r.Context(), l.sql)
		}, l.roles...))
	}
	for _, path := range []string{"menu", "sincronizacion/menu"} {
		m.HandleFunc("GET /api/v1/"+path, a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
			return s.Menu(r.Context())
		}, ops...))
	}
	m.HandleFunc("POST /api/v1/pedidos", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		var b dominio.Pedido
		if e := body(w, r, &b); e != nil {
			return nil, e
		}
		return s.CrearPedido(r.Context(), u, b)
	}, ops...))
	m.HandleFunc("GET /api/v1/pedidos", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		l, o := page(r)
		return s.Pedidos(r.Context(), u, l, o)
	}, ops...))
	m.HandleFunc("GET /api/v1/pedidos/{id}", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		return s.Pedido(r.Context(), u, r.PathValue("id"))
	}, ops...))
	m.HandleFunc("POST /api/v1/pedidos/{id}/entrega", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		return s.Entrega(r.Context(), u, r.PathValue("id"))
	}, ops...))
	m.HandleFunc("POST /api/v1/pedidos/{id}/cancelar", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		return s.Cancelar(r.Context(), u, r.PathValue("id"))
	}, admin...))
	m.HandleFunc("GET /api/v1/comandas", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		l, o := page(r)
		return s.Comandas(r.Context(), u, "", l, o)
	}, "administrador", "cajero", "cocina", "barra"))
	m.HandleFunc("GET /api/v1/comandas/{id}", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		return s.Comandas(r.Context(), u, r.PathValue("id"), 1, 0)
	}, "administrador", "cajero", "cocina", "barra"))
	m.HandleFunc("PATCH /api/v1/comandas/{id}/estado", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		var b struct {
			Estado string `json:"estado"`
		}
		if e := body(w, r, &b); e != nil {
			return nil, e
		}
		return s.EstadoComanda(r.Context(), u, r.PathValue("id"), b.Estado)
	}, "administrador", "cocina", "barra"))
	m.HandleFunc("POST /api/v1/sincronizacion/pedidos", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		var b struct {
			Pedidos []dominio.Pedido `json:"pedidos"`
		}
		if e := body(w, r, &b); e != nil {
			return nil, e
		}
		if len(b.Pedidos) < 1 || len(b.Pedidos) > 50 {
			return nil, aplicacion.Invalid("lote de 1 a 50 pedidos")
		}
		out := []map[string]any{}
		for _, p := range b.Pedidos {
			x, e := s.CrearPedido(r.Context(), u, p)
			if e != nil {
				var d *dominio.Error
				cod, msg := "error_recuperable", "no se pudo procesar; reintentar"
				if errors.As(e, &d) {
					cod, msg = d.Codigo, d.Mensaje
				}
				out = append(out, map[string]any{"uuid": p.UUID, "estado": "rechazado", "codigo": cod, "mensaje": msg})
			} else {
				out = append(out, map[string]any{"uuid": p.UUID, "estado": "sincronizado", "pedido": x})
			}
		}
		return map[string]any{"resultados": out}, nil
	}, ops...))
	m.HandleFunc("GET /api/v1/costos/productos", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		return s.Costos(r.Context())
	}, admin...))
	m.HandleFunc("GET /api/v1/costos/productos/{id}", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		v, e := s.Costos(r.Context())
		if e != nil {
			return nil, e
		}
		for _, x := range v {
			if x["id"] == r.PathValue("id") {
				return x, nil
			}
		}
		return nil, aplicacion.NoExiste()
	}, admin...))
	m.HandleFunc("POST /api/v1/costos/simular", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		var b struct {
			Producto string `json:"producto_id"`
			Precio   string `json:"precio"`
		}
		if e := body(w, r, &b); e != nil {
			return nil, e
		}
		p, e := dominio.Parse(b.Precio)
		if e != nil || p <= 0 || int64(p)%100 != 0 {
			return nil, aplicacion.Invalid("precio inválido")
		}
		v, e := s.Costos(r.Context())
		if e != nil {
			return nil, e
		}
		for _, x := range v {
			if x["id"] == b.Producto {
				c, _ := dominio.Parse(x["costo_exacto"].(string))
				return map[string]any{"producto_id": b.Producto, "precio_simulado": p.Bs(), "margen_simulado": dominio.Margen(p, c), "aplicado": false}, nil
			}
		}
		return nil, aplicacion.NoExiste()
	}, admin...))
	m.HandleFunc("POST /api/v1/insumos/{id}/precios", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		var b struct {
			Precio      string `json:"precio_unitario"`
			Observacion string `json:"observacion"`
		}
		if e := body(w, r, &b); e != nil {
			return nil, e
		}
		return nil, s.PrecioCompra(r.Context(), u, r.PathValue("id"), b.Precio, b.Observacion)
	}, admin...))
	m.HandleFunc("GET /api/v1/insumos/{id}/precios", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		return s.JSON(r.Context(), `SELECT id,insumo_id,proveedor_id,fecha,precio_unitario::text AS precio_unitario,observacion,aplicado FROM precios_historicos WHERE insumo_id=$1 ORDER BY fecha DESC`, r.PathValue("id"))
	}, admin...))
	m.HandleFunc("PATCH /api/v1/productos/{id}/precio", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		var b struct {
			Precio string `json:"precio"`
		}
		if e := body(w, r, &b); e != nil {
			return nil, e
		}
		return nil, s.PrecioVenta(r.Context(), u, r.PathValue("id"), b.Precio)
	}, admin...))
	m.HandleFunc("POST /api/v1/mermas", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		var b struct {
			UUID     string `json:"uuid"`
			Insumo   string `json:"insumo_id"`
			Motivo   string `json:"motivo"`
			Cantidad int64  `json:"cantidad"`
		}
		if e := body(w, r, &b); e != nil {
			return nil, e
		}
		return nil, s.Merma(r.Context(), u, b.UUID, b.Insumo, b.Motivo, b.Cantidad)
	}, admin...))
	m.HandleFunc("POST /api/v1/compras", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		var b aplicacion.Compra
		if e := body(w, r, &b); e != nil {
			return nil, e
		}
		return nil, s.Compra(r.Context(), u, b)
	}, admin...))
	m.HandleFunc("POST /api/v1/compras/{id}/recibir", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		return nil, s.RecibirCompra(r.Context(), u, r.PathValue("id"))
	}, admin...))
	m.HandleFunc("POST /api/v1/pedidos/{id}/pagos/efectivo", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		var b struct {
			UUID     string `json:"uuid"`
			Recibido string `json:"recibido"`
		}
		if e := body(w, r, &b); e != nil {
			return nil, e
		}
		return s.Efectivo(r.Context(), u, r.PathValue("id"), b.UUID, b.Recibido)
	}, "administrador", "cajero"))
	m.HandleFunc("POST /api/v1/pedidos/{id}/pagos/qr", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		if !a.QR {
			return nil, dominio.E(503, "qr_deshabilitado", "simulación QR deshabilitada")
		}
		var b struct {
			UUID string `json:"uuid"`
		}
		if e := body(w, r, &b); e != nil {
			return nil, e
		}
		p, e := s.QR(r.Context(), u, r.PathValue("id"), b.UUID)
		if e != nil {
			return nil, e
		}
		return map[string]any{"simulacion": true, "aviso": "SIMULACIÓN — no es un QR bancario", "contenido_qr": "SIMULACION:NO_PAGAR:" + b.UUID, "pago": p}, nil
	}, ops...))
	m.HandleFunc("POST /api/v1/pagos/{id}/simular", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		if !a.QR {
			return nil, dominio.E(503, "qr_deshabilitado", "simulación QR deshabilitada")
		}
		var b struct {
			Estado string `json:"estado"`
		}
		if e := body(w, r, &b); e != nil {
			return nil, e
		}
		return s.SimularQR(r.Context(), u, r.PathValue("id"), b.Estado)
	}, "administrador", "cajero"))
	m.HandleFunc("GET /api/v1/pagos/{id}", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		return s.Pago(r.Context(), u, r.PathValue("id"))
	}, ops...))
	m.HandleFunc("GET /api/v1/pedidos/{id}/pagos", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		id := r.PathValue("id")
		if _, e := s.Pedido(r.Context(), u, id); e != nil {
			return nil, e
		}
		return s.JSON(r.Context(), `SELECT id,metodo,importe::text AS importe,estado,creado,confirmado FROM pagos WHERE pedido_id=$1 ORDER BY creado DESC`, id)
	}, ops...))
	for _, metodo := range []string{"tradicional", "ia", "comparar"} {
		m.HandleFunc("POST /api/v1/analisis/"+metodo, a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
			return s.Analizar(r.Context(), u, metodo)
		}, admin...))
	}
	m.HandleFunc("GET /api/v1/analisis/{id}", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		if e := aplicacion.CheckID(r.PathValue("id")); e != nil {
			return nil, e
		}
		return s.JSON(r.Context(), `SELECT id,metodo,entrada,resultado,modelo,version_prompt,duracion_ms,revision,nota_revision,creado FROM analisis WHERE id=$1`, r.PathValue("id"))
	}, admin...))
	m.HandleFunc("POST /api/v1/recomendaciones/{id}/revision", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		var b struct {
			Estado string `json:"estado"`
			Nota   string `json:"nota"`
		}
		if e := body(w, r, &b); e != nil {
			return nil, e
		}
		return nil, s.Revisar(r.Context(), u, r.PathValue("id"), b.Estado, b.Nota)
	}, admin...))
	m.HandleFunc("GET /api/v1/estado/servicios", a.auth(func(w http.ResponseWriter, r *http.Request, u aplicacion.Usuario) (any, error) {
		return map[string]any{"servidor": "disponible", "postgres": "disponible", "internet": "desconocido", "ia_configurada": s.IA.Ready(), "ia_disponibilidad": "no_comprobada", "banco_real": "deshabilitado", "qr_simulado": a.QR}, nil
	}))
	m.HandleFunc("GET /api/v1/eventos", a.stream)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		o := r.Header.Get("Origin")
		if o != "" {
			if !a.Origenes[o] {
				fallo(w, aplicacion.Denegado())
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", o)
			w.Header().Add("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Last-Event-ID")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		}
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		m.ServeHTTP(w, r)
	})
}
func (a *API) stream(w http.ResponseWriter, r *http.Request) {
	u, e := a.S.Usuario(r.Context(), token(r))
	if e != nil {
		fallo(w, e)
		return
	}
	select {
	case a.eventSlots <- struct{}{}:
		defer func() { <-a.eventSlots }()
	default:
		fallo(w, dominio.E(429, "limite", "demasiados canales abiertos"))
		return
	}
	f, ok := w.(http.Flusher)
	if !ok {
		fallo(w, errors.New("SSE no disponible"))
		return
	}
	desde, _ := strconv.ParseInt(r.Header.Get("Last-Event-ID"), 10, 64)
	if desde < 0 {
		desde = 0
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(200)
	f.Flush()
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	end := time.NewTimer(50 * time.Second)
	defer end.Stop()
	for {
		_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(8 * time.Second))
		v, e := a.S.Eventos(r.Context(), u, desde)
		if e != nil {
			return
		}
		var rows []struct {
			ID         int64   `json:"id"`
			Tipo       string  `json:"tipo"`
			Referencia string  `json:"referencia"`
			Area       *string `json:"area"`
			Fecha      string  `json:"fecha"`
		}
		if json.Unmarshal(v, &rows) != nil {
			return
		}
		for _, x := range rows {
			b, _ := json.Marshal(x)
			if _, e = fmt.Fprintf(w, "id: %d\nevent: %s\ndata: %s\n\n", x.ID, x.Tipo, b); e != nil {
				return
			}
			desde = x.ID
		}
		if len(rows) == 0 {
			if _, e = fmt.Fprint(w, ": heartbeat\n\n"); e != nil {
				return
			}
		}
		f.Flush()
		select {
		case <-r.Context().Done():
			return
		case <-end.C:
			return
		case <-ticker.C:
			if _, e = a.S.Usuario(r.Context(), token(r)); e != nil {
				return
			}
		}
	}
}
