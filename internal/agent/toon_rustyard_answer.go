package agent

// TOON, Rustyard y cosecha de rendimiento (Lucas, 2026-12-22,
// «ambos con ambos mejoremos chase» y ampliación de las cinco
// herramientas): frases cerradas del dueño antes del modelo y
// herramientas del modelo con frenos. Buscar en Rustyard es
// lectura libre; instalar solo con la frase exacta del dueño en
// el chat, jamás por herramienta del modelo. TOON es capa de
// prompt: JSON sigue en APIs, almacenamiento y contratos. La
// compresión declara su pérdida y guarda el original recuperable;
// la concisión es solo interna, nunca telegráfica con Lucas.

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/compresion"
	"github.com/iglm/chase/internal/rustyard"
	"github.com/iglm/chase/internal/toon"
)

func (a *Agent) dirCompresion() string {
	// Sin cerebro ni ledger (pruebas, procesos sin estado) no se
	// escribe en el directorio de trabajo: se comprime igual, sin
	// guardar original ni asentar en el tablero.
	if a.LedgerPath == "" && a.Cerebro == "" {
		return ""
	}
	return filepath.Join(a.dirEstado(), "compresion")
}

var (
	reBuscarRust    = regexp.MustCompile(`(?is)^(?:busca\s+alternativa\s+rust\s+para|alternativa\s+rust\s+para|rustyard\s+buscar|/rustyard\s+buscar)\s+(.+)$`)
	reCompararRust  = regexp.MustCompile(`(?is)^(?:compara\s+rust|rustyard\s+comparar|/rustyard\s+comparar)\s+(.+)$`)
	reInstalarRust  = regexp.MustCompile(`(?is)^confirmo\s+instalar\s+([A-Za-z0-9][A-Za-z0-9._-]*)\s+con\s+rustyard[.!]?$`)
	reRecuperarOrig = regexp.MustCompile(`(?is)^recuperar\s+([0-9a-f]{16})$`)
	reToonJSON      = regexp.MustCompile(`(?is)^(?:/toon|toon)\s+(?:json\s*:\s*)?(\{.*\}|\[.*\])$`)
)

// toonRustyardAnswer reclama solo formas cerradas; la conversación
// abierta sobre TOON o Rustyard no se secuestra y va al modelo.
func (a *Agent) toonRustyardAnswer(msg string) (Reply, bool) {
	orig := strings.TrimSpace(msg)
	low := strings.Trim(normLow(orig), "¿?¡!., ")
	det := func(s string) (Reply, bool) {
		return Reply{Text: s, Route: "toon-rustyard", Origin: origenSistema}, true
	}
	soloDueno := func() (Reply, bool) {
		return det("Eso lo hace solo el dueño 🐶.")
	}

	// Instalación Rustyard: frase exacta del dueño, app nombrada.
	if m := reInstalarRust.FindStringSubmatch(orig); m != nil {
		if !a.esDuenoDelTurno() {
			return soloDueno()
		}
		cliente := &rustyard.Cliente{}
		out, err := cliente.Instalar(a.ctxTurno(), m[1], orig)
		if err != nil {
			return det("🦀 " + err.Error())
		}
		return det(fmt.Sprintf("🦀 %s quedó instalada con Rustyard, con la descarga verificada por checksum por el propio Rustyard. Salida de la CLI: %s", m[1], out))
	}
	if m := reBuscarRust.FindStringSubmatch(orig); m != nil {
		cliente := &rustyard.Cliente{}
		out, err := cliente.Buscar(a.ctxTurno(), strings.TrimSpace(m[1]))
		if err != nil {
			return det("🦀 " + err.Error())
		}
		return det("🦀 Alternativas Rust según Rustyard (solo lectura, nada instalado):\n" + out +
			"\nSi quieres instalar una, dime la frase exacta con la app nombrada, por ejemplo «confirmo instalar ripgrep con rustyard».")
	}
	if m := reCompararRust.FindStringSubmatch(orig); m != nil {
		apps := strings.Fields(strings.ReplaceAll(m[1], ",", " "))
		cliente := &rustyard.Cliente{}
		out, err := cliente.Comparar(a.ctxTurno(), apps...)
		if err != nil {
			return det("🦀 " + err.Error())
		}
		return det("🦀 Comparación de Rustyard (solo lectura):\n" + out)
	}
	switch low {
	case "rustyard estado", "rustyard", "/rustyard", "/rustyard estado":
		cliente := &rustyard.Cliente{}
		return det("🦀 " + cliente.Estado() + "\n" + rustyard.DeclaracionMCP)
	case "ahorro de tokens", "tablero de ahorro", "gain", "/gain", "cuanto has ahorrado en tokens":
		return det("📉 " + compresion.ResumenGain(a.dirCompresion()))
	case "toon estado", "/toon", "toon":
		return det("🧮 TOON está activo como capa de prompt: los datos uniformes y tabulares que paso al modelo van en TOON solo si miden menos que el JSON compacto, y JSON sigue mandando en APIs, almacenamiento y contratos. " +
			"Pruébalo con «/toon {\"precios\":[{\"producto\":\"cafe\",\"precio\":185000},{\"producto\":\"cacao\",\"precio\":24500}]}» o desde la terminal con «chase toon».")
	}
	if m := reRecuperarOrig.FindStringSubmatch(low); m != nil {
		if !a.esDuenoDelTurno() {
			return soloDueno()
		}
		original, err := compresion.LeerOriginal(a.dirCompresion(), m[1])
		if err != nil {
			return det("📉 No encontré ese original guardado 🐶: " + err.Error())
		}
		return det("📉 Original completo recuperado:\n" + original)
	}
	if m := reToonJSON.FindStringSubmatch(orig); m != nil {
		return det(textoCompararTOON(m[1]))
	}
	return Reply{}, false
}

