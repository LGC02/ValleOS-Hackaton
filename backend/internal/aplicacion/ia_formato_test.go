package aplicacion

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFormatoProveedorIA(t *testing.T) {
	e := EntradaIA{Stock: []map[string]any{{"id": "INS-01"}}}
	r := ResultadoIA{Diagnostico: "Stock bajo", Recomendaciones: []Recomendacion{{Prioridad: "alta", Referencia: "INS-01", Accion: "Reponer", Justificacion: "Faltante", Impacto: "Alcanzar mínimo", Alternativas: "Compra parcial"}}, Limitaciones: []string{"Revisión humana"}}
	b, _ := json.Marshal(r)
	text := string(b)
	for _, gem := range []bool{true, false} {
		var payload any
		if gem {
			payload = map[string]any{"candidates": []any{map[string]any{"finishReason": "STOP", "content": map[string]any{"parts": []any{map[string]any{"thought": true, "text": "pensamiento"}, map[string]any{"text": text[:10]}, map[string]any{"text": text[10:]}}}}}}
		} else {
			payload = map[string]any{"choices": []any{map[string]any{"message": map[string]any{"content": "```json\n" + text + "\n```"}}}}
		}
		raw, _ := json.Marshal(payload)
		got, err := leerRespuestaIA(strings.NewReader(string(raw)), gem)
		if err != nil {
			t.Fatal(err)
		}
		if err = validarIA(got, e); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []string{`{"candidates":[{"finishReason":"MAX_TOKENS"}]}`, `{"candidates":[{"content":{"parts":[{"thought":true,"text":"no"}]}}]}`, `{"candidates":[{"content":{"parts":[{"text":"no json"}]}}]}`} {
		if _, err := leerRespuestaIA(strings.NewReader(bad), true); err == nil {
			t.Fatal("respuesta inválida aceptada")
		}
	}
	cfg := cuerpoGemini(e)["generationConfig"].(map[string]any)
	if cfg["responseMimeType"] != "application/json" || cfg["responseJsonSchema"] == nil {
		t.Fatal(cfg)
	}
}
