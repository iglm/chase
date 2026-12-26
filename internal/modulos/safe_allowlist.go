package modulos

import (
	"fmt"
	"sort"
	"strings"
)

// safeModelCommands is the explicit allowlist of pure-compute / read-only,
// in-memory modules that the LLM tool `ejecutar_modulo` may invoke directly.
// Excluded on purpose: arbitrary file reads (os.ReadFile), network/SSRF calls
// (red-*, ws-eco), disk cleanup (storage-gc), and WASM execution (wasm-ejecutar).
var safeModelCommands = map[string]bool{
	// Core & batch1
	"help": true, "ayuda": true, "lista": true,
	"tokens": true, "androidplan": true, "distancia": true,
	"et0-es": true, "riego-vol": true, "gradosdia": true,
	"aspersion": true, "agua-ras": true, "cal": true,
	"poblacion": true, "suelo-textura": true,
	// batch2 (pure compute)
	"lamina-bruta": true, "fenologia": true, "costo-nutriente": true,
	"cron-next": true, "totp-secreto": true, "sha256": true, "tel-co": true,
	// lote_01 (pure compute)
	"cultivo-sim": true, "correo-triaje": true, "mqtt-len": true,
	"tablero-html": true, "traza-nueva": true, "vision-hsv": true,
	// lote_02 (pure compute)
	"cerebro-verificar-cifras": true, "chainlog-digest": true,
	"concurrencia-map": true, "contextpack-tokens": true,
	"cosechap1-modelo": true, "costbasket-medir": true,
	"costrouter-elegir": true, "datos-numero-co": true,
	"debloat-clasificar": true, "deploy-preview": true,
	// lote_03 (pure compute)
	"editorial-chequear": true, "espacio-demo": true,
	"georaster-ndvi": true, "pdftable-numero": true,
	// lote_04 (pure compute)
	"proto-wire": true, "registro-nivel": true,
	// lote_05 (pure compute)
	"fuentes-doi": true, "guardrail-fallback": true,
	"barras-ean": true, "qr-texto": true,
	// lote_06 (pure compute)
	"memoria-libreta-proponer": true, "mision-tokens": true,
	"ml-atipicos-iqr": true, "nucleo-memoria-recordar": true,
	"multiagente-verificar": true, "observabilidad-traza": true,
	"proyecto-tablero": true,
	// lote_07 (pure compute)
	"almacen-cobertura": true, "almacigo-plan": true,
	"cosecha-factor": true, "costos-equilibrio": true,
	"diario-parsear": true, "ficha-orcid": true,
	"fitosanitario-evaluar": true, "insumos-bultos": true,
	// lote_08 (pure compute)
	"labores-evaluar": true, "linderos-distancia": true,
	"lluvia-deficit": true, "muestreo-proporcion": true,
	"poscosecha-secado": true, "ocr-estado": true,
	"optimizacion-anomalias": true,
	// lote_09 (pure compute)
	"parsers-validar": true, "red-mqtt-coincide": true,
	// lote_10 (pure compute)
	"regresion-casos": true, "telemetria-ajuste": true,
	"mtbridge-validar": true, "webladder-plan": true,
}

// IsSafeForModel reports whether cmd is allowed via the LLM tool ejecutar_modulo.
func IsSafeForModel(cmd string) bool {
	return safeModelCommands[strings.ToLower(strings.TrimSpace(cmd))]
}

// SafeCommands returns the sorted list of pure-compute commands safe for the LLM.
func SafeCommands() []string {
	out := make([]string, 0, len(safeModelCommands))
	for k := range safeModelCommands {
		if k == "help" || k == "ayuda" || k == "lista" {
			continue
		}
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// HelpSafe prints the compact list of model-safe commands (no disk/network/WASM).
func HelpSafe() string {
	cmds := SafeCommands()
	return fmt.Sprintf("Módulos seguros para el modelo (%d puros/sin disco/sin red/sin WASM):\n%s\n"+
		"(Los comandos con lectura de archivos, red, storage-gc o wasm-ejecutar solo corren vía CLI `chase modulos`.)",
		len(cmds), strings.Join(cmds, ", "))
}

// RunSafe executes only allowlisted pure-compute modules from the LLM tool.
func RunSafe(args []string) (string, error) {
	if len(args) == 0 {
		return HelpSafe(), nil
	}
	cmd := strings.ToLower(strings.TrimSpace(args[0]))
	if cmd == "help" || cmd == "ayuda" || cmd == "lista" {
		return HelpSafe(), nil
	}
	if !IsSafeForModel(cmd) {
		return "", fmt.Errorf("PERMISSION_DENIED: módulo %q no está en la allowlist segura del modelo (solo CLI `chase modulos`)", cmd)
	}
	return Run(args)
}
