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
	return Reply{Text: fmt.Sprintf("🧬 Plásmido Wasm corriendo en el núcleo de Chase (wazero, Go puro sin CGO, 0 tokens): el módulo «suma-demo» pasó la restricción (SHA-256 del manifiesto verificado, capacidad «calculations» permitida), se instanció en sandbox sin archivos, sin red y sin secretos, con tope de memoria de 16 MiB, y add(19, 23) = %d en %s. Así entran habilidades .wasm pequeñas y portables sin convertir a Chase en un contenedor pesado.",
		out[0], time.Since(start).Round(time.Microsecond)), Route: "deterministic"}, true
}
