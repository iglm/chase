package agent

// Wasm plasmids in the core (wazero, pure Go, no CGO): «plásmido
// wasm» runs the embedded demo module end to end — manifest hash
// verified, capability allowlist checked, sandboxed with memory
// cap and timeout, no filesystem/network/secrets — locally and
// at 0 tokens. Real plasmids are .wasm modules with the same
// manifest shape (internal/wasmplasmid, docs/plasmidos-wasm.md).

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/iglm/chase/internal/wasmplasmid"
)

func (a *Agent) wasmAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	if !(strings.Contains(low, "plasmido wasm") || strings.Contains(low, "plásmido wasm") ||
		low == "estado wasm" || strings.Contains(low, "webassembly") ||
		strings.Contains(low, "wazero")) {
		return Reply{}, false
	}
	start := time.Now()
	out, err := wasmplasmid.RunExport(context.Background(), wasmplasmid.DemoManifest(),
		wasmplasmid.DemoModule, "add", 19, 23)
	if err != nil {
		return Reply{Text: "El plásmido Wasm de prueba fue cortado 🐶: " + err.Error(), Route: "deterministic"}, true
	}
	lim := wasmplasmid.LimitesHuesped()
	return Reply{Text: fmt.Sprintf("🧬 Plásmido Wasm corriendo en el núcleo de Chase (wazero, Go puro sin CGO, 0 tokens): el módulo «suma-demo» pasó la restricción (SHA-256 del manifiesto verificado, capacidad «calculations» permitida), se instanció en sandbox sin archivos, sin red y sin secretos, con tope de memoria de %d MiB y %d ms por llamada (en celular/Termux el techo baja solo), y add(19, 23) = %d en %s. Así entran habilidades .wasm pequeñas y portables sin convertir a Chase en un contenedor pesado.",
		lim.MemoriaPaginas*64/1024, lim.TimeoutMs, out[0], time.Since(start).Round(time.Microsecond)), Route: "deterministic"}, true
}

// Natural discovery (Fase 0): list, install from a local folder
// and run a registered plasmid by name, in plain Spanish. The
// plasmid calculates in its box; Chase decides and answers.
func (a *Agent) plasmidRegistry() (*wasmplasmid.Registro, string, error) {
	dir := a.stateDir()
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, "", err
		}
		dir = filepath.Join(home, ".chase")
	}
	base := filepath.Join(dir, "plasmidos")
	reg, err := wasmplasmid.AbrirRegistro(base)
	return reg, base, err
}

func (a *Agent) wasmRegistryAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	esPlasmido := strings.Contains(low, "plasmido") || strings.Contains(low, "plásmido")
	if !esPlasmido {
		return Reply{}, false
	}
	reg, base, err := a.plasmidRegistry()
	if err != nil {
		return Reply{Text: "No pude abrir el registro de plásmidos 🐶: " + err.Error(), Route: "deterministic"}, true
	}
	switch {
	case strings.Contains(low, "instalados") || strings.Contains(low, "lista") || strings.Contains(low, "que plasmidos") || strings.Contains(low, "qué plásmidos"):
		ms := reg.Listar()
		if len(ms) == 0 {
			return Reply{Text: "No tienes plásmidos Wasm instalados todavía 🧬. Di «instala el plásmido de <carpeta>» con una carpeta que traiga manifest.json y module.wasm, o «plásmido wasm» para ver el demo corriendo a 0 tokens.", Route: "deterministic"}, true
		}
		var b strings.Builder
		b.WriteString("🧬 Plásmidos Wasm instalados (locales, 0 tokens al correr):\n")
		for _, m := range ms {
			estado := "vigente"
			if reg.EsRevocado(m) {
				estado = "REVOCADO, no corre"
			}
			fmt.Fprintf(&b, "• %s@%s — %s — capacidades: %s\n", m.Name, m.Version, estado, strings.Join(m.Capabilities, ", "))
		}
		return Reply{Text: strings.TrimSpace(b.String()), Route: "deterministic"}, true
	case strings.Contains(low, "instala"):
		carpeta := strings.TrimSpace(msg[strings.LastIndex(low, " de ")+4:])
		carpeta = strings.Trim(carpeta, " \t\"'«»")
		if carpeta == "" || carpeta == msg {
			return Reply{Text: "Dime la carpeta así: «instala el plásmido de /ruta/carpeta», con manifest.json y module.wasm dentro 🧬.", Route: "deterministic"}, true
		}
		m, err := reg.Instalar(carpeta)
		if err != nil {
			return Reply{Text: "Ese plásmido fue cortado y no se instaló 🐶: " + err.Error(), Route: "deterministic"}, true
		}
		return Reply{Text: fmt.Sprintf("🧬 Plásmido %s@%s instalado y fijado en el lockfile con su SHA-256. Corre en sandbox sin red, sin archivos y sin secretos; di «corre el plásmido %s con <texto>».", m.Name, m.Version, m.Name), Route: "deterministic"}, true
	case strings.Contains(low, "corre") || strings.Contains(low, "ejecuta") || strings.Contains(low, "usa el"):
		resto := msg
		if i := strings.Index(low, "plasmido "); i >= 0 {
			resto = strings.TrimSpace(msg[i+len("plasmido "):])
		} else if i := strings.Index(low, "plásmido "); i >= 0 {
			resto = strings.TrimSpace(msg[i+len("plásmido "):])
		}
		nombre, texto := resto, ""
		if i := strings.Index(normLow(resto), " con "); i >= 0 {
			nombre, texto = strings.TrimSpace(resto[:i]), strings.TrimSpace(resto[i+5:])
		}
		m, module, err := reg.Cargar(nombre)
		if err != nil {
			return Reply{Text: "No encontré ese plásmido 🐶: " + err.Error() + " Di «plásmidos instalados» para ver los que hay.", Route: "deterministic"}, true
		}
		if reg.EsRevocado(m) {
			return Reply{Text: fmt.Sprintf("El plásmido %s@%s está revocado y no corre 🐶.", m.Name, m.Version), Route: "deterministic"}, true
		}
		out, met, err := wasmplasmid.RunBytes(context.Background(), m, module, "procesar", []byte(texto), wasmplasmid.Opciones{
			CacheCompilado: filepath.Join(base, "cache-compilado"),
			CacheResultado: filepath.Join(base, "cache-resultado"),
			TTLResultado:   24 * time.Hour,
			Auditoria:      filepath.Join(base, "auditoria.jsonl"),
		})
		if err != nil {
			return Reply{Text: "El plásmido fue cortado 🐶: " + err.Error(), Route: "deterministic"}, true
		}
		return Reply{Text: fmt.Sprintf("🧬 %s@%s corrió local a 0 tokens en %s (tokens evitados estimados: %d): %s",
			m.Name, m.Version, met.Duracion.Round(time.Microsecond), met.TokensEvitados, string(out)), Route: "deterministic"}, true
	}
	return Reply{}, false
}