func textoCompararTOON(jsonTexto string) string {
	v, err := toon.DesdeJSON([]byte(jsonTexto))
	if err != nil {
		return "🧮 Eso no es JSON válido 🐶: " + err.Error()
	}
	m, err := toon.Medir(v)
	if err != nil {
		return "🧮 No pude convertirlo 🐶: " + err.Error()
	}
	veredicto := "En este caso el JSON compacto mide menos o igual, así que al modelo le pasaría JSON."
	if m.BytesTOON < m.BytesJSON {
		veredicto = "En este caso TOON mide menos, así que al modelo le pasaría TOON."
	}
	return fmt.Sprintf("🧮 Conversión medida en casa: JSON compacto %d bytes (~%d tokens estimados bytes/4), TOON %d bytes (~%d tokens estimados), ahorro %d bytes (%.1f%% medido en este ejemplo, no un benchmark ajeno). %s\nTOON:\n%s",
		m.BytesJSON, m.TokensJSON, m.BytesTOON, m.TokensTOON, m.AhorroBytes, m.AhorroPct, veredicto, m.TOON)
}

// herramientaTOON es la herramienta del modelo para convertir y
// comparar: «json: {...}», «medir: {...}» o «toon: <texto TOON>».
func (a *Agent) herramientaTOON(val string) (string, string) {
	low := strings.ToLower(strings.TrimSpace(val))
	switch {
	case strings.HasPrefix(low, "toon:"):
		js, err := toon.DecodificarAJSON(strings.TrimSpace(val[len("toon:"):]))
		if err != nil {
			return "", "INVALID_ARGS: TOON inválido: " + err.Error()
		}
		return string(js), ""
	case strings.HasPrefix(low, "json:"), strings.HasPrefix(low, "medir:"):
		jsonTexto := strings.TrimSpace(val[strings.Index(val, ":")+1:])
		v, err := toon.DesdeJSON([]byte(jsonTexto))
		if err != nil {
			return "", "INVALID_ARGS: JSON inválido: " + err.Error()
		}
		return textoCompararTOON(string(mustJSON(v))), ""
	default:
		// JSON pelado también vale.
		if strings.HasPrefix(strings.TrimSpace(val), "{") || strings.HasPrefix(strings.TrimSpace(val), "[") {
			return textoCompararTOON(strings.TrimSpace(val)), ""
		}
		return "", "INVALID_ARGS: herramienta_toon espera «json: {...}», «medir: {...}» o «toon: <texto>»"
	}
}

