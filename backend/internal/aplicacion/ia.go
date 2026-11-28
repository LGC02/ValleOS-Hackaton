package aplicacion

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"silpancheria.local/backend/internal/dominio"
	"silpancheria.local/backend/internal/postgres"
	"silpancheria.local/backend/internal/seguridad"
	"strings"
	"time"
)

type IAConfig struct {
	Enabled             bool
	Key, BaseURL, Model string
	Timeout             time.Duration
}

func (c IAConfig) Ready() bool { return c.Enabled && c.Key != "" && c.Model != "" && c.BaseURL != "" }

type EntradaIA struct {
	Costos    []map[string]any `json:"costos"`
	Stock     []map[string]any `json:"inventario"`
	Historial json.RawMessage  `json:"precios_historicos"`
	Ventas    json.RawMessage  `json:"cantidades_pedidas"`
	Mermas    json.RawMessage  `json:"mermas"`
}

func (s *Servicio) entrada(ctx context.Context) (EntradaIA, error) {
	var out EntradaIA
	e := s.DB.Tx(ctx, false, func(c *postgres.Conn) error {
		p, i, e := catalogo(c)
		if e != nil {
			return e
		}
		out.Costos, e = costos(p, i)
		if e != nil {
			return e
		}
		out.Stock = []map[string]any{}
		for _, id := range keys(i) {
			v := i[id]
			f := v.Minimo - v.Stock
			if f < 0 {
				f = 0
			}
			out.Stock = append(out.Stock, map[string]any{"id": id, "nombre": v.Nombre, "unidad": v.Unidad, "stock": v.Stock, "minimo": v.Minimo, "faltante": f, "costo_unitario": v.Costo.String(), "costo_reposicion_minimo": (dominio.Dinero(f) * v.Costo).Bs()})
		}
		out.Historial, e = jsonList(c, `SELECT insumo_id,fecha,precio_unitario::text AS precio_unitario FROM precios_historicos WHERE aplicado ORDER BY fecha DESC LIMIT 100`)
		if e != nil {
			return e
		}
		out.Ventas, e = jsonList(c, `SELECT d.producto_id,sum(d.cantidad)::bigint AS cantidad FROM detalles_pedido d JOIN pedidos p ON p.id=d.pedido_id WHERE p.estado<>'cancelado' GROUP BY d.producto_id ORDER BY d.producto_id`)
		if e != nil {
			return e
		}
		out.Mermas, e = jsonList(c, `SELECT insumo_id,sum(cantidad)::bigint AS cantidad FROM mermas GROUP BY insumo_id ORDER BY insumo_id`)
		return e
	})
	return out, e
}
func Tradicional(e EntradaIA) map[string]any {
	alertas := []map[string]any{}
	ajustes := []map[string]any{}
	for _, v := range e.Stock {
		if f, ok := v["faltante"].(int64); ok && f > 0 {
			alertas = append(alertas, map[string]any{"insumo_id": v["id"], "cantidad": f, "unidad": v["unidad"], "costo_reposicion_minimo": v["costo_reposicion_minimo"], "accion": "Reponer hasta stock mínimo"})
		}
	}
	for _, v := range e.Costos {
		c, err := dominio.Parse(v["costo_exacto"].(string))
		if err != nil {
			continue
		}
		p, err := dominio.Parse(v["precio"].(string))
		if err != nil || p <= 0 {
			continue
		} // Rule: 55% minimum gross margin, round upward to cent.
		targetCents := (int64(c)*100 + 4500 - 1) / 4500
		target := dominio.Dinero(targetCents * 100)
		if p < target {
			ajustes = append(ajustes, map[string]any{"producto_id": v["id"], "precio_actual": p.Bs(), "precio_para_margen_55": target.Bs(), "margen_actual": v["margen_bruto"], "accion": "Evaluar ajuste; no automático"})
		}
	}
	return map[string]any{"metodo": "tradicional", "regla": "Reponer hasta stock mínimo y evaluar precio que alcance 55% de margen bruto (umbral configurable en futura versión)", "alertas": alertas, "ajustes": ajustes, "limitacion": "No estima demanda futura ni utilidad neta; requiere revisión humana"}
}

const PromptVersion = "impacto-v1"
const SystemPrompt = `Eres asesor de una silpanchería. Usa únicamente la entrada JSON agregada. Analiza el impacto de los precios de insumos, prioriza reposición y compara alternativas de precio/compra sin modificar nada. Las cifras deterministas del servidor son la autoridad. No inventes demanda, datos ni resultados. Responde SOLO un objeto JSON con diagnostico (texto), recomendaciones (lista de objetos con prioridad, referencia, accion, justificacion, impacto_estimado y alternativas como textos), limitaciones (lista de textos). Prioridad: alta, media o baja. Explica incertidumbre. Toda acción requiere revisión humana.`

