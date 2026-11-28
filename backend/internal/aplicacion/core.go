package aplicacion

import (
	"context"
	"encoding/json"
	"errors"
	"silpancheria.local/backend/internal/dominio"
	"silpancheria.local/backend/internal/postgres"
	"silpancheria.local/backend/internal/seguridad"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Servicio struct {
	DB *postgres.DB
	IA IAConfig
}
type Usuario struct {
	ID      string `json:"id"`
	Usuario string `json:"usuario"`
	Nombre  string `json:"nombre"`
	Rol     string `json:"rol"`
}

func (u Usuario) Es(roles ...string) bool {
	for _, r := range roles {
		if u.Rol == r {
			return true
		}
	}
	return false
}
func Denegado() error          { return dominio.E(403, "prohibido", "permiso insuficiente") }
func NoExiste() error          { return dominio.E(404, "no_encontrado", "registro no encontrado") }
func Invalid(m string) error   { return dominio.E(400, "entrada_invalida", m) }
func Conflicto(m string) error { return dominio.E(409, "conflicto", m) }
func (s *Servicio) Usuario(ctx context.Context, token string) (Usuario, error) {
	var u Usuario
	if len(token) != 64 {
		return u, dominio.E(401, "no_autenticado", "sesión inválida")
	}
	e := s.DB.With(ctx, func(c *postgres.Conn) error {
		r, e := c.Q(`SELECT u.id,u.usuario,u.nombre,u.rol FROM sesiones s JOIN usuarios u ON u.id=s.usuario_id WHERE s.hash=$1 AND s.vence>now() AND u.activo`, seguridad.HashToken(token))
		if e != nil {
			return e
		}
		if len(r) == 0 {
			return dominio.E(401, "no_autenticado", "sesión inválida o vencida")
		}
		u = Usuario{r[0][0], r[0][1], r[0][2], r[0][3]}
		return nil
	})
	return u, e
}
func (s *Servicio) Login(ctx context.Context, usuario, password string) (map[string]any, error) {
	if len(usuario) > 80 || len(password) > 256 {
		return nil, Invalid("credenciales inválidas")
	}
	var u Usuario
	var hash string
	e := s.DB.With(ctx, func(c *postgres.Conn) error {
		r, e := c.Q(`SELECT id,usuario,nombre,rol,password_hash FROM usuarios WHERE usuario=$1 AND activo`, usuario)
		if e != nil {
			return e
		}
		if len(r) > 0 {
			u = Usuario{r[0][0], r[0][1], r[0][2], r[0][3]}
			hash = r[0][4]
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	if hash == "" { // Do comparable Argon2 work to reduce username enumeration timing.
		_, _ = seguridad.Password("dummy-password-never-valid")
		return nil, dominio.E(401, "credenciales_invalidas", "credenciales inválidas")
	}
	if !seguridad.Verificar(password, hash) {
		return nil, dominio.E(401, "credenciales_invalidas", "credenciales inválidas")
	}
	token, e := seguridad.Token()
	if e != nil {
		return nil, e
	}
	e = s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		r, e := c.Q(`INSERT INTO sesiones(hash,usuario_id,vence) SELECT $1,id,now()+interval '12 hours' FROM usuarios WHERE id=$2 AND activo AND password_hash=$3 RETURNING hash`, seguridad.HashToken(token), u.ID, hash)
		if e != nil {
			return e
		}
		if len(r) == 0 {
			return Denegado()
		}
		return auditoria(c, u.ID, "login", u.ID)
	})
	return map[string]any{"token": token, "tipo": "Bearer", "expires_in": 43200, "usuario": u}, e
}
func (s *Servicio) Logout(ctx context.Context, token string) error {
	return s.DB.With(ctx, func(c *postgres.Conn) error {
		_, e := c.Q("DELETE FROM sesiones WHERE hash=$1", seguridad.HashToken(token))
		return e
	})
}
func (s *Servicio) CrearUsuario(ctx context.Context, actor, usuario, nombre, rol, password string) (Usuario, error) {
	var u Usuario
	usuario = strings.TrimSpace(usuario)
	nombre = strings.TrimSpace(nombre)
	if usuario == "" || len(usuario) > 80 || nombre == "" || len(nombre) > 200 || !(Usuario{Rol: rol}).Es("administrador", "cajero", "mesero", "cocina", "barra") {
		return u, Invalid("usuario, nombre o rol inválido")
	}
	h, e := seguridad.Password(password)
	if e != nil {
		return u, Invalid(e.Error())
	}
	id, e := seguridad.UUID()
	if e != nil {
		return u, e
	}
	u = Usuario{id, usuario, nombre, rol}
	e = s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		_, e := c.Q(`INSERT INTO usuarios(id,usuario,nombre,rol,password_hash) VALUES($1,$2,$3,$4,$5)`, id, usuario, nombre, rol, h)
		if e != nil {
			return e
		}
		return auditoria(c, actor, "usuario.creado", id)
	})
	return u, e
}
func auditoria(c *postgres.Conn, u, accion, ref string) error {
	_, e := c.Q(`INSERT INTO registros_auditoria(usuario_id,accion,referencia) VALUES(NULLIF($1,'')::uuid,$2,$3)`, u, accion, ref)
	return e
}
func evento(c *postgres.Conn, u, tipo, ref, area string) error {
	_, e := c.Q(`INSERT INTO eventos(tipo,referencia,usuario_id,area) VALUES($1,$2,NULLIF($3,'')::uuid,NULLIF($4,''))`, tipo, ref, u, area)
	return e
}
func parseInt(s string) int64 { v, _ := strconv.ParseInt(s, 10, 64); return v }
func catalogo(c *postgres.Conn) (map[string]dominio.Producto, map[string]dominio.Insumo, error) {
	p := map[string]dominio.Producto{}
	i := map[string]dominio.Insumo{}
	r, e := c.Q(`SELECT id,nombre,unidad,proveedor_id,costo_unitario::text,stock,stock_minimo FROM insumos ORDER BY id`)
	if e != nil {
		return nil, nil, e
	}
	for _, x := range r {
		d, e := dominio.Parse(x[4])
		if e != nil {
			return nil, nil, e
		}
		i[x[0]] = dominio.Insumo{ID: x[0], Nombre: x[1], Unidad: x[2], Proveedor: x[3], Costo: d, Stock: parseInt(x[5]), Minimo: parseInt(x[6])}
	}
	r, e = c.Q(`SELECT id,nombre,area,precio::text FROM productos WHERE activo ORDER BY id`)
	if e != nil {
		return nil, nil, e
	}
	for _, x := range r {
		d, e := dominio.Parse(x[3])
		if e != nil {
			return nil, nil, e
		}
		p[x[0]] = dominio.Producto{ID: x[0], Nombre: x[1], Area: x[2], Precio: d, Receta: map[string]int64{}}
	}
	r, e = c.Q(`SELECT producto_id,insumo_id,cantidad FROM recetas`)
	if e != nil {
		return nil, nil, e
	}
	for _, x := range r {
		if v, ok := p[x[0]]; ok {
			v.Receta[x[1]] = parseInt(x[2])
		}
	}
	return p, i, nil
}
func keys[V any](m map[string]V) []string {
	r := make([]string, 0, len(m))
	for k := range m {
		r = append(r, k)
	}
	sort.Strings(r)
	return r
}
func jsonList(c *postgres.Conn, query string, args ...any) (json.RawMessage, error) {
	return c.JSON(`SELECT COALESCE(json_agg(x),'[]'::json) FROM (`+query+`) x`, args...)
}

