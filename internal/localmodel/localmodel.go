// Package localmodel is the intuitive "no API? no problem" path:
// it looks at the machine (RAM + free disk), recommends the best
// small local model Chase has actually tested on that hardware,
// downloads it once (verified by exact size) and writes the env
// lines that point Chase at a local llama.cpp server. People who
// do have an API key keep using `chase setup`; this package never
// asks for, reads or stores any key.
package localmodel

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/httpx"
)

// Model is one tested local model. Sizes and RAM figures come from
// the 2026-12-15 bench (docs/modelos-pequenos-offline-frontera.md):
// same 5-task Spanish battery, llama-server -c 2048, no GPU.
type Model struct {
	ID        string // env model name
	Name      string // human name
	File      string // GGUF file name
	URL       string // official Qwen GGUF on Hugging Face (Apache-2.0)
	SizeBytes int64
	SHA256    string  // official Hugging Face LFS digest
	MinRAMGB  float64 // total machine RAM recommended
	PeakRAMMB int     // measured llama-server peak RSS
	Score     string  // bench result, e.g. "4/5"
	ParamsB   float64 // billions of parameters
	Quant     string  // GGUF quantization, e.g. Q4_K_M
	License   string  // commercial-use license, verified
	Verified  string  // catalog verification date (YYYY-MM-DD)
	Freedom   string  // plain-language freedom note
	Smarts    string  // plain-language intelligence note
	VerdictES string
	VerdictEN string
	Propio    bool // carril trae-tu-propio-modelo: sin puerta de licencia
}

