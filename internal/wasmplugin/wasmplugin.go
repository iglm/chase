// Package wasmplugin ejecuta plugins WebAssembly de terceros en
// sandbox con wazero (Apache-2.0, Go puro): sin sistema de archivos,
// sin red, sin entorno, con límite de tiempo y memoria. Cosecha P1
// del informe de estrellas 2026-12-23.
package wasmplugin

import (
	"context"
	"fmt"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

// Ejecutar compila e instancia el módulo y llama la función
// exportada sin argumentos. Corre en goroutine con timeout: si el
// plugin se cuelga, el contexto lo corta.
func Ejecutar(ctx context.Context, wasm []byte, funcion string, limite time.Duration) (uint64, error) {
	return EjecutarConOpciones(ctx, wasm, funcion, limite, 256)
}

// EjecutarConOpciones permite ajustar el tope de páginas WASM (64 KiB
// por página; 0 usa 256 = 16 MiB; máximo 1024 = 64 MiB).
func EjecutarConOpciones(ctx context.Context, wasm []byte, funcion string, limite time.Duration, maxPages uint32) (uint64, error) {
	if limite <= 0 {
		limite = 5 * time.Second
	}
	if maxPages == 0 {
		maxPages = 256
	}
	if maxPages > 1024 {
		maxPages = 1024
	}
	ctx, cancel := context.WithTimeout(ctx, limite)
	defer cancel()
	type resultado struct {
		valor uint64
		err   error
	}
	canal := make(chan resultado, 1)
	go func() {
		// A3 (auditoría Gemini 2026-12-23): sin
		// WithCloseOnContextDone(true) un plugin en bucle infinito
		// agotaba el timeout del select pero su goroutine seguía
		// quemando un núcleo para siempre; con la opción, wazero
		// interrumpe la ejecución al cancelarse el contexto. El
		// cierre usa Background porque ctx ya puede estar vencido.
		runtime := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().
			WithMemoryLimitPages(maxPages).
			WithCloseOnContextDone(true))
		defer func() { _ = runtime.Close(context.Background()) }()
		modulo, err := runtime.Instantiate(ctx, wasm)
		if err != nil {
			canal <- resultado{0, fmt.Errorf("plugin rechazado: %w", err)}
			return
		}
		fn := modulo.ExportedFunction(funcion)
		if fn == nil {
			canal <- resultado{0, fmt.Errorf("el plugin no exporta %q", funcion)}
			return
		}
		salida, err := fn.Call(ctx)
		if err != nil {
			canal <- resultado{0, err}
			return
		}
		var valor uint64
		if len(salida) > 0 {
			valor = salida[0]
		}
		canal <- resultado{valor, nil}
	}()
	select {
	case r := <-canal:
		return r.valor, r.err
	case <-ctx.Done():
		return 0, fmt.Errorf("plugin detenido por límite de tiempo")
	}
}

var _ api.Module
