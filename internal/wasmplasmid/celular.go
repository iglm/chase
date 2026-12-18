package wasmplasmid

// Límites Wasm para celular (Termux/Android, p. ej. OPPO Reno7):
// el techo de escritorio (16 MiB, 5 s, 16 MiB de entrada) es
// generoso para un teléfono que además corre ColorOS, la radio y
// las demás apps. En perfil celular el huésped baja el techo a
// 4 MiB de memoria lineal, 2 s, 1 MiB de entrada y 64 KiB de
// salida. Un manifiesto puede pedir menos, nunca más que el
// techo vigente (Limites.efectiva).
//
// Activación: CHASE_WASM_PERFIL=celular|movil|phone, o automático
// dentro de Termux (TERMUX_VERSION presente, lo pone Termux). El
// arranque de Termux (chase-arranque) también exporta el perfil.
// Ajuste fino opcional, siempre acotado al techo de escritorio:
// CHASE_WASM_MEMORIA_PAGINAS, CHASE_WASM_TIMEOUT_MS,
// CHASE_WASM_ENTRADA_BYTES, CHASE_WASM_SALIDA_BYTES. Un valor
// inválido se ignora (queda el techo del perfil), nunca sube.

import (
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	// CelularMemoriaPaginas: 64 páginas Wasm = 4 MiB.
	CelularMemoriaPaginas = 64
	// CelularTimeout corta una llamada de plásmido en el teléfono.
	CelularTimeout = 2 * time.Second
	// CelularEntradaBytes: el material crudo grande se agrega en
	// Go por streaming, no entra entero a la caja en el celular.
	CelularEntradaBytes = 1 << 20
	// CelularSalidaBytes: resultado pequeño y estructurado.
	CelularSalidaBytes = 64 << 10
)

// LimitesHuesped es el techo vigente del huésped según entorno.
func LimitesHuesped() Limites {
	return limitesHuesped(os.Getenv)
}

func limitesHuesped(getenv func(string) string) Limites {
	out := Limites{
		MemoriaPaginas: DefaultMemoryPages,
		TimeoutMs:      DefaultTimeout.Milliseconds(),
		SalidaBytes:    64 << 10,
		EntradaBytes:   MaxEntradaBytes,
	}
	perfil := strings.ToLower(strings.TrimSpace(getenv("CHASE_WASM_PERFIL")))
	if perfil == "celular" || perfil == "movil" || perfil == "móvil" || perfil == "phone" ||
		strings.TrimSpace(getenv("TERMUX_VERSION")) != "" {
		out.MemoriaPaginas = CelularMemoriaPaginas
		out.TimeoutMs = CelularTimeout.Milliseconds()
		out.EntradaBytes = CelularEntradaBytes
		out.SalidaBytes = CelularSalidaBytes
	}
	// Ajustes del dueño, acotados: ni una página sobre el techo
	// de escritorio, ni tan poco que la caja no pueda arrancar.
	if n, ok := envInt(getenv, "CHASE_WASM_MEMORIA_PAGINAS"); ok {
		out.MemoriaPaginas = uint32(clamp(n, 16, DefaultMemoryPages))
	}
	if n, ok := envInt(getenv, "CHASE_WASM_TIMEOUT_MS"); ok {
		out.TimeoutMs = int64(clamp(n, 100, int(DefaultTimeout.Milliseconds())))
	}
	if n, ok := envInt(getenv, "CHASE_WASM_ENTRADA_BYTES"); ok {
		out.EntradaBytes = clamp(n, 1024, MaxEntradaBytes)
	}
	if n, ok := envInt(getenv, "CHASE_WASM_SALIDA_BYTES"); ok {
		out.SalidaBytes = clamp(n, 1024, MaxSalidaBytes)
	}
	return out
}

func envInt(getenv func(string) string, key string) (int, bool) {
	v := strings.TrimSpace(getenv(key))
	if v == "" {
		return 0, false
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 0, false
	}
	return n, true
}

func clamp(n, lo, hi int) int {
	if n < lo {
		return lo
	}
	if n > hi {
		return hi
	}
	return n
}
