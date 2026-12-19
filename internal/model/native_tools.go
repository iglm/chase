package model

// Tool calling nativo OpenAI-compatible: cuando el proveedor lo
// soporta, el modelo invoca herramientas por el canal nativo y
// Chase lo traduce al mismo contrato JSON interno validado por
// Go. Si el proveedor rechaza el campo tools, askOne reintenta
// en su dialecto sin herramientas y queda el contrato JSON.

import (
	"encoding/json"
	"strings"
)

type ToolDef struct {
	Type     string `json:"type"`
	Function struct {
		Name        string         `json:"name"`
		Description string         `json:"description"`
		Parameters  map[string]any `json:"parameters"`
	} `json:"function"`
}

func toolDef(name, desc, arg string) ToolDef {
	var d ToolDef
	d.Type = "function"
	d.Function.Name = name
	d.Function.Description = desc
	d.Function.Parameters = map[string]any{
		"type":                 "object",
		"properties":           map[string]any{arg: map[string]any{"type": "string"}},
		"required":             []string{arg},
		"additionalProperties": false,
	}
	return d
}

// NativeToolDefs: máximo 12 candidatas, divulgación progresiva.
func NativeToolDefs() []ToolDef {
	return []ToolDef{
		toolDef("buscar_memoria", "Busca en la memoria cerebro local", "consulta"),
		toolDef("buscar_notas", "Busca en notas del dueño", "consulta"),
		toolDef("buscar_web", "Busca en la web con fuentes", "consulta"),
		toolDef("leer_url", "Lee una URL pública", "url"),
		toolDef("calcular", "Calcula local exacto", "expresion"),
		toolDef("diagnostico_equipo", "Diagnostica el equipo local", "consulta"),
		toolDef("capacidad_agenda", "Capacidad propia y agenda", "consulta"),
		toolDef("programar_recordatorio", "Programa recordatorio reversible", "consulta"),
		toolDef("buscar_en_archivos", "Busca texto y archivos locales", "consulta"),
		toolDef("estado_chase", "Estado y uso de Chase", "consulta"),
		toolDef("adulto_legal", "Adulto legal sin censura propia", "consulta"),
		toolDef("descubrir_herramientas", "Descubre herramientas especializadas", "consulta"),
	}
}

type nativeToolCall struct {
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

// nativeCallsToContract traduce tool_calls nativos al contrato
// JSON interno que valida y ejecuta Go.
func nativeCallsToContract(calls []nativeToolCall) string {
	if len(calls) == 0 {
		return ""
	}
	type call struct {
		Herramienta string         `json:"herramienta"`
		Args        map[string]any `json:"args"`
	}
	var parsed []call
	for _, c := range calls {
		args := map[string]any{}
		_ = json.Unmarshal([]byte(c.Function.Arguments), &args)
		parsed = append(parsed, call{c.Function.Name, args})
	}
	if len(parsed) == 1 {
		b, _ := json.Marshal(parsed[0])
		return string(b)
	}
	b, _ := json.Marshal(map[string]any{"herramientas": parsed})
	return string(b)
}

func wantsNativeTools(system string) bool {
	return strings.Contains(system, "Herramientas (Go ejecuta")
}