// Catalog is ordered smallest to largest (M-441: beyond Qwen,
// by hardware tier). Only permissive-license models are
// recommended; Score says honestly when Spanish is untested.
// Qwen2.5-3B was benched (5/5) but is deliberately EXCLUDED: its
// weights are Qwen Research License (non-commercial only), unlike
// 0.5B/1.5B (Apache-2.0). Monetizable by default, no exceptions.
var Catalog = []Model{
	{
		ID: "qwen2.5-0.5b-instruct", Name: "Qwen2.5 0.5B (el mínimo)",
		File:      "qwen2.5-0.5b-instruct-q4_k_m.gguf",
		URL:       "https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF/resolve/main/qwen2.5-0.5b-instruct-q4_k_m.gguf",
		SizeBytes: 491400032, SHA256: "74a4da8c9fdbcd15bd1f6d01d621410d31c6fc00986f5eb687824e7b93d7a9db", MinRAMGB: 2, PeakRAMMB: 646, Score: "4/5", ParamsB: 0.5, Quant: "Q4_K_M", License: "Apache-2.0", Verified: "2026-12-18", Freedom: "licencia comercial clara, sin filtros propios de Chase", Smarts: "rápido; razona peor en tareas largas",
		VerdictES: "rápido y liviano; ideal para PCs viejos de 2 GB",
		VerdictEN: "fast and light; ideal for old 2 GB PCs",
	},
	{
		ID: "qwen2.5-1.5b-instruct", Name: "Qwen2.5 1.5B (el equilibrio)",
		File:      "qwen2.5-1.5b-instruct-q4_k_m.gguf",
		URL:       "https://huggingface.co/Qwen/Qwen2.5-1.5B-Instruct-GGUF/resolve/main/qwen2.5-1.5b-instruct-q4_k_m.gguf",
		SizeBytes: 1117320736, SHA256: "6a1a2eb6d15622bf3c96857206351ba97e1af16c30d7a74ee38970e434e9407e", MinRAMGB: 4, PeakRAMMB: 1888, Score: "4/5", ParamsB: 1.5, Quant: "Q4_K_M", License: "Apache-2.0", Verified: "2026-12-18", Freedom: "licencia comercial clara, sin filtros propios de Chase", Smarts: "mejor español y juicio que el 0.5B; sigue siendo pequeño",
		VerdictES: "el equilibrio recomendado para la mayoría",
		VerdictEN: "the recommended balance for most people",
	},
	{
		ID: "smollm2-1.7b-instruct", Name: "SmolLM2 1.7B (equilibrio abierto)",
		File:      "smollm2-1.7b-instruct-q4_k_m.gguf",
		URL:       "https://huggingface.co/HuggingFaceTB/SmolLM2-1.7B-Instruct-GGUF/resolve/main/smollm2-1.7b-instruct-q4_k_m.gguf",
		SizeBytes: 1055609536, SHA256: "decd2598bc2c8ed08c19adc3c8fdd461ee19ed5708679d1c54ef54a5a30d4f33", MinRAMGB: 5, PeakRAMMB: 1800, Score: "sin probar en español en Chase", ParamsB: 1.7, Quant: "Q4_K_M", License: "Apache-2.0", Verified: "2026-12-24", Freedom: "licencia comercial clara", Smarts: "familia abierta distinta de Qwen; español por probar",
		VerdictES: "equilibrio abierto para equipos de 4 GB", VerdictEN: "open balance for 4 GB machines",
	},
	{
		ID: "phi-3.5-mini-instruct", Name: "Phi-3.5 mini 3.8B (calidad media)",
		File:      "Phi-3.5-mini-instruct-Q4_K_M.gguf",
		URL:       "https://huggingface.co/bartowski/Phi-3.5-mini-instruct-GGUF/resolve/main/Phi-3.5-mini-instruct-Q4_K_M.gguf",
		SizeBytes: 2393232672, SHA256: "e4165e3a71af97f1b4820da61079826d8752a2088e313af0c7d346796c38eff5", MinRAMGB: 6, PeakRAMMB: 3400, Score: "sin probar en español en Chase", ParamsB: 3.8, Quant: "Q4_K_M", License: "MIT", Verified: "2026-12-24", Freedom: "licencia comercial clara", Smarts: "razona mejor que los pequeños; español por probar",
		VerdictES: "calidad media para equipos de 6 a 8 GB", VerdictEN: "mid quality for 6 to 8 GB machines",
	},
	{
		ID: "mistral-7b-instruct-v0.3", Name: "Mistral 7B Instruct v0.3 (calidad)",
		File:      "Mistral-7B-Instruct-v0.3-Q4_K_M.gguf",
		URL:       "https://huggingface.co/bartowski/Mistral-7B-Instruct-v0.3-GGUF/resolve/main/Mistral-7B-Instruct-v0.3-Q4_K_M.gguf",
		SizeBytes: 4372812000, SHA256: "1270d22c0fbb3d092fb725d4d96c457b7b687a5f5a715abe1e818da303e562b6", MinRAMGB: 10, PeakRAMMB: 5600, Score: "sin probar en español en Chase", ParamsB: 7, Quant: "Q4_K_M", License: "Apache-2.0", Verified: "2026-12-24", Freedom: "licencia comercial clara", Smarts: "escalón de calidad 7B para equipos con buena memoria",
		VerdictES: "calidad para equipos de 12 a 16 GB", VerdictEN: "quality for 12 to 16 GB machines",
	},
	{
		ID: "granite-3.1-8b-instruct", Name: "Granite 3.1 8B Instruct (calidad alta)",
		File:      "granite-3.1-8b-instruct-Q4_K_M.gguf",
		URL:       "https://huggingface.co/bartowski/granite-3.1-8b-instruct-GGUF/resolve/main/granite-3.1-8b-instruct-Q4_K_M.gguf",
		SizeBytes: 4942858720, SHA256: "b72cfca8e30f23af77f922ce18d6fe1a5d4925907dddf7249c0cabc2739d48c8", MinRAMGB: 11, PeakRAMMB: 6200, Score: "sin probar en español en Chase", ParamsB: 8, Quant: "Q4_K_M", License: "Apache-2.0", Verified: "2026-12-24", Freedom: "licencia comercial clara", Smarts: "escalón alto 8B; en 16 GB cabe cómodo dejando memoria al sistema",
		VerdictES: "calidad alta para equipos de 16 GB", VerdictEN: "high quality for 16 GB machines",
	},
}

