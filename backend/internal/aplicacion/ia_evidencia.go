package aplicacion

import (
	"encoding/json"
	"errors"
	"silpancheria.local/backend/internal/dominio"
	"silpancheria.local/backend/internal/postgres"
	"strings"
)

type EvidenciaIA struct {
	Demanda json.RawMessage  `json:"demanda_base"`
	Diaria  json.RawMessage  `json:"pedidos_diarios"`
	Consumo json.RawMessage  `json:"consumo_y_mermas_por_dia"`
	Impacto json.RawMessage  `json:"impacto_por_insumo"`
	Recetas []map[string]any `json:"recetas"`
	Nota    string           `json:"nota"`
}
type TareasIA struct {
	Compras   string `json:"compras"`
	Demanda   string `json:"demanda"`
	Anomalias string `json:"anomalias"`
	Impacto   string `json:"impacto"`
}
type PronosticoIA struct {
	ProductoID string `json:"producto_id"`
	Cantidad   *int64 `json:"cantidad"`
	Fundamento string `json:"fundamento"`
}

func cargarEvidencia(c *postgres.Conn, out *EntradaIA, productos map[string]dominio.Producto) error {
	v := &out.Evidencia
	v.Nota = "Jornadas cerradas con pedidos no cancelados observados (hasta 14 fechas, Bolivia); no se imputan días sin datos ni se usan jornadas parciales para pronosticar. Consumo teórico de recetas actuales; merma registrada no equivale a pérdida inexplicada. Sin conteos físicos independientes. Impacto por cambio aislado de insumo respecto del último precio aplicado distinto del actual."
	const dias = `WITH diarios AS (SELECT (p.creado AT TIME ZONE 'America/La_Paz')::date AS dia,d.producto_id,sum(d.cantidad)::bigint AS cantidad FROM pedidos p JOIN detalles_pedido d ON d.pedido_id=p.id WHERE p.estado<>'cancelado' GROUP BY 1,2), dias AS (SELECT DISTINCT dia FROM diarios WHERE dia<(now() AT TIME ZONE 'America/La_Paz')::date ORDER BY dia DESC LIMIT 14) `
	var e error
	v.Demanda, e = jsonList(c, dias+`SELECT p.id AS producto_id,p.nombre,(SELECT count(*) FROM dias) AS dias_observados,CASE WHEN (SELECT count(*) FROM dias)>0 THEN round(COALESCE(sum(d.cantidad),0)::numeric/(SELECT count(*) FROM dias),0)::bigint END AS cantidad_media FROM productos p LEFT JOIN diarios d ON d.producto_id=p.id AND d.dia IN (SELECT dia FROM dias) WHERE p.activo GROUP BY p.id,p.nombre ORDER BY p.id`)
	if e != nil {
		return e
	}
	v.Diaria, e = jsonList(c, dias+`SELECT dia,producto_id,cantidad FROM diarios WHERE dia IN (SELECT dia FROM dias) OR dia=(now() AT TIME ZONE 'America/La_Paz')::date ORDER BY dia,producto_id`)
	if e != nil {
		return e
	}
	v.Consumo, e = jsonList(c, `WITH usos AS (SELECT (p.creado AT TIME ZONE 'America/La_Paz')::date dia,r.insumo_id,sum(d.cantidad*r.cantidad)::bigint teorico FROM pedidos p JOIN detalles_pedido d ON d.pedido_id=p.id JOIN recetas r ON r.producto_id=d.producto_id WHERE p.estado<>'cancelado' GROUP BY 1,2 UNION ALL SELECT (p.creado AT TIME ZONE 'America/La_Paz')::date,'INS-13',sum(d.cantidad)::bigint FROM pedidos p JOIN detalles_pedido d ON d.pedido_id=p.id WHERE p.estado<>'cancelado' AND p.modalidad='para_llevar' AND d.area='cocina' GROUP BY 1), t AS (SELECT dia,insumo_id,sum(teorico)::bigint teorico FROM usos GROUP BY 1,2), m AS (SELECT (fecha AT TIME ZONE 'America/La_Paz')::date dia,insumo_id,sum(cantidad)::bigint merma FROM mermas GROUP BY 1,2) SELECT COALESCE(t.dia,m.dia) dia,COALESCE(t.insumo_id,m.insumo_id) insumo_id,i.unidad,t.teorico,m.merma,CASE WHEN t.teorico>0 AND m.merma IS NOT NULL THEN round(m.merma::numeric*100/t.teorico,1) END AS porcentaje_merma_sobre_consumo FROM t FULL JOIN m USING(dia,insumo_id) JOIN insumos i ON i.id=COALESCE(t.insumo_id,m.insumo_id) ORDER BY dia DESC,insumo_id LIMIT 250`)
	if e != nil {
		return e
	}
	v.Impacto, e = jsonList(c, `WITH c AS (SELECT r.producto_id,sum(r.cantidad*i.costo_unitario) costo FROM recetas r JOIN insumos i ON i.id=r.insumo_id GROUP BY 1), cambios AS (SELECT i.id,i.costo_unitario actual,h.precio_unitario anterior FROM insumos i JOIN LATERAL (SELECT precio_unitario FROM precios_historicos WHERE aplicado AND insumo_id=i.id AND precio_unitario<>i.costo_unitario ORDER BY fecha DESC,id DESC LIMIT 1) h ON true) SELECT p.id producto_id,i.id insumo_id,i.anterior::text precio_insumo_anterior,i.actual::text precio_insumo_actual,round(r.cantidad*(i.actual-i.anterior),4)::text delta_costo,round(c.costo-r.cantidad*(i.actual-i.anterior),2)::text costo_sin_cambio,round(c.costo,2)::text costo_actual,round(100*(p.precio-c.costo+r.cantidad*(i.actual-i.anterior))/p.precio,1)::text margen_sin_cambio,round(100*(p.precio-c.costo)/p.precio,1)::text margen_actual FROM cambios i JOIN recetas r ON r.insumo_id=i.id JOIN productos p ON p.id=r.producto_id JOIN c ON c.producto_id=p.id WHERE p.activo ORDER BY i.id,p.id`)
	if e != nil {
		return e
	}
	v.Recetas = []map[string]any{}
	for _, id := range keys(productos) {
		p := productos[id]
		v.Recetas = append(v.Recetas, map[string]any{"producto_id": id, "area": p.Area, "receta": p.Receta})
	}
	return nil
}
func validarTareas(r ResultadoIA, e EntradaIA) error {
	for _, s := range []string{r.Tareas.Compras, r.Tareas.Demanda, r.Tareas.Anomalias, r.Tareas.Impacto} {
		if strings.TrimSpace(s) == "" || len(s) > 12000 {
			return errors.New("IA no completó las cuatro tareas")
		}
	}
	var base []struct {
		ID   string `json:"producto_id"`
		Dias int    `json:"dias_observados"`
	}
	if len(e.Evidencia.Demanda) > 0 && json.Unmarshal(e.Evidencia.Demanda, &base) != nil {
		return errors.New("evidencia de demanda inválida")
	}
	dias := map[string]int{}
	for _, b := range base {
		dias[b.ID] = b.Dias
	}
	valid := map[string]bool{}
	for _, p := range e.Costos {
		if id, ok := p["id"].(string); ok {
			valid[id] = true
		}
	}
	if len(r.Pronostico) != len(valid) {
		return errors.New("IA no completó pronóstico del menú")
	}
	for _, p := range r.Pronostico {
		if !valid[p.ProductoID] || strings.TrimSpace(p.Fundamento) == "" || (p.Cantidad != nil && (*p.Cantidad < 0 || *p.Cantidad > 1000000)) {
			return errors.New("pronóstico IA inválido")
		}
		if n, ok := dias[p.ProductoID]; ok && n == 0 && p.Cantidad != nil {
			return errors.New("pronóstico sin historial observado")
		}
		delete(valid, p.ProductoID)
	}
	return nil
}