const pedidoSelect = `SELECT p.id AS uuid,p.numero,p.nombre_cliente,p.apellido_cliente,p.usuario_id,p.modalidad,p.mesa,p.observaciones,p.dispositivo_id,p.fecha_local,p.creado,p.actualizado,p.estado,p.estado_pago,p.total::text AS total,p.costo_total::text AS costo_total_exacto,round(p.costo_total,2)::text AS costo_total,round(p.total-p.costo_total,2)::text AS ganancia_bruta,round((p.total-p.costo_total)*100/NULLIF(p.total,0),1)::text AS margen_bruto,p.historico,COALESCE((SELECT bool_and(c.estado='listo') FROM comandas c WHERE c.pedido_id=p.id),false) AS listo,(SELECT COALESCE(json_agg(d ORDER BY d.id),'[]') FROM (SELECT id,producto_id,nombre_producto,area,cantidad,precio_unitario::text AS precio_unitario,costo_unitario::text AS costo_unitario_exacto,round(costo_unitario,2)::text AS costo_unitario,(precio_unitario*cantidad)::text AS subtotal,observaciones FROM detalles_pedido WHERE pedido_id=p.id) d) AS detalles,(SELECT COALESCE(json_agg(c ORDER BY c.area),'[]') FROM (SELECT id,area,estado,creado,inicio,finalizado FROM comandas WHERE pedido_id=p.id) c) AS comandas FROM pedidos p`

