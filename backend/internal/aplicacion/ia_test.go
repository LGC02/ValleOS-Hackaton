package aplicacion

import (
	"context"
	"testing"
)

func TestTradicional(t *testing.T) {
	e := EntradaIA{Stock: []map[string]any{{"id": "INS-01", "faltante": int64(1060), "unidad": "g", "costo_reposicion_minimo": "59.36"}, {"id": "INS-11", "faltante": int64(1500), "unidad": "g", "costo_reposicion_minimo": "10.80"}}, Costos: []map[string]any{{"id": "PROD-02", "costo_exacto": "17.0000", "precio": "35.00", "margen_bruto": "51.4"}}}
	r := Tradicional(e)
	a := r["alertas"].([]map[string]any)
	p := r["ajustes"].([]map[string]any)
	if len(a) != 2 || len(p) != 1 || p[0]["precio_para_margen_55"] != "37.78" {
		t.Fatal(r)
	}
}
func TestIAInactivaYValidacion(t *testing.T) {
	if _, e := (IAConfig{}).Analizar(context.Background(), EntradaIA{}); e == nil {
		t.Fatal("IA deshabilitada")
	}
	e := EntradaIA{Stock: []map[string]any{{"id": "INS-01"}}}
	r := ResultadoIA{Diagnostico: "Escasez", Limitaciones: []string{"Sin predicción"}, Recomendaciones: []Recomendacion{{Prioridad: "alta", Referencia: "INS-01", Accion: "Reponer", Justificacion: "Stock bajo", Impacto: "Restaurar mínimo", Alternativas: "Compra parcial"}}}
	if err := validarIA(r, e); err != nil {
		t.Fatal(err)
	}
	r.Recomendaciones[0].Referencia = "INS-99"
	if validarIA(r, e) == nil {
		t.Fatal("referencia inventada")
	}
}
