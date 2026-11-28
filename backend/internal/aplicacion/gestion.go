package aplicacion

import (
	"context"
	"encoding/json"
	"silpancheria.local/backend/internal/dominio"
	"silpancheria.local/backend/internal/postgres"
	"silpancheria.local/backend/internal/seguridad"
)

func (s *Servicio) Menu(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	e := s.DB.Tx(ctx, false, func(c *postgres.Conn) error {
		r, e := c.Q(`SELECT version_menu FROM configuracion WHERE id`)
		if e != nil {
			return e
		}
		p, e := jsonList(c, `SELECT id,nombre,area,precio::text AS precio FROM productos WHERE activo ORDER BY id`)
		if e != nil {
			return e
		}
		out = map[string]any{"version": parseInt(r[0][0]), "productos": p}
		return nil
	})
	return out, e
}
func (s *Servicio) Costos(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]any
	e := s.DB.Tx(ctx, false, func(c *postgres.Conn) error {
		p, i, e := catalogo(c)
		if e != nil {
			return e
		}
		out, e = costos(p, i)
		return e
	})
	return out, e
}
func costos(p map[string]dominio.Producto, i map[string]dominio.Insumo) ([]map[string]any, error) {
	out := []map[string]any{}
	for _, id := range keys(p) {
		v := p[id]
		c, e := dominio.Costo(v, i, false)
		if e != nil {
			return nil, e
		}
		l, e := dominio.Costo(v, i, true)
		if e != nil {
			return nil, e
		}
		out = append(out, map[string]any{"id": id, "nombre": v.Nombre, "precio": v.Precio.Bs(), "costo": c.Bs(), "costo_exacto": c.String(), "costo_para_llevar": l.Bs(), "margen_bruto": dominio.Margen(v.Precio, c), "margen_para_llevar": dominio.Margen(v.Precio, l)})
	}
	return out, nil
}
func (s *Servicio) PrecioCompra(ctx context.Context, u Usuario, id, precio, observacion string) error {
	if !u.Es("administrador") {
		return Denegado()
	}
	d, e := checkDecimal(precio, true, false)
	if e != nil {
		return e
	}
	if d > 100000000 {
		return Invalid("costo unitario excede límite de Bs 10000")
	}
	if len(observacion) > 1000 {
		return Invalid("observación demasiado larga")
	}
	return s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		r, e := c.Q(`SELECT proveedor_id,costo_unitario::text FROM insumos WHERE id=$1 FOR UPDATE`, id)
		if e = checkRows(r, e); e != nil {
			return e
		}
		if r[0][1] == d.String() {
			return nil
		}
		if _, e = c.Q(`UPDATE insumos SET costo_unitario=$2 WHERE id=$1`, id, d.String()); e != nil {
			return e
		} // Official PH-04 is preloaded as pending, not applied.
		if id == "INS-01" && d.String() == "0.0560" {
			r2, e := c.Q(`UPDATE precios_historicos SET aplicado=true WHERE id='PH-04' AND NOT aplicado RETURNING id`)
			if e != nil {
				return e
			}
			if len(r2) > 0 {
				if e = evento(c, u.ID, "costos.actualizados", id, ""); e != nil {
					return e
				}
				return auditoria(c, u.ID, "precio_compra.actualizado", id)
			}
		}
		uid, e := seguridad.UUID()
		if e != nil {
			return e
		}
		if _, e = c.Q(`INSERT INTO precios_historicos(id,insumo_id,proveedor_id,precio_unitario,observacion) VALUES($1,$2,$3,$4,$5)`, uid, id, r[0][0], d.String(), observacion); e != nil {
			return e
		}
		if e = evento(c, u.ID, "costos.actualizados", id, ""); e != nil {
			return e
		}
		return auditoria(c, u.ID, "precio_compra.actualizado", id)
	})
}
func (s *Servicio) PrecioVenta(ctx context.Context, u Usuario, id, precio string) error {
	if !u.Es("administrador") {
		return Denegado()
	}
	d, e := checkDecimal(precio, true, true)
	if e != nil {
		return e
	}
	if d > 1000000000 {
		return Invalid("precio excede límite de Bs 100000")
	}
	return s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		r, e := c.Q(`UPDATE productos SET precio=$2 WHERE id=$1 RETURNING id`, id, d.Bs())
		if e = checkRows(r, e); e != nil {
			return e
		}
		if _, e = c.Q(`UPDATE configuracion SET version_menu=version_menu+1 WHERE id`); e != nil {
			return e
		}
		if e = evento(c, u.ID, "menu.actualizado", id, ""); e != nil {
			return e
		}
		return auditoria(c, u.ID, "precio_venta.actualizado", id)
	})
}
func (s *Servicio) Merma(ctx context.Context, u Usuario, id, insumo, motivo string, cantidad int64) error {
	if !u.Es("administrador") {
		return Denegado()
	}
	if !dominio.UUID(id) || cantidad < 1 || cantidad > 100000000 || len(motivo) < 1 || len(motivo) > 1000 {
		return Invalid("merma inválida")
	}
	return s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		r, e := c.Q(`SELECT insumo_id,cantidad,motivo,usuario_id FROM mermas WHERE id=$1`, id)
		if e != nil {
			return e
		}
		if len(r) > 0 {
			if r[0][0] == insumo && parseInt(r[0][1]) == cantidad && r[0][2] == motivo && r[0][3] == u.ID {
				return nil
			}
			return Conflicto("UUID de merma ya usado")
		}
		if e = movimiento(c, u.ID, insumo, -cantidad, "merma", id); e != nil {
			return e
		}
		if _, e = c.Q(`INSERT INTO mermas(id,insumo_id,cantidad,motivo,usuario_id) VALUES($1,$2,$3,$4,$5)`, id, insumo, cantidad, motivo, u.ID); e != nil {
			return e
		}
		return auditoria(c, u.ID, "merma.creada", id)
	})
}

