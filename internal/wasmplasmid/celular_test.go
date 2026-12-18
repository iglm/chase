package wasmplasmid

import (
	"context"
	"strings"
	"testing"
)

func TestLimitesCelularTermuxYManifiestoNoSube(t *testing.T) {
	t.Setenv("CHASE_WASM_PERFIL", "")
	t.Setenv("TERMUX_VERSION", "0.118.0")
	techo := LimitesHuesped()
	if techo.MemoriaPaginas != CelularMemoriaPaginas || techo.TimeoutMs != CelularTimeout.Milliseconds() ||
		techo.EntradaBytes != CelularEntradaBytes || techo.SalidaBytes != CelularSalidaBytes {
		t.Fatalf("techo celular=%+v", techo)
	}
	// Un manifiesto que pide de más queda en el techo celular;
	// uno que pide menos, baja.
	ambicioso := Limites{MemoriaPaginas: 4096, TimeoutMs: 60000, EntradaBytes: 64 << 20, SalidaBytes: 8 << 20}.efectiva()
	if ambicioso != techo {
		t.Fatalf("manifiesto subió el techo: %+v vs %+v", ambicioso, techo)
	}
	humilde := Limites{MemoriaPaginas: 16, TimeoutMs: 500}.efectiva()
	if humilde.MemoriaPaginas != 16 || humilde.TimeoutMs != 500 {
		t.Fatalf("manifiesto no pudo bajar: %+v", humilde)
	}
	// Entrada sobre 1 MiB se corta en celular antes de instanciar.
	grande := make([]byte, CelularEntradaBytes+1)
	if _, _, err := RunBytes(context.Background(), EchoManifest(), EchoModule, "procesar", grande, Opciones{}); err == nil ||
		!strings.Contains(err.Error(), "supera el tope") {
		t.Fatalf("entrada grande en celular debió cortarse: %v", err)
	}
	// Y el demo sigue corriendo con el techo bajo.
	out, err := RunExport(context.Background(), DemoManifest(), DemoModule, "add", 19, 23)
	if err != nil || len(out) != 1 || out[0] != 42 {
		t.Fatalf("demo en celular: out=%v err=%v", out, err)
	}
}

func TestLimitesEscritorioYAjustesAcotados(t *testing.T) {
	t.Setenv("TERMUX_VERSION", "")
	t.Setenv("CHASE_WASM_PERFIL", "")
	techo := LimitesHuesped()
	if techo.MemoriaPaginas != DefaultMemoryPages || techo.EntradaBytes != MaxEntradaBytes {
		t.Fatalf("techo escritorio=%+v", techo)
	}
	t.Setenv("CHASE_WASM_PERFIL", "celular")
	t.Setenv("CHASE_WASM_MEMORIA_PAGINAS", "99999")
	t.Setenv("CHASE_WASM_TIMEOUT_MS", "no-numero")
	ajustado := LimitesHuesped()
	if ajustado.MemoriaPaginas != DefaultMemoryPages {
		t.Fatalf("ajuste sobre el techo de escritorio: %+v", ajustado)
	}
	if ajustado.TimeoutMs != CelularTimeout.Milliseconds() {
		t.Fatalf("ajuste inválido debió ignorarse: %+v", ajustado)
	}
}