type Recomendacion struct {
	Prioridad     string `json:"prioridad"`
	Referencia    string `json:"referencia"`
	Accion        string `json:"accion"`
	Justificacion string `json:"justificacion"`
	Impacto       string `json:"impacto_estimado"`
	Alternativas  string `json:"alternativas"`
}
type ResultadoIA struct {
	Diagnostico     string          `json:"diagnostico"`
	Recomendaciones []Recomendacion `json:"recomendaciones"`
	Limitaciones    []string        `json:"limitaciones"`
}

func (c IAConfig) Analizar(ctx context.Context, e EntradaIA) (ResultadoIA, error) {
	var out ResultadoIA
	if !c.Ready() {
		return out, errors.New("IA sin configurar")
	}
	u, err := url.Parse(c.BaseURL)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return out, errors.New("IA_BASE_URL debe ser HTTPS sin credenciales ni parámetros")
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/chat/completions"
	body := map[string]any{"model": c.Model, "messages": []map[string]string{{"role": "system", "content": SystemPrompt}, {"role": "user", "content": raw(e)}}, "response_format": map[string]string{"type": "json_object"}}
	b, err := json.Marshal(body)
	if err != nil {
		return out, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(b))
	if err != nil {
		return out, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Key)
	req.Header.Set("Content-Type", "application/json")
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	client := http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return out, errors.New("proveedor IA no disponible")
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return out, fmt.Errorf("proveedor IA HTTP %d", res.StatusCode)
	}
	var r struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&r); err != nil || len(r.Choices) == 0 {
		return out, errors.New("respuesta IA inválida")
	}
	if err = json.Unmarshal([]byte(r.Choices[0].Message.Content), &out); err != nil {
		return out, errors.New("JSON IA inválido")
	}
	if err = validarIA(out, e); err != nil {
		return out, err
	}
	return out, nil
}
func validarIA(out ResultadoIA, e EntradaIA) error {
	if len(out.Diagnostico) < 1 || len(out.Diagnostico) > 8000 || len(out.Recomendaciones) < 1 || len(out.Recomendaciones) > 15 || len(out.Limitaciones) < 1 || len(out.Limitaciones) > 15 {
		return errors.New("respuesta IA incompleta")
	}
	valid := map[string]bool{"general": true}
	for _, v := range e.Stock {
		if s, ok := v["id"].(string); ok {
			valid[s] = true
		}
	}
	for _, v := range e.Costos {
		if s, ok := v["id"].(string); ok {
			valid[s] = true
		}
	}
	for _, r := range out.Recomendaciones {
		if !valid[r.Referencia] || !(r.Prioridad == "alta" || r.Prioridad == "media" || r.Prioridad == "baja") || r.Accion == "" || r.Justificacion == "" || r.Impacto == "" || r.Alternativas == "" || len(r.Accion)+len(r.Justificacion)+len(r.Impacto)+len(r.Alternativas) > 12000 {
			return errors.New("recomendación IA inválida")
		}
	}
	return nil
}
func (s *Servicio) guardarAnalisis(ctx context.Context, u Usuario, metodo string, ent EntradaIA, res any, ms int64) (string, error) {
	id, e := seguridad.UUID()
	if e != nil {
		return "", e
	}
	var modelo, version any
	if metodo == "ia" {
		modelo = s.IA.Model
		version = PromptVersion
	}
	e = s.DB.Tx(ctx, true, func(c *postgres.Conn) error {
		_, e := c.Q(`INSERT INTO analisis(id,usuario_id,metodo,entrada,resultado,modelo,version_prompt,duracion_ms) VALUES($1,$2,$3,$4::jsonb,$5::jsonb,$6,$7,$8)`, id, u.ID, metodo, raw(ent), raw(res), modelo, version, ms)
		return e
	})
	return id, e
}
func (s *Servicio) Analizar(ctx context.Context, u Usuario, metodo string) (map[string]any, error) {
	if !u.Es("administrador") {
		return nil, Denegado()
	}
	e, err := s.entrada(ctx)
	if err != nil {
		return nil, err
	}
	start := time.Now()
	traditional := Tradicional(e)
	ms := time.Since(start).Milliseconds()
	out := map[string]any{"entrada": e}
	if metodo == "tradicional" || metodo == "comparar" {
		id, err := s.guardarAnalisis(ctx, u, "tradicional", e, traditional, ms)
		if err != nil {
			return nil, err
		}
		out["tradicional"] = map[string]any{"id": id, "resultado": traditional, "duracion_ms": ms}
	}
	if metodo == "ia" || metodo == "comparar" {
		start = time.Now()
		r, err := s.IA.Analizar(ctx, e)
		ms = time.Since(start).Milliseconds()
		if err != nil {
			out["ia"] = map[string]any{"estado": "no_disponible", "motivo": err.Error(), "duracion_ms": ms}
			out["respaldo_tradicional"] = traditional
			return out, nil
		}
		id, err := s.guardarAnalisis(ctx, u, "ia", e, r, ms)
		if err != nil {
			return nil, err
		}
		out["ia"] = map[string]any{"estado": "generado", "id": id, "resultado": r, "modelo": s.IA.Model, "duracion_ms": ms, "revision": "pendiente"}
	}
	return out, nil
}