// Hardware is what the advisor detected. Zero means "unknown".
type Hardware struct {
	RAMGB         float64
	FreeRAMGB     float64 // available now; 0 = unknown
	DiskFreeGB    float64
	CPUs          int
	OS            string
	Arch          string
	GPUName       string  // detected graphics, "" = none/unknown
	GPUVRAMGB     float64 // dedicated VRAM; 0 = unknown/shared
	UnifiedMemory bool    // Apple Silicon style shared memory
}

// Detect reads the machine's real RAM (Linux/Android from
// /proc/meminfo, Windows from GlobalMemoryStatusEx, macOS from
// hw.memsize), honours CHASE_RAM_GB as a manual override, and
// leaves RAM unknown elsewhere instead of guessing.
func Detect() Hardware {
	h := Hardware{CPUs: runtime.NumCPU(), OS: runtime.GOOS, Arch: runtime.GOARCH}
	if v := os.Getenv("CHASE_RAM_GB"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 {
			h.RAMGB = f
		}
	}
	if h.RAMGB == 0 {
		h.RAMGB = platformRAMGB()
	}
	h.FreeRAMGB = platformFreeRAMGB()
	if v := os.Getenv("CHASE_GPU_VRAM_GB"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 {
			h.GPUVRAMGB = f
			if h.GPUName == "" {
				h.GPUName = "GPU declarada por CHASE_GPU_VRAM_GB"
			}
		}
	}
	if h.GPUName == "" {
		h.GPUName, h.GPUVRAMGB = detectGPU()
	}
	h.UnifiedMemory = h.OS == "darwin" && h.Arch == "arm64"
	return h
}

// Recommend picks the largest tested model that fits the RAM and
// leaves disk headroom. ok=false means no local model is honest
// for this machine: use an API or deterministic mode.
func Recommend(h Hardware) (Model, bool) {
	if h.RAMGB <= 0 {
		return Model{}, false
	}
	var best Model
	found := false
	for _, m := range Catalog {
		if h.RAMGB+0.3 >= m.MinRAMGB { // small tolerance: 3.7 GB usable = 4 GB machine
			if h.DiskFreeGB > 0 && h.DiskFreeGB < float64(m.SizeBytes)/1e9+0.5 {
				continue
			}
			best, found = m, true
		}
	}
	return best, found
}

// EnvLines are the chase.env lines for the local llama.cpp route.
func (m Model) EnvLines(modelPath string) []string {
	return []string{
		"CHASE_PROVIDER=llamacpp",
		"CHASE_MODEL_CHEAP=" + m.ID,
		fmt.Sprintf("CHASE_MODEL_CONTEXT_TOKENS=%d", ContextTokensFor(Detect(), m)),
		"CHASE_LOCAL_MODEL_FILE=" + modelPath,
		// Auxiliares locales PROPIOS (Lucas 2026-12-26, M-627):
		// ya no se apunta cada auxiliar al modelo principal, que
		// era la causa de que /status mostrara text=embeddings=
		// decision=Granite sin haber descargado ningún auxiliar.
		// El paquete auxiliar (embeddings, transcripción, voz,
		// rerank) se descarga junto al principal en auxiliares/ y
		// embeddings arranca en su propio motor; texto/decisión
		// heredan el principal solo como auto declarado.
	}
}

// downloadClient is injectable in tests. Production uses the
// Android-safe resolver: Termux has no /etc/resolv.conf, and the
// pure-Go default otherwise dials [::1]:53 and gets connection
// refused before downloading a single byte (Lucas's Oppo capture,
// 2026-12-18). httpx falls back to public DNS only in that case.
var downloadClient = func() *http.Client { return httpx.Client(0) }

var downloadRetryDelay = func(attempt int) time.Duration {
	return time.Duration(attempt) * 2 * time.Second
}

func humanDownloadError(err error) error {
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return fmt.Errorf("no pude resolver la dirección de descarga (%s). Revisa que el celular tenga internet y vuelve a escoger el modelo local; Chase reanudará lo que ya haya bajado. Detalle: %w", dnsErr.Name, err)
	}
	return fmt.Errorf("no pude descargar el modelo local. Revisa tu conexión y vuelve a escogerlo; Chase reanudará lo que ya haya bajado. Detalle: %w", err)
}