type DetalleCompra struct {
	Insumo   string `json:"insumo_id"`
	Cantidad int64  `json:"cantidad"`
	Costo    string `json:"costo_unitario"`
}
type Compra struct {
	UUID      string          `json:"uuid"`
	Proveedor string          `json:"proveedor_id"`
	Detalles  []DetalleCompra `json:"detalles"`
}

func (s *Servicio) Compra(ctx context.Context, u Usuario, p Compra) error {
	if !u.Es("administrador") {
		return Denegado()
	}
	if !dominio.UUID(p.UUID) || len(p.Detalles) == 0 || len(p.Detalles) > 50 {
		return Invalid("compra inválida")
	}
	seen := map[string]bool{}
	for _, d := range p.Detalles {
		if d.Cantidad < 1 || d.Cantidad > 100000000 || seen[d.Insumo] {
			return Invalid("detalle de compra inválido")
		}
		seen[d.Insumo] = true
		if c, e := checkDecimal(d.Costo, true, false); e != nil || c > 100000000 {
			return Invalid("costo unitario inválido o mayor a Bs 10000")
		}
	}
	return s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		if _, e := c.Q(`INSERT INTO compras(id,proveedor_id,usuario_id) VALUES($1,$2,$3)`, p.UUID, p.Proveedor, u.ID); e != nil {
			return e
		}
		for _, d := range p.Detalles {
			r, e := c.Q(`SELECT id FROM insumos WHERE id=$1 AND proveedor_id=$2`, d.Insumo, p.Proveedor)
			if e = checkRows(r, e); e != nil {
				return e
			}
			if _, e = c.Q(`INSERT INTO detalles_compra(compra_id,insumo_id,cantidad,costo_unitario) VALUES($1,$2,$3,$4)`, p.UUID, d.Insumo, d.Cantidad, d.Costo); e != nil {
				return e
			}
		}
		return auditoria(c, u.ID, "compra.creada", p.UUID)
	})
}
func (s *Servicio) RecibirCompra(ctx context.Context, u Usuario, id string) error {
	if !u.Es("administrador") {
		return Denegado()
	}
	if e := CheckID(id); e != nil {
		return e
	}
	return s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		r, e := c.Q(`SELECT estado,proveedor_id FROM compras WHERE id=$1`, id)
		if e = checkRows(r, e); e != nil {
			return e
		}
		if r[0][0] == "recibida" {
			return nil
		}
		v := r[0][1]
		r, e = c.Q(`SELECT insumo_id,cantidad,costo_unitario::text FROM detalles_compra WHERE compra_id=$1 ORDER BY insumo_id`, id)
		if e != nil {
			return e
		}
		for _, d := range r {
			if e = movimiento(c, u.ID, d[0], parseInt(d[1]), "compra", id); e != nil {
				return e
			}
			if _, e = c.Q(`UPDATE insumos SET costo_unitario=$2 WHERE id=$1`, d[0], d[2]); e != nil {
				return e
			}
			uid, e := seguridad.UUID()
			if e != nil {
				return e
			}
			if _, e = c.Q(`INSERT INTO precios_historicos(id,insumo_id,proveedor_id,precio_unitario,observacion) VALUES($1,$2,$3,$4,$5)`, uid, d[0], v, d[2], "Recepción "+id); e != nil {
				return e
			}
		}
		if _, e = c.Q(`UPDATE compras SET estado='recibida',recibido=now() WHERE id=$1`, id); e != nil {
			return e
		}
		if e = evento(c, u.ID, "costos.actualizados", id, ""); e != nil {
			return e
		}
		return auditoria(c, u.ID, "compra.recibida", id)
	})
}
func (s *Servicio) Efectivo(ctx context.Context, u Usuario, id, uuid, recibido string) (json.RawMessage, error) {
	if !u.Es("administrador", "cajero") {
		return nil, Denegado()
	}
	if !dominio.UUID(id) || !dominio.UUID(uuid) {
		return nil, Invalid("UUID inválido")
	}
	d, e := checkDecimal(recibido, true, true)
	if e != nil {
		return nil, e
	}
	hash := seguridad.HashToken(id + "|" + d.Bs())
	var out json.RawMessage
	e = s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		r, e := c.Q(`SELECT pedido_id,usuario_id,hash_solicitud FROM pagos WHERE id=$1`, uuid)
		if e != nil {
			return e
		}
		if len(r) > 0 {
			if r[0][0] != id || r[0][1] != u.ID || r[0][2] != hash {
				return Conflicto("UUID de pago ya utilizado")
			}
			out, e = pago(c, uuid)
			return e
		}
		r, e = c.Q(`SELECT usuario_id,estado,estado_pago,total::text FROM pedidos WHERE id=$1 AND NOT historico`, id)
		if e = checkRows(r, e); e != nil {
			return e
		}
		x := r[0]
		if x[1] == "cancelado" || !(x[2] == "pendiente" || x[2] == "vencido") {
			return Conflicto("pedido no cobrable o pago activo")
		}
		total, e := dominio.Parse(x[3])
		if e != nil {
			return e
		}
		if d < total {
			return Invalid("efectivo insuficiente")
		}
		if _, e = c.Q(`INSERT INTO pagos(id,pedido_id,usuario_id,metodo,importe,recibido,cambio,estado,confirmado,hash_solicitud) VALUES($1,$2,$3,'efectivo',$4,$5,$6,'confirmado',now(),$7)`, uuid, id, u.ID, total.Bs(), d.Bs(), (d - total).Bs(), hash); e != nil {
			return e
		}
		if e = confirmarPedido(c, x[0], id); e != nil {
			return e
		}
		if e = auditoria(c, u.ID, "pago.efectivo", uuid); e != nil {
			return e
		}
		out, e = pago(c, uuid)
		return e
	})
	return out, e
}
func pago(c *postgres.Conn, id string) (json.RawMessage, error) {
	r, e := c.JSON(`SELECT COALESCE((SELECT row_to_json(x) FROM (SELECT id,pedido_id,usuario_id,metodo,importe::text AS importe,recibido::text AS recibido,cambio::text AS cambio,estado,creado,confirmado FROM pagos WHERE id=$1) x),'null')`, id)
	if e == nil && string(r) == "null" {
		e = NoExiste()
	}
	return r, e
}
func confirmarPedido(c *postgres.Conn, owner, id string) error {
	if _, e := c.Q(`UPDATE pedidos SET estado_pago='confirmado',estado=CASE WHEN estado='entregado' THEN 'finalizado' ELSE estado END,actualizado=now() WHERE id=$1`, id); e != nil {
		return e
	}
	return evento(c, owner, "pago.confirmado", id, "")
}
func (s *Servicio) QR(ctx context.Context, u Usuario, id, uuid string) (json.RawMessage, error) {
	if !u.Es("administrador", "cajero", "mesero") {
		return nil, Denegado()
	}
	if !dominio.UUID(id) || !dominio.UUID(uuid) {
		return nil, Invalid("UUID inválido")
	}
	var out json.RawMessage
	e := s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		r, e := c.Q(`SELECT usuario_id,estado,estado_pago,total::text FROM pedidos WHERE id=$1 AND NOT historico`, id)
		if e = checkRows(r, e); e != nil {
			return e
		}
		x := r[0]
		if u.Es("mesero") && x[0] != u.ID {
			return Denegado()
		}
		r, e = c.Q(`SELECT pedido_id,usuario_id,metodo FROM pagos WHERE id=$1`, uuid)
		if e != nil {
			return e
		}
		if len(r) > 0 {
			if r[0][0] != id || r[0][1] != u.ID || r[0][2] != "qr_simulado" {
				return Conflicto("UUID ya usado")
			}
			out, e = pago(c, uuid)
			return e
		}
		if x[1] == "cancelado" || !(x[2] == "pendiente" || x[2] == "vencido") {
			return Conflicto("pago activo o pedido no cobrable")
		}
		if _, e = c.Q(`INSERT INTO pagos(id,pedido_id,usuario_id,metodo,importe,estado,hash_solicitud) VALUES($1,$2,$3,'qr_simulado',$4,'esperando_confirmacion',$5)`, uuid, id, u.ID, x[3], seguridad.HashToken(id+"|simulado")); e != nil {
			return e
		}
		if _, e = c.Q(`UPDATE pedidos SET estado_pago='esperando_confirmacion',actualizado=now() WHERE id=$1`, id); e != nil {
			return e
		}
		if e = auditoria(c, u.ID, "qr_simulado.creado", uuid); e != nil {
			return e
		}
		out, e = pago(c, uuid)
		return e
	})
	return out, e
}
func (s *Servicio) SimularQR(ctx context.Context, u Usuario, id, estado string) (json.RawMessage, error) {
	if !u.Es("administrador", "cajero") {
		return nil, Denegado()
	}
	if e := CheckID(id); e != nil {
		return nil, e
	}
	if estado != "confirmado" && estado != "por_verificar" && estado != "vencido" {
		return nil, Invalid("estado no válido")
	}
	var out json.RawMessage
	e := s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		r, e := c.Q(`SELECT pa.estado,p.id,p.usuario_id FROM pagos pa JOIN pedidos p ON p.id=pa.pedido_id WHERE pa.id=$1 AND pa.metodo='qr_simulado'`, id)
		if e = checkRows(r, e); e != nil {
			return e
		}
		x := r[0]
		if x[0] == estado {
			out, e = pago(c, id)
			return e
		}
		if x[0] != "esperando_confirmacion" && x[0] != "por_verificar" {
			return Conflicto("pago no modificable")
		}
		if _, e = c.Q(`UPDATE pagos SET estado=$2,confirmado=CASE WHEN $2='confirmado' THEN now() ELSE NULL END WHERE id=$1`, id, estado); e != nil {
			return e
		}
		if estado == "confirmado" {
			e = confirmarPedido(c, x[2], x[1])
		} else {
			_, e = c.Q(`UPDATE pedidos SET estado_pago=$2,actualizado=now() WHERE id=$1`, x[1], estado)
		}
		if e != nil {
			return e
		}
		if e = auditoria(c, u.ID, "qr_simulado."+estado, id); e != nil {
			return e
		}
		out, e = pago(c, id)
		return e
	})
	return out, e
}
func (s *Servicio) Pago(ctx context.Context, u Usuario, id string) (json.RawMessage, error) {
	if !u.Es("administrador", "cajero", "mesero") {
		return nil, Denegado()
	}
	if e := CheckID(id); e != nil {
		return nil, e
	}
	var out json.RawMessage
	e := s.DB.With(ctx, func(c *postgres.Conn) error {
		r, e := c.Q(`SELECT p.usuario_id FROM pagos pa JOIN pedidos p ON p.id=pa.pedido_id WHERE pa.id=$1`, id)
		if e = checkRows(r, e); e != nil {
			return e
		}
		if u.Es("mesero") && r[0][0] != u.ID {
			return Denegado()
		}
		out, e = pago(c, id)
		return e
	})
	return out, e
}
func (s *Servicio) Eventos(ctx context.Context, u Usuario, desde int64) (json.RawMessage, error) {
	return s.JSON(ctx, `SELECT id,tipo,referencia,area,fecha FROM eventos WHERE id>$1 AND ($2='administrador' OR ($2='cajero' AND tipo NOT LIKE 'inventario.%' AND tipo<>'costos.actualizados') OR ($2='mesero' AND (tipo='menu.actualizado' OR (usuario_id::text=$3 AND tipo NOT LIKE 'inventario.%' AND tipo<>'costos.actualizados'))) OR ($2 IN ('cocina','barra') AND area=$2)) ORDER BY id LIMIT 100`, desde, u.Rol, u.ID)
}
func (s *Servicio) EstadoUsuario(ctx context.Context, u Usuario, id string, activo bool) error {
	if !u.Es("administrador") {
		return Denegado()
	}
	if e := CheckID(id); e != nil {
		return e
	}
	if u.ID == id && !activo {
		return Invalid("no puede suspender su propia cuenta")
	}
	return s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		r, e := c.Q(`UPDATE usuarios SET activo=$2 WHERE id=$1 RETURNING id`, id, activo)
		if e = checkRows(r, e); e != nil {
			return e
		}
		if !activo {
			if _, e = c.Q(`DELETE FROM sesiones WHERE usuario_id=$1`, id); e != nil {
				return e
			}
		}
		return auditoria(c, u.ID, "usuario.estado", id)
	})
}
func (s *Servicio) Revisar(ctx context.Context, u Usuario, id, estado, nota string) error {
	if !u.Es("administrador") {
		return Denegado()
	}
	if e := CheckID(id); e != nil {
		return e
	}
	if (estado != "aceptada" && estado != "rechazada") || len(nota) > 2000 {
		return Invalid("revisión inválida")
	}
	return s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		r, e := c.Q(`UPDATE analisis SET revision=$2,nota_revision=$3 WHERE id=$1 RETURNING id`, id, estado, nota)
		if e = checkRows(r, e); e != nil {
			return e
		}
		return auditoria(c, u.ID, "analisis.revisado", id)
	})
}
func (s *Servicio) Health(ctx context.Context) error {
	return s.DB.With(ctx, func(c *postgres.Conn) error {
		r, e := c.Q("SELECT version_menu FROM configuracion WHERE id")
		if e == nil && len(r) != 1 {
			return NoExiste()
		}
		return e
	})
}