func pedido(c *postgres.Conn, id string) (json.RawMessage, error) {
	r, e := c.JSON(`SELECT COALESCE((SELECT row_to_json(x) FROM (`+pedidoSelect+` WHERE p.id=$1) x),'null')`, id)
	if e == nil && string(r) == "null" {
		e = NoExiste()
	}
	return r, e
}
func (s *Servicio) Pedido(ctx context.Context, u Usuario, id string) (json.RawMessage, error) {
	if !dominio.UUID(id) {
		return nil, Invalid("UUID inválido")
	}
	var out json.RawMessage
	e := s.DB.Tx(ctx, false, func(c *postgres.Conn) error {
		r, e := c.Q(`SELECT COALESCE(usuario_id::text,'') FROM pedidos WHERE id=$1`, id)
		if e != nil {
			return e
		}
		if len(r) == 0 {
			return NoExiste()
		}
		if !u.Es("administrador", "cajero") && !(u.Es("mesero") && r[0][0] == u.ID) {
			return Denegado()
		}
		out, e = pedido(c, id)
		return e
	})
	return out, e
}
func (s *Servicio) CrearPedido(ctx context.Context, u Usuario, p dominio.Pedido) (json.RawMessage, error) {
	if !u.Es("administrador", "cajero", "mesero") {
		return nil, Denegado()
	}
	if e := dominio.Validar(&p); e != nil {
		return nil, e
	}
	var fecha any
	if p.FechaLocal != "" {
		t, e := time.Parse(time.RFC3339, p.FechaLocal)
		if e != nil {
			return nil, Invalid("fecha_local debe ser RFC3339")
		}
		fecha = t.UTC().Format(time.RFC3339Nano)
	}
	b, e := json.Marshal(p)
	if e != nil {
		return nil, e
	}
	hash := seguridad.HashToken(string(b))
	var out json.RawMessage
	e = s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		r, e := c.Q(`SELECT usuario_id,hash_solicitud FROM pedidos WHERE id=$1`, p.UUID)
		if e != nil {
			return e
		}
		if len(r) > 0 {
			if r[0][0] != u.ID {
				return Denegado()
			}
			if r[0][1] != hash {
				return Conflicto("UUID ya registrado con otro contenido")
			}
			out, e = pedido(c, p.UUID)
			return e
		}
		var mesa any
		if p.Mesa != nil {
			mesa = *p.Mesa
			r, e = c.Q(`SELECT numero FROM mesas WHERE numero=$1 AND activo`, mesa)
			if e != nil {
				return e
			}
			if len(r) == 0 {
				return Invalid("mesa inexistente o inactiva")
			}
		} // Locks all 13 insumos, ordered, before reading stock. Advisory lock also serializes price updates.
		if _, e = c.Q(`SELECT id FROM insumos ORDER BY id FOR UPDATE`); e != nil {
			return e
		}
		prod, ins, e := catalogo(c)
		if e != nil {
			return e
		}
		calc, e := dominio.Calcular(p, prod, ins)
		if e != nil {
			return e
		}
		_, e = c.Q(`INSERT INTO pedidos(id,numero,nombre_cliente,apellido_cliente,usuario_id,modalidad,mesa,observaciones,dispositivo_id,fecha_local,total,costo_total,hash_solicitud) VALUES($1,'PED-'||nextval('pedidos_numero'),$2,$3,$4,$5,$6,$7,NULLIF($8,''),$9,$10,$11,$12)`, p.UUID, p.Nombre, p.Apellido, u.ID, p.Modalidad, mesa, p.Observaciones, p.Dispositivo, fecha, calc.Total.Bs(), calc.Costo.String(), hash)
		if e != nil {
			return e
		}
		areas := map[string]bool{}
		for _, l := range calc.Lineas {
			_, e = c.Q(`INSERT INTO detalles_pedido(pedido_id,producto_id,nombre_producto,area,cantidad,precio_unitario,costo_unitario,observaciones) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`, p.UUID, l.ProductoID, l.Nombre, l.Area, l.Cantidad, l.Precio.Bs(), l.Costo.String(), l.Observaciones)
			if e != nil {
				return e
			}
			areas[l.Area] = true
		}
		for _, id := range keys(calc.Consumo) {
			if e = movimiento(c, u.ID, id, -calc.Consumo[id], "pedido", p.UUID); e != nil {
				return e
			}
		}
		for _, a := range keys(areas) {
			id, e := seguridad.UUID()
			if e != nil {
				return e
			}
			if _, e = c.Q(`INSERT INTO comandas(id,pedido_id,area) VALUES($1,$2,$3)`, id, p.UUID, a); e != nil {
				return e
			}
			if e = evento(c, u.ID, "comanda.creada", id, a); e != nil {
				return e
			}
		}
		if e = auditoria(c, u.ID, "pedido.creado", p.UUID); e != nil {
			return e
		}
		if e = evento(c, u.ID, "pedido.creado", p.UUID, ""); e != nil {
			return e
		}
		out, e = pedido(c, p.UUID)
		return e
	})
	return out, e
}
func movimiento(c *postgres.Conn, u, id string, delta int64, tipo, ref string) error {
	r, e := c.Q(`SELECT stock,stock_minimo FROM insumos WHERE id=$1 FOR UPDATE`, id)
	if e != nil {
		return e
	}
	if len(r) == 0 {
		return NoExiste()
	}
	antes := parseInt(r[0][0])
	despues := antes + delta
	if despues < 0 {
		return Conflicto("stock insuficiente: " + id)
	}
	if _, e = c.Q(`UPDATE insumos SET stock=$2 WHERE id=$1`, id, despues); e != nil {
		return e
	}
	if _, e = c.Q(`INSERT INTO movimientos_inventario(insumo_id,tipo,cantidad,stock_anterior,stock_resultante,referencia,usuario_id) VALUES($1,$2,$3,$4,$5,$6,$7)`, id, tipo, delta, antes, despues, ref, u); e != nil {
		return e
	}
	if e = evento(c, u, "inventario.actualizado", id, ""); e != nil {
		return e
	}
	if despues < parseInt(r[0][1]) {
		return evento(c, u, "inventario.alerta", id, "")
	}
	return nil
}
func (s *Servicio) Pedidos(ctx context.Context, u Usuario, limit, offset int) (json.RawMessage, error) {
	if !u.Es("administrador", "cajero", "mesero") {
		return nil, Denegado()
	}
	var out json.RawMessage
	e := s.DB.With(ctx, func(c *postgres.Conn) error {
		var e error
		out, e = jsonList(c, pedidoSelect+` WHERE ($1='todos' OR p.usuario_id::text=$1) ORDER BY p.creado DESC,p.numero DESC LIMIT $2 OFFSET $3`, func() string {
			if u.Es("mesero") {
				return u.ID
			}
			return "todos"
		}(), limit, offset)
		return e
	})
	return out, e
}