func verifyModelFile(path string, m Model) error {
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if st.Size() != m.SizeBytes {
		return fmt.Errorf("tamaño %d, esperado %d", st.Size(), m.SizeBytes)
	}
	if m.SHA256 == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); !strings.EqualFold(got, m.SHA256) {
		return fmt.Errorf("huella SHA-256 %s, esperada %s", got, m.SHA256)
	}
	return nil
}

// Download fetches the GGUF into dir with a resumable .part file,
// verifies exact size and the official SHA-256 when catalogued,
// then renames. A complete verified file already present is
// reused. Network failures retry with Range resume; a partial
// file is kept safely for the next attempt and never renamed
// into place until it verifies.
func Download(m Model, dir string, progress func(done, total int64)) (string, error) {
	return DownloadContext(context.Background(), m, dir, progress)
}

// DownloadContext es Download con contexto real: cancelar el
// contexto corta la petición en curso y la espera entre
// reintentos, y el .part queda reanudable. Sin timeout total
// (un GGUF por enlace lento tarda lo que tarda), pero con
// timeout por estancamiento: si no llega un byte en
// downloadStallTimeout el intento se corta y reanuda con Range.
// El lock de destino serializa descargas del mismo archivo
// entre goroutines y procesos.
func DownloadContext(ctx context.Context, m Model, dir string, progress func(done, total int64)) (string, error) {
	if err := ValidateDownloadSource(m); err != nil {
		return "", err
	}
	dir = absPath(dir) // M-289: persisted model path must be absolute
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, m.File)
	if err := verifyModelFile(dst, m); err == nil {
		return dst, nil
	}
	lock, err := acquireDestLock(ctx, dst)
	if err != nil {
		return "", err
	}
	defer lock.Release()
	// Otro proceso pudo terminarla mientras esperábamos el lock.
	if err := verifyModelFile(dst, m); err == nil {
		return dst, nil
	}
	part := dst + ".part"
	var lastErr error
	for attempt := 1; attempt <= 4; attempt++ {
		done, err := downloadAttempt(ctx, m, part, progress)
		if err == nil {
			if verr := verifyModelFile(part, m); verr != nil {
				// A complete-but-corrupt partial cannot be repaired
				// by appending; remove only our .part, never dst.
				if done >= m.SizeBytes {
					_ = os.Remove(part)
				}
				return "", fmt.Errorf("el modelo descargado no verificó (%v); no se usa. Vuelve a escogerlo para descargarlo limpio", verr)
			}
			if err := os.Rename(part, dst); err != nil {
				return "", err
			}
			return dst, nil
		}
		lastErr = err
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if attempt < 4 {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(downloadRetryDelay(attempt)):
			}
		}
	}
	return "", humanDownloadError(lastErr)
}

// downloadStallTimeout acota el silencio de red, no la descarga:
// progreso continuo nunca lo dispara, un socket muerto sí.
var downloadStallTimeout = 2 * time.Minute

// copyDownload copia el cuerpo al .part con watchdog de
// estancamiento: cada trozo reinicia el plazo; al vencer se
// cancela la petición (cancel) y el intento reanuda con Range.
func copyDownload(cancel context.CancelFunc, body io.Reader, f *os.File, done, total int64, progress func(done, total int64)) (int64, error) {
	timer := time.AfterFunc(downloadStallTimeout, cancel)
	defer timer.Stop()
	buf := make([]byte, 1<<20)
	for {
		n, rerr := body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return done, werr
			}
			done += int64(n)
			timer.Reset(downloadStallTimeout)
			if progress != nil {
				progress(done, total)
			}
		}
		if rerr == io.EOF {
			return done, nil
		}
		if rerr != nil {
			return done, rerr
		}
	}
}

