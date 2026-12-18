package wasmplasmid

// Fase 0 platform (docs/plasmidos-wasm.md): signed manifest,
// declared limits, bytes-in/bytes-out ABI, compiled-module cache,
// result cache by hash, local audit and avoided-token metrics.
// Deny by default stands: no network, no filesystem, no secrets
// inside the box; the plasmid calculates, Chase decides.

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tetratelabs/wazero"
)

// Limites caps one plasmid call. Zero = host default; a manifest
// may ask for less, never for more than the host ceiling.
type Limites struct {
	MemoriaPaginas uint32 `json:"memoria_paginas,omitempty"`
	TimeoutMs      int64  `json:"timeout_ms,omitempty"`
	SalidaBytes    int    `json:"salida_bytes,omitempty"`
	EntradaBytes   int    `json:"entrada_bytes,omitempty"`
}

const (
	MaxSalidaBytes  = 1 << 20 // 1 MiB structured result ceiling
	MaxEntradaBytes = 16 << 20
)

func (l Limites) efectiva() Limites {
	// Techo del huésped según perfil (celular en Termux baja a
	// 4 MiB/2 s/1 MiB; ver celular.go). El manifiesto solo baja.
	out := LimitesHuesped()
	if l.MemoriaPaginas > 0 && l.MemoriaPaginas < out.MemoriaPaginas {
		out.MemoriaPaginas = l.MemoriaPaginas
	}
	if l.TimeoutMs > 0 && l.TimeoutMs < out.TimeoutMs {
		out.TimeoutMs = l.TimeoutMs
	}
	if l.SalidaBytes > 0 && l.SalidaBytes < out.SalidaBytes {
		out.SalidaBytes = l.SalidaBytes
	}
	if l.EntradaBytes > 0 && l.EntradaBytes < out.EntradaBytes {
		out.EntradaBytes = l.EntradaBytes
	}
	return out
}

// canonical is the signed form: manifest JSON without Firma.
func (m Manifest) canonical() []byte {
	c := m
	c.Firma = ""
	b, _ := json.Marshal(c)
	return b
}

// Firmar signs the manifest with an ed25519 key (author side).
func Firmar(m Manifest, priv ed25519.PrivateKey) Manifest {
	m.ClavePublica = hex.EncodeToString(priv.Public().(ed25519.PublicKey))
	m.Firma = hex.EncodeToString(ed25519.Sign(priv, m.canonical()))
	return m
}

// VerificarFirma: unsigned manifests pass only when the host does
// not require a signature; a present-but-wrong signature is cut.
func VerificarFirma(m Manifest, exigir bool) error {
	if strings.TrimSpace(m.Firma) == "" {
		if exigir {
			return errors.New("plásmido wasm rechazado: manifiesto sin firma y el huésped la exige")
		}
		return nil
	}
	pub, err := hex.DecodeString(strings.TrimSpace(m.ClavePublica))
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return errors.New("plásmido wasm rechazado: clave pública inválida en el manifiesto")
	}
	sig, err := hex.DecodeString(strings.TrimSpace(m.Firma))
	if err != nil || !ed25519.Verify(ed25519.PublicKey(pub), m.canonical(), sig) {
		return errors.New("plásmido wasm rechazado: la firma del manifiesto no verifica")
	}
	return nil
}

// Metrica is the local, 0-token audit record of one call.
// TokensEvitados is a declared estimate (input bytes/4), never
// presented as measured billing.
type Metrica struct {
	Plasmido        string        `json:"plasmido"`
	Version         string        `json:"version"`
	Export          string        `json:"export"`
	Permisos        []string      `json:"permisos"`
	HashEntrada     string        `json:"hash_entrada"`
	HashSalida      string        `json:"hash_salida,omitempty"`
	BytesEntrada    int           `json:"bytes_entrada"`
	BytesSalida     int           `json:"bytes_salida"`
	Duracion        time.Duration `json:"duracion_ns"`
	TokensEvitados  int           `json:"tokens_evitados_estimados"`
	DesdeCache      bool          `json:"desde_cache,omitempty"`
	Error           string        `json:"error,omitempty"`
	RegistradoEnUTC string        `json:"registrado_en_utc"`
}

// Opciones wires the optional platform pieces.
type Opciones struct {
	ExigirFirma    bool
	CacheCompilado string // dir for wazero compilation cache
	CacheResultado string // dir for hash result cache ("" = off)
	TTLResultado   time.Duration
	Auditoria      string // JSONL path ("" = off)
}

func auditar(path string, met Metrica) {
	if path == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(path), 0o700)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	b, _ := json.Marshal(met)
	_, _ = f.Write(append(b, '\n'))
}

func claveCache(m Manifest, export string, input []byte) string {
	h := sha256.New()
	fmt.Fprintf(h, "%s@%s#%s|%s|", m.Name, m.Version, m.SHA256, export)
	h.Write(input)
	return hex.EncodeToString(h.Sum(nil))
}

