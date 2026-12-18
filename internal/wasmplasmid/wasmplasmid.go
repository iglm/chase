// Package wasmplasmid runs WebAssembly skill plasmids inside Chase
// with wazero (pure Go, no CGO, Apache-2.0): bacterial horizontal
// gene transfer with a real sandbox. A plasmid is a .wasm module
// plus a manifest; the host cuts foreign DNA that is not properly
// marked (microbe.AcceptPlasmid rules): the SHA-256 must match the
// manifest and every declared capability must be on the host
// allowlist. The module gets no filesystem, no network, no
// environment and no secrets: only numbers in, numbers out, under
// a memory cap and a timeout, locally and at 0 tokens.
package wasmplasmid

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

// HostCapabilities is what a Wasm plasmid may ask for today.
// Deliberately calculation-shaped: declaring "shell", "network",
// "files" or "secrets" gets the plasmid cut, never granted.
var HostCapabilities = map[string]bool{
	"calculations": true,
}

const (
	// MaxModuleBytes caps a plasmid module (5 MiB).
	MaxModuleBytes = 5 << 20
	// DefaultMemoryPages caps linear memory (256 pages = 16 MiB).
	DefaultMemoryPages = 256
	// DefaultTimeout caps one call.
	DefaultTimeout = 5 * time.Second
)

// Manifest marks a plasmid: name, version, payload hash and the
// capabilities it asks for. Same shape as microbe.Plasmid.
type Manifest struct {
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	SHA256       string   `json:"sha256"`
	Capabilities []string `json:"capabilities"`
	// Entradas/Salidas declare the typed boundary (Fase 0).
	Entradas []string `json:"entradas,omitempty"`
	Salidas  []string `json:"salidas,omitempty"`
	// Limites caps memory/time/output for this plasmid; zero
	// values fall back to host defaults, never above them.
	Limites Limites `json:"limites,omitempty"`
	// Firma/ClavePublica: optional ed25519 signature (hex) over
	// the canonical manifest without the signature itself.
	Firma        string `json:"firma,omitempty"`
	ClavePublica string `json:"clave_publica,omitempty"`
}

// Validate applies restriction-modification: size, hash and
// capability allowlist. Anything else is rejected whole.
func Validate(m Manifest, module []byte) error {
	if strings.TrimSpace(m.Name) == "" || strings.TrimSpace(m.Version) == "" {
		return errors.New("plásmido wasm rechazado: manifiesto sin nombre o versión")
	}
	if len(module) == 0 || len(module) > MaxModuleBytes {
		return fmt.Errorf("plásmido wasm rechazado: módulo de %d bytes fuera del tope %d", len(module), MaxModuleBytes)
	}
	sum := sha256.Sum256(module)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), strings.TrimSpace(m.SHA256)) {
		return errors.New("plásmido wasm rechazado: el SHA-256 no coincide con el manifiesto")
	}
	for _, c := range m.Capabilities {
		if !HostCapabilities[c] {
			return fmt.Errorf("plásmido wasm rechazado: capacidad %q no está en la lista permitida del huésped", c)
		}
	}
	return nil
}

// Hash is the manifest hash for a module, for plasmid authors.
func Hash(module []byte) string {
	sum := sha256.Sum256(module)
	return hex.EncodeToString(sum[:])
}

// RunExport validates the plasmid, instantiates it in wazero with
// no WASI filesystem/network/environment, calls the exported
// function with numeric arguments and returns numeric results.
// The runtime is closed before returning; nothing persists.
func RunExport(ctx context.Context, m Manifest, module []byte, export string, args ...uint64) ([]uint64, error) {
	if err := Validate(m, module); err != nil {
		return nil, err
	}
	if strings.TrimSpace(export) == "" {
		return nil, errors.New("plásmido wasm: falta el nombre de la función exportada")
	}
	lim := m.Limites.efectiva()
	ctx, cancel := context.WithTimeout(ctx, time.Duration(lim.TimeoutMs)*time.Millisecond)
	defer cancel()
	cfg := wazero.NewRuntimeConfig().
		WithMemoryLimitPages(lim.MemoriaPaginas).
		WithCloseOnContextDone(true)
	rt := wazero.NewRuntimeWithConfig(ctx, cfg)
	defer rt.Close(ctx)
	mod, err := rt.Instantiate(ctx, module)
	if err != nil {
		return nil, fmt.Errorf("plásmido wasm %s: no instanció: %w", m.Name, err)
	}
	fn := mod.ExportedFunction(export)
	if fn == nil {
		return nil, fmt.Errorf("plásmido wasm %s: no exporta %q", m.Name, export)
	}
	return fn.Call(ctx, args...)
}

// DemoModule is a real hand-assembled Wasm module exporting
// add(i32,i32)->i32, embedded so «plásmido wasm» proves the core
// runtime end to end at 0 tokens without downloading anything.
var DemoModule = []byte{
	0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00, // magic + version
	0x01, 0x07, 0x01, 0x60, 0x02, 0x7f, 0x7f, 0x01, 0x7f, // type (i32,i32)->i32
	0x03, 0x02, 0x01, 0x00, // one function, type 0
	0x07, 0x07, 0x01, 0x03, 'a', 'd', 'd', 0x00, 0x00, // export "add"
	0x0a, 0x09, 0x01, 0x07, 0x00, 0x20, 0x00, 0x20, 0x01, 0x6a, 0x0b, // body
}

// DemoManifest marks DemoModule correctly.
func DemoManifest() Manifest {
	return Manifest{
		Name:         "suma-demo",
		Version:      "1.0.0",
		SHA256:       Hash(DemoModule),
		Capabilities: []string{"calculations"},
	}
}

// Ensure api is referenced even if wazero's surface changes.
var _ api.Module
