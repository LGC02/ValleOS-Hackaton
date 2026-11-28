package aplicacion

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
)

// El esquema restringe el formato; la validación de negocio sigue en validarIA.
func esquemaIA(e EntradaIA) map[string]any {
	refs := []string{"general"}
	seen := map[string]bool{"general": true}
	for _, grupo := range [][]map[string]any{e.Stock, e.Costos} {
		for _, v := range grupo {
			if id, ok := v["id"].(string); ok && !seen[id] {
				refs = append(refs, id)
				seen[id] = true
			}
		}
	}
	texto := func() map[string]any { return map[string]any{"type": "string"} }
	campos := []string{"prioridad", "referencia", "accion", "justificacion", "impacto_estimado", "alternativas"}
	props := map[string]any{}
	for _, k := range campos {
		props[k] = texto()
	}
	props["prioridad"] = map[string]any{"type": "string", "enum": []string{"alta", "media", "baja"}}
	props["referencia"] = map[string]any{"type": "string", "enum": refs}
	return map[string]any{"type": "object", "additionalProperties": false, "required": []string{"diagnostico", "recomendaciones", "limitaciones", "tareas", "pronostico"}, "properties": map[string]any{
		"diagnostico":     texto(),
		"tareas":          map[string]any{"type": "object", "additionalProperties": false, "required": []string{"compras", "demanda", "anomalias", "impacto"}, "properties": map[string]any{"compras": texto(), "demanda": texto(), "anomalias": texto(), "impacto": texto()}},
		"pronostico":      map[string]any{"type": "array", "items": map[string]any{"type": "object", "additionalProperties": false, "required": []string{"producto_id", "cantidad", "fundamento"}, "properties": map[string]any{"producto_id": texto(), "cantidad": map[string]any{"type": []string{"integer", "null"}}, "fundamento": texto()}}},
		"recomendaciones": map[string]any{"type": "array", "items": map[string]any{"type": "object", "additionalProperties": false, "properties": props, "required": campos}},
		"limitaciones":    map[string]any{"type": "array", "items": texto()},
	}}
}

func cuerpoGemini(e EntradaIA) map[string]any {
	return map[string]any{
		"systemInstruction": map[string]any{"parts": []map[string]string{{"text": SystemPrompt + " Genera de 1 a 6 recomendaciones concretas y breves y completa las cuatro tareas y un pronóstico por producto activo, cada campo de texto debe ser una cadena, no una lista. Incluye al menos una limitación."}}},
		"contents":          []map[string]any{{"role": "user", "parts": []map[string]string{{"text": raw(e)}}}},
		"generationConfig":  map[string]any{"responseMimeType": "application/json", "responseJsonSchema": esquemaIA(e), "maxOutputTokens": 8192},
	}
}

func leerRespuestaIA(r io.Reader, gemini bool) (ResultadoIA, error) {
	var out ResultadoIA
	var content string
	if gemini {
		var v struct {
			Candidates []struct {
				FinishReason string `json:"finishReason"`
				Content      struct {
					Parts []struct {
						Text    string `json:"text"`
						Thought bool   `json:"thought"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}
		if json.NewDecoder(r).Decode(&v) != nil || len(v.Candidates) == 0 {
			return out, errors.New("Gemini no devolvió candidatos válidos")
		}
		c := v.Candidates[0]
		if c.FinishReason == "MAX_TOKENS" {
			return out, errors.New("Gemini agotó el límite de tokens; respuesta incompleta")
		}
		if c.FinishReason != "" && c.FinishReason != "STOP" {
			return out, errors.New("Gemini interrumpió la generación")
		}
		var b strings.Builder
		for _, p := range c.Content.Parts {
			if !p.Thought {
				b.WriteString(p.Text)
			}
		}
		content = b.String()
	} else {
		var v struct {
			Choices []struct {
				FinishReason string `json:"finish_reason"`
				Message      struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		if json.NewDecoder(r).Decode(&v) != nil || len(v.Choices) == 0 {
			return out, errors.New("respuesta IA inválida")
		}
		if v.Choices[0].FinishReason == "length" {
			return out, errors.New("IA agotó el límite de tokens")
		}
		content = v.Choices[0].Message.Content
	}
	content = strings.TrimSpace(content)
	if content == "" {
		return out, errors.New("IA respondió sin texto final")
	}
	// Algunos proveedores añaden un bloque Markdown aunque se solicite JSON.
	if strings.HasPrefix(content, "```") && strings.HasSuffix(content, "```") {
		if i := strings.IndexByte(content, '\n'); i >= 0 {
			content = strings.TrimSpace(content[i+1 : len(content)-3])
		}
	}
	if json.Unmarshal([]byte(content), &out) != nil {
		return out, errors.New("JSON IA inválido: formato diferente al esquema solicitado")
	}
	return out, nil
}
