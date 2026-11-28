package aplicacion

import (
	"encoding/json"
	"testing"
)

func TestCuatroTareas(t *testing.T) {
	e := EntradaIA{Costos: []map[string]any{{"id": "PROD-01"}}, Evidencia: EvidenciaIA{Demanda: json.RawMessage(`[{"producto_id":"PROD-01","dias_observados":1}]`)}}
	n := int64(2)
	r := ResultadoIA{Tareas: TareasIA{"comprar según mínimo", "estimación", "revisar merma", "evaluar margen"}, Pronostico: []PronosticoIA{{"PROD-01", &n, "un día observado"}}}
	if err := validarTareas(r, e); err != nil {
		t.Fatal(err)
	}
	r.Tareas.Compras = ""
	if validarTareas(r, e) == nil {
		t.Fatal("faltan tareas")
	}
	r.Tareas.Compras = "compra"
	r.Pronostico[0].ProductoID = "INVENTADO"
	if validarTareas(r, e) == nil {
		t.Fatal("producto inválido")
	}
	r.Pronostico[0].ProductoID = "PROD-01"
	e.Evidencia.Demanda = json.RawMessage(`[{"producto_id":"PROD-01","dias_observados":0}]`)
	if validarTareas(r, e) == nil {
		t.Fatal("predicción sin datos")
	}
	r.Pronostico[0].Cantidad = nil
	if err := validarTareas(r, e); err != nil {
		t.Fatal(err)
	}
}