// RunBytes runs the bytes ABI: the module exports "memory",
// optionally "alloc(i32)->i32", and export(ptr,len)->i64 packed
// (outPtr<<32 | outLen). Input/output are capped by Limites; the
// result is small and structured by contract, the raw material
// never reaches a model.
func RunBytes(ctx context.Context, m Manifest, module []byte, export string, input []byte, op Opciones) ([]byte, Metrica, error) {
	met := Metrica{Plasmido: m.Name, Version: m.Version, Export: export, Permisos: m.Capabilities,
		BytesEntrada: len(input), TokensEvitados: len(input) / 4, RegistradoEnUTC: time.Now().UTC().Format(time.RFC3339)}
	ih := sha256.Sum256(input)
	met.HashEntrada = hex.EncodeToString(ih[:])
	start := time.Now()
	fail := func(err error) ([]byte, Metrica, error) {
		met.Duracion = time.Since(start)
		met.Error = err.Error()
		auditar(op.Auditoria, met)
		return nil, met, err
	}
	if err := Validate(m, module); err != nil {
		return fail(err)
	}
	if err := VerificarFirma(m, op.ExigirFirma); err != nil {
		return fail(err)
	}
	lim := m.Limites.efectiva()
	if len(input) > lim.EntradaBytes {
		return fail(fmt.Errorf("plásmido wasm %s: entrada de %d bytes supera el tope %d", m.Name, len(input), lim.EntradaBytes))
	}
	if op.CacheResultado != "" {
		p := filepath.Join(op.CacheResultado, claveCache(m, export, input)+".bin")
		if st, err := os.Stat(p); err == nil && (op.TTLResultado <= 0 || time.Since(st.ModTime()) < op.TTLResultado) {
			if b, err := os.ReadFile(p); err == nil && len(b) <= lim.SalidaBytes {
				met.DesdeCache = true
				met.BytesSalida = len(b)
				oh := sha256.Sum256(b)
				met.HashSalida = hex.EncodeToString(oh[:])
				met.Duracion = time.Since(start)
				auditar(op.Auditoria, met)
				return b, met, nil
			}
		}
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(lim.TimeoutMs)*time.Millisecond)
	defer cancel()
	cfg := wazero.NewRuntimeConfig().WithMemoryLimitPages(lim.MemoriaPaginas).WithCloseOnContextDone(true)
	if op.CacheCompilado != "" {
		if cc, err := wazero.NewCompilationCacheWithDir(op.CacheCompilado); err == nil {
			cfg = cfg.WithCompilationCache(cc)
			defer cc.Close(ctx)
		}
	}
	rt := wazero.NewRuntimeWithConfig(ctx, cfg)
	defer rt.Close(ctx)
	mod, err := rt.Instantiate(ctx, module)
	if err != nil {
		return fail(fmt.Errorf("plásmido wasm %s: no instanció: %w", m.Name, err))
	}
	mem := mod.Memory()
	fn := mod.ExportedFunction(export)
	if mem == nil || fn == nil {
		return fail(fmt.Errorf("plásmido wasm %s: necesita memoria exportada y función %q", m.Name, export))
	}
	ptr := uint32(1024)
	if alloc := mod.ExportedFunction("alloc"); alloc != nil {
		r, err := alloc.Call(ctx, uint64(len(input)))
		if err != nil || len(r) != 1 {
			return fail(fmt.Errorf("plásmido wasm %s: alloc falló: %v", m.Name, err))
		}
		ptr = uint32(r[0])
	}
	if !mem.Write(ptr, input) {
		return fail(fmt.Errorf("plásmido wasm %s: la entrada no cabe en su memoria", m.Name))
	}
	r, err := fn.Call(ctx, uint64(ptr), uint64(len(input)))
	if err != nil || len(r) != 1 {
		return fail(fmt.Errorf("plásmido wasm %s: la llamada falló: %v", m.Name, err))
	}
	outPtr, outLen := uint32(r[0]>>32), uint32(r[0]&0xffffffff)
	if int(outLen) > lim.SalidaBytes {
		return fail(fmt.Errorf("plásmido wasm %s: salida de %d bytes supera el tope %d; se retiene", m.Name, outLen, lim.SalidaBytes))
	}
	out, ok := mem.Read(outPtr, outLen)
	if !ok {
		return fail(fmt.Errorf("plásmido wasm %s: salida fuera de su memoria", m.Name))
	}
	res := append([]byte(nil), out...)
	met.BytesSalida = len(res)
	oh := sha256.Sum256(res)
	met.HashSalida = hex.EncodeToString(oh[:])
	met.Duracion = time.Since(start)
	if op.CacheResultado != "" {
		_ = os.MkdirAll(op.CacheResultado, 0o700)
		tmp := filepath.Join(op.CacheResultado, claveCache(m, export, input)+".tmp")
		if os.WriteFile(tmp, res, 0o600) == nil {
			_ = os.Rename(tmp, filepath.Join(op.CacheResultado, claveCache(m, export, input)+".bin"))
		}
	}
	auditar(op.Auditoria, met)
	return res, met, nil
}

// EchoModule is a real hand-assembled bytes-ABI module:
// procesar(ptr,len) returns the same slice packed, alloc -> 1024.
var EchoModule = []byte{
	0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00,
	0x01, 0x0c, 0x02, 0x60, 0x02, 0x7f, 0x7f, 0x01, 0x7e, 0x60, 0x01, 0x7f, 0x01, 0x7f,
	0x03, 0x03, 0x02, 0x00, 0x01,
	0x05, 0x03, 0x01, 0x00, 0x01,
	0x07, 0x1d, 0x03,
	0x06, 'm', 'e', 'm', 'o', 'r', 'y', 0x02, 0x00,
	0x08, 'p', 'r', 'o', 'c', 'e', 's', 'a', 'r', 0x00, 0x00,
	0x05, 'a', 'l', 'l', 'o', 'c', 0x00, 0x01,
	0x0a, 0x14, 0x02,
	0x0c, 0x00, 0x20, 0x00, 0xad, 0x42, 0x20, 0x86, 0x20, 0x01, 0xad, 0x84, 0x0b,
	0x05, 0x00, 0x41, 0x80, 0x08, 0x0b,
}

// EchoManifest marks EchoModule correctly.
func EchoManifest() Manifest {
	return Manifest{Name: "eco-demo", Version: "1.0.0", SHA256: Hash(EchoModule),
		Capabilities: []string{"calculations"}, Entradas: []string{"bytes"}, Salidas: []string{"bytes"}}
}