const comandaSelect = `SELECT c.id,c.pedido_id,p.numero,p.modalidad,p.mesa,c.area,c.estado,c.creado,c.inicio,c.finalizado,p.observaciones,(SELECT COALESCE(json_agg(d ORDER BY d.id),'[]') FROM (SELECT id,producto_id,nombre_producto,cantidad,observaciones FROM detalles_pedido WHERE pedido_id=c.pedido_id AND area=c.area) d) AS detalles FROM comandas c JOIN pedidos p ON p.id=c.pedido_id`

func (s *Servicio) Comandas(ctx context.Context, u Usuario, id string, limit, offset int) (json.RawMessage, error) {
	if !u.Es("administrador", "cajero", "cocina", "barra") {
		return nil, Denegado()
	}
	area := "todas"
	if u.Es("cocina", "barra") {
		area = u.Rol
	}
	var out json.RawMessage
	e := s.DB.With(ctx, func(c *postgres.Conn) error {
		var e error
		if id != "" {
			if !dominio.UUID(id) {
				return Invalid("UUID inválido")
			}
			out, e = c.JSON(`SELECT COALESCE((SELECT row_to_json(x) FROM (`+comandaSelect+` WHERE ($1='todas' OR c.area=$1) AND c.id=$2) x),'null')`, area, id)
			if e == nil && string(out) == "null" {
				return NoExiste()
			}
			return e
		}
		out, e = jsonList(c, comandaSelect+` WHERE ($1='todas' OR c.area=$1) ORDER BY c.creado DESC,c.id LIMIT $2 OFFSET $3`, area, limit, offset)
		return e
	})
	return out, e
}
func (s *Servicio) EstadoComanda(ctx context.Context, u Usuario, id, estado string) (json.RawMessage, error) {
	if !u.Es("administrador", "cocina", "barra") {
		return nil, Denegado()
	}
	if !dominio.UUID(id) {
		return nil, Invalid("UUID inválido")
	}
	e := s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		r, e := c.Q(`SELECT c.area,c.estado,c.pedido_id,p.usuario_id FROM comandas c JOIN pedidos p ON p.id=c.pedido_id WHERE c.id=$1`, id)
		if e != nil {
			return e
		}
		if len(r) == 0 {
			return NoExiste()
		}
		x := r[0]
		if !u.Es("administrador") && u.Rol != x[0] {
			return Denegado()
		}
		if estado == x[1] {
			return nil
		}
		if !dominio.TransicionComanda(x[1], estado) {
			return Conflicto("transición de comanda inválida")
		}
		if _, e = c.Q(`UPDATE comandas SET estado=$2,inicio=CASE WHEN $2='en_preparacion' THEN now() ELSE inicio END,finalizado=CASE WHEN $2='listo' THEN now() ELSE finalizado END WHERE id=$1`, id, estado); e != nil {
			return e
		}
		if _, e = c.Q(`UPDATE pedidos SET actualizado=now() WHERE id=$1`, x[2]); e != nil {
			return e
		}
		if e = evento(c, x[3], "comanda.actualizada", id, x[0]); e != nil {
			return e
		}
		if estado == "listo" {
			if e = evento(c, x[3], "comanda.lista", id, x[0]); e != nil {
				return e
			}
			r, e = c.Q(`SELECT bool_and(estado='listo') FROM comandas WHERE pedido_id=$1`, x[2])
			if e != nil {
				return e
			}
			if len(r) > 0 && r[0][0] == "t" {
				if e = evento(c, x[3], "pedido.listo", x[2], ""); e != nil {
					return e
				}
			}
		}
		return auditoria(c, u.ID, "comanda."+estado, id)
	})
	if e != nil {
		return nil, e
	}
	return s.Comandas(ctx, u, id, 1, 0)
}
func (s *Servicio) Entrega(ctx context.Context, u Usuario, id string) (json.RawMessage, error) {
	if !u.Es("administrador", "cajero", "mesero") {
		return nil, Denegado()
	}
	if !dominio.UUID(id) {
		return nil, Invalid("UUID inválido")
	}
	var out json.RawMessage
	e := s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		r, e := c.Q(`SELECT usuario_id,estado,estado_pago FROM pedidos WHERE id=$1 AND NOT historico`, id)
		if e != nil {
			return e
		}
		if len(r) == 0 {
			return NoExiste()
		}
		x := r[0]
		if u.Es("mesero") && x[0] != u.ID {
			return Denegado()
		}
		if x[1] == "entregado" || x[1] == "finalizado" {
			out, e = pedido(c, id)
			return e
		}
		if x[1] != "aceptado" {
			return Conflicto("pedido no entregable")
		}
		r, e = c.Q(`SELECT bool_and(estado='listo') FROM comandas WHERE pedido_id=$1`, id)
		if e != nil {
			return e
		}
		if len(r) == 0 || r[0][0] != "t" {
			return Conflicto("no todas las comandas están listas")
		}
		estado := "entregado"
		if x[2] == "confirmado" {
			estado = "finalizado"
		}
		if _, e = c.Q(`UPDATE pedidos SET estado=$2,actualizado=now() WHERE id=$1`, id, estado); e != nil {
			return e
		}
		if e = evento(c, x[0], "pedido.actualizado", id, ""); e != nil {
			return e
		}
		if e = auditoria(c, u.ID, "pedido.entregado", id); e != nil {
			return e
		}
		out, e = pedido(c, id)
		return e
	})
	return out, e
}
func (s *Servicio) Cancelar(ctx context.Context, u Usuario, id string) (json.RawMessage, error) {
	if !u.Es("administrador") {
		return nil, Denegado()
	}
	if !dominio.UUID(id) {
		return nil, Invalid("UUID inválido")
	}
	var out json.RawMessage
	e := s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		r, e := c.Q(`SELECT usuario_id,estado,estado_pago FROM pedidos WHERE id=$1 AND NOT historico`, id)
		if e != nil {
			return e
		}
		if len(r) == 0 {
			return NoExiste()
		}
		x := r[0]
		if x[1] == "cancelado" {
			out, e = pedido(c, id)
			return e
		}
		if x[1] != "aceptado" || x[2] != "pendiente" {
			return Conflicto("solo se cancela pedido pendiente de pago y no entregado")
		}
		r, e = c.Q(`SELECT bool_and(estado='pendiente') FROM comandas WHERE pedido_id=$1`, id)
		if e != nil {
			return e
		}
		if len(r) == 0 || r[0][0] != "t" {
			return Conflicto("preparación iniciada: requiere procedimiento manual de merma")
		}
		r, e = c.Q(`SELECT insumo_id,-sum(cantidad)::bigint FROM movimientos_inventario WHERE tipo='pedido' AND referencia=$1 GROUP BY insumo_id ORDER BY insumo_id`, id)
		if e != nil {
			return e
		}
		for _, m := range r {
			if e = movimiento(c, u.ID, m[0], parseInt(m[1]), "reversion", id); e != nil {
				return e
			}
		}
		if _, e = c.Q(`UPDATE comandas SET estado='cancelado' WHERE pedido_id=$1`, id); e != nil {
			return e
		}
		if _, e = c.Q(`UPDATE pedidos SET estado='cancelado',estado_pago='cancelado',actualizado=now() WHERE id=$1`, id); e != nil {
			return e
		}
		if e = auditoria(c, u.ID, "pedido.cancelado", id); e != nil {
			return e
		}
		if e = evento(c, x[0], "pedido.actualizado", id, ""); e != nil {
			return e
		}
		out, e = pedido(c, id)
		return e
	})
	return out, e
}
func (s *Servicio) JSON(ctx context.Context, query string, args ...any) (json.RawMessage, error) {
	var out json.RawMessage
	e := s.DB.With(ctx, func(c *postgres.Conn) error { var e error; out, e = jsonList(c, query, args...); return e })
	return out, e
}
func IsConflict(e error) bool {
	var p *postgres.Error
	return errors.As(e, &p) && (p.State == "23505" || p.State == "23503" || p.State == "23514")
}
func CheckID(id string) error {
	if !dominio.UUID(id) {
		return Invalid("UUID inválido")
	}
	return nil
}
func checkDecimal(s string, positive bool, cent bool) (dominio.Dinero, error) {
	d, e := dominio.Parse(s)
	if e != nil || (positive && d <= 0) || (cent && int64(d)%100 != 0) {
		return 0, Invalid("importe inválido o precisión no permitida")
	}
	return d, nil
}
func raw(v any) string { b, _ := json.Marshal(v); return string(b) }
func checkRows(r [][]string, e error) error {
	if e != nil {
		return e
	}
	if len(r) == 0 {
		return NoExiste()
	}
	return nil
}