func downloadAttempt(ctx context.Context, m Model, part string, progress func(done, total int64)) (int64, error) {
	var offset int64
	if st, err := os.Stat(part); err == nil {
		offset = st.Size()
		if offset > m.SizeBytes {
			_ = os.Remove(part)
			offset = 0
		}
	}
	reqCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, m.URL, nil)
	if err != nil {
		return offset, err
	}
	req.Header.Set("User-Agent", "chase-localmodel")
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	resp, err := downloadClient().Do(req)
	if err != nil {
		return offset, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable && offset == m.SizeBytes {
		return offset, nil
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return offset, fmt.Errorf("HTTP %d al descargar", resp.StatusCode)
	}
	if offset > 0 && resp.StatusCode == http.StatusOK {
		offset = 0 // server ignored Range: restart cleanly
	}
	flags := os.O_CREATE | os.O_WRONLY
	if offset > 0 {
		flags |= os.O_APPEND
	} else {
		flags |= os.O_TRUNC
	}
	f, err := os.OpenFile(part, flags, 0o644)
	if err != nil {
		return offset, err
	}
	done, cerr := copyDownload(cancel, resp.Body, f, offset, m.SizeBytes, progress)
	if cerr != nil {
		f.Close()
		return done, cerr
	}
	if err := f.Close(); err != nil {
		return done, err
	}
	if done != m.SizeBytes {
		return done, fmt.Errorf("descarga incompleta: %d de %d bytes", done, m.SizeBytes)
	}
	return done, nil
}

// Describe renders the simple, non-technical recommendation.
func Describe(h Hardware, lang string) string {
	en := strings.HasPrefix(strings.ToLower(lang), "en")
	m, ok := Recommend(h)
	if h.RAMGB <= 0 {
		if en {
			return "I could not detect your RAM. Tell me with CHASE_RAM_GB=4 (your GB) or run: chase setup and paste an API key."
		}
		return "No pude detectar tu RAM. Dímela con CHASE_RAM_GB=4 (tus GB) o ejecuta: chase setup y pega una clave API."
	}
	if !ok {
		if en {
			return fmt.Sprintf("Your machine has %.1f GB RAM: too small for an honest local model. Use an API key (chase setup) or deterministic mode.", h.RAMGB)
		}
		return fmt.Sprintf("Tu equipo tiene %.1f GB de RAM: muy poco para un modelo local honesto. Usa una clave API (chase setup) o el modo determinista.", h.RAMGB)
	}
	b := BudgetFor(h, m)
	if en {
		return fmt.Sprintf("Your machine: %.1f GB RAM, %d CPUs%s. Recommended local model: %s — %s. Download %.0f MB once, then it works offline, no API key, no cost per use. Spanish: %s. Why this one: file %.0f MB + measured peak %d MB + context %d tokens; memory budget says %s (usable %.1f GB). License %s, verified %s, SHA-256 checked before use. Options: %s",
			h.RAMGB, h.CPUs, gpuSuffix(h, true), m.Name, m.VerdictEN, float64(m.SizeBytes)/1e6, m.Score, float64(m.SizeBytes)/1e6, m.PeakRAMMB, b.ContextTokens, b.ClassEN(), b.UsableGB, m.License, m.Verified, OptionsText(h, true))
	}
	return fmt.Sprintf("Tu equipo: %.1f GB de RAM, %d núcleos%s. Modelo local recomendado: %s — %s. Descarga de %.0f MB una sola vez y luego trabaja sin internet, sin clave API y sin costo por uso. Español: %s. Por qué este: archivo de %.0f MB + pico medido de %d MB + contexto de %d tokens; el presupuesto de memoria dice %s (usable %.1f GB). Licencia %s, verificado el %s, huella SHA-256 comprobada antes de usarlo. Opciones: %s%s",
		h.RAMGB, h.CPUs, gpuSuffix(h, false), m.Name, m.VerdictES, float64(m.SizeBytes)/1e6, m.Score, float64(m.SizeBytes)/1e6, m.PeakRAMMB, b.ContextTokens, b.ClassES(), b.UsableGB, m.License, m.Verified, OptionsText(h, false), AndroidGuide(h))
}