func mustJSON(v toon.Valor) []byte {
	js, _ := toon.AJSON(v)
	return js
}

// herramientaRustyard es la herramienta del modelo: buscar y
// comparar (lectura libre) y estado. Instalar NO entra por aquí:
// exige la frase exacta del dueño en el chat, como el freno de
// SMS/llamada, para que el modelo nunca instale en silencio.
func (a *Agent) herramientaRustyard(val string) (string, string) {
	cliente := &rustyard.Cliente{}
	trim := strings.TrimSpace(val)
	low := strings.ToLower(trim)
	switch {
	case low == "estado" || low == "":
		return cliente.Estado() + "\n" + rustyard.DeclaracionMCP, ""
	case strings.HasPrefix(low, "buscar "):
		out, err := cliente.Buscar(a.ctxTurno(), strings.TrimSpace(trim[len("buscar "):]))
		if err != nil {
			return "", "ERROR: " + err.Error()
		}
		return out + "\n(Nada instalado: instalar exige la frase exacta del dueño en el chat.)", ""
	case strings.HasPrefix(low, "comparar "):
		apps := strings.Fields(strings.ReplaceAll(trim[len("comparar "):], ",", " "))
		out, err := cliente.Comparar(a.ctxTurno(), apps...)
		if err != nil {
			return "", "ERROR: " + err.Error()
		}
		return out, ""
	case strings.HasPrefix(low, "instalar"):
		return "", "PERMISSION_DENIED: instalar con Rustyard no corre por herramienta del modelo; " +
			"pide al dueño que diga la frase exacta «confirmo instalar <app> con rustyard» en el chat"
	default:
		return "", "INVALID_ARGS: herramienta_rustyard espera «estado», «buscar <programa>» o «comparar <app> <app>»"
	}
}

// herramientaCompresion es la herramienta del modelo de la cosecha
// de rendimiento: tablero gain, compresión por familia, contexto
// aislado y recuperación del original.
func (a *Agent) herramientaCompresion(val string) (string, string) {
	trim := strings.TrimSpace(val)
	low := strings.ToLower(trim)
	dir := a.dirCompresion()
	switch {
	case low == "gain" || low == "ahorro" || low == "tablero":
		return compresion.ResumenGain(dir), ""
	case strings.HasPrefix(low, "recuperar "):
		if !a.esDuenoDelTurno() {
			return "", "PERMISSION_DENIED: recuperar originales es solo del dueño"
		}
		original, err := compresion.LeerOriginal(dir, strings.TrimSpace(trim[len("recuperar "):]))
		if err != nil {
			return "", "NOT_FOUND: " + err.Error()
		}
		return original, ""
	case strings.HasPrefix(low, "comprimir:"):
		texto := strings.TrimSpace(trim[len("comprimir:"):])
		r := compresion.ComprimirYGuardar(dir, texto, "", 0)
		return fmt.Sprintf("[compresión familia=%s %d->%d bytes, %.1f%% medido, pérdida declarada=%v]\n%s",
			r.Familia, r.BytesAntes, r.BytesDespues, r.AhorroPct, r.Perdida, r.Texto), ""
	case strings.HasPrefix(low, "aislado:"):
		texto := strings.TrimSpace(trim[len("aislado:"):])
		resumen, _, err := compresion.ResumenAislado(dir, texto, "")
		if err != nil {
			return "", "ERROR: " + err.Error()
		}
		return resumen, ""
	default:
		return "", "INVALID_ARGS: herramienta_compresion espera «gain», «comprimir: <salida>», «aislado: <salida grande>» o «recuperar <puntero>»"
	}
}

// comprimirObservacion aplica la cosecha a una observación grande
// de herramienta antes de que entre al contexto del modelo:
// compresión determinista por familia con original recuperable,
// sobre el techo y la poda que Chase ya tenía (no duplica: esto
// conserva fallos y evidencia que la poda cabeza/cola perdía).
func (a *Agent) comprimirObservacion(obs string) string {
	if len(obs) < 3000 {
		return obs
	}
	r := compresion.ComprimirYGuardar(a.dirCompresion(), obs, "", 0)
	if r.Perdida && len(r.Texto) < len(obs) {
		return r.Texto
	}
	return obs
}
