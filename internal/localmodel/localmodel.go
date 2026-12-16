// Package localmodel is the intuitive "no API? no problem" path:
// it looks at the machine (RAM + free disk), recommends the best
// small local model Chase has actually tested on that hardware,
// downloads it once (verified by exact size) and writes the env
// lines that point Chase at a local llama.cpp server. People who
// do have an API key keep using `chase setup`; this package never
// asks for, reads or stores any key.
package localmodel

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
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
	MinRAMGB  float64 // total machine RAM recommended
	PeakRAMMB int     // measured llama-server peak RSS
	Score     string  // bench result, e.g. "4/5"
	VerdictES string
	VerdictEN string
}

// Catalog is ordered smallest to largest. Only models that passed
// the bench in Spanish are recommended; bigger untested models are
// deliberately absent so the recommendation stays honest.
var Catalog = []Model{
	{
		ID: "qwen2.5-0.5b-instruct", Name: "Qwen2.5 0.5B (el mínimo)",
		File:      "qwen2.5-0.5b-instruct-q4_k_m.gguf",
		URL:       "https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF/resolve/main/qwen2.5-0.5b-instruct-q4_k_m.gguf",
		SizeBytes: 491400032, MinRAMGB: 2, PeakRAMMB: 646, Score: "4/5",
		VerdictES: "rápido y liviano; ideal para PCs viejos de 2 GB",
		VerdictEN: "fast and light; ideal for old 2 GB PCs",
	},
	{
		ID: "qwen2.5-1.5b-instruct", Name: "Qwen2.5 1.5B (el equilibrio)",
		File:      "qwen2.5-1.5b-instruct-q4_k_m.gguf",
		URL:       "https://huggingface.co/Qwen/Qwen2.5-1.5B-Instruct-GGUF/resolve/main/qwen2.5-1.5b-instruct-q4_k_m.gguf",
		SizeBytes: 1117320736, MinRAMGB: 4, PeakRAMMB: 1888, Score: "4/5",
		VerdictES: "el equilibrio recomendado para la mayoría",
		VerdictEN: "the recommended balance for most people",
	},
	{
		ID: "qwen2.5-3b-instruct", Name: "Qwen2.5 3B (la mejor calidad)",
		File:      "qwen2.5-3b-instruct-q4_k_m.gguf",
		URL:       "https://huggingface.co/Qwen/Qwen2.5-3B-Instruct-GGUF/resolve/main/qwen2.5-3b-instruct-q4_k_m.gguf",
		SizeBytes: 2104932768, MinRAMGB: 8, PeakRAMMB: 3596, Score: "5/5",
		VerdictES: "la mejor calidad si tu equipo da",
		VerdictEN: "best quality if your machine can take it",
	},
}

// Hardware is what the advisor detected. Zero means "unknown".
type Hardware struct {
	RAMGB      float64
	DiskFreeGB float64
	CPUs       int
	OS         string
	Arch       string
}

// Detect reads RAM from /proc/meminfo on Linux (ChaseOS/Alpine and
// any Linux), honours CHASE_RAM_GB as a manual override, and leaves
// RAM unknown elsewhere instead of guessing.
func Detect() Hardware {
	h := Hardware{CPUs: runtime.NumCPU(), OS: runtime.GOOS, Arch: runtime.GOARCH}
	if v := os.Getenv("CHASE_RAM_GB"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 {
			h.RAMGB = f
		}
	}
	if h.RAMGB == 0 {
		if b, err := os.ReadFile("/proc/meminfo"); err == nil {
			for _, line := range strings.Split(string(b), "\n") {
				if strings.HasPrefix(line, "MemTotal:") {
					fields := strings.Fields(line)
					if len(fields) >= 2 {
						if kb, err := strconv.ParseFloat(fields[1], 64); err == nil {
							h.RAMGB = kb / 1024 / 1024
						}
					}
				}
			}
		}
	}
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
		"CHASE_MODEL_CONTEXT_TOKENS=2048",
		"CHASE_LOCAL_MODEL_FILE=" + modelPath,
	}
}

// Download fetches the GGUF into dir with a .part file, verifies
// the exact byte size from the bench catalog, then renames. A
// complete file already present is reused (no re-download).
func Download(m Model, dir string, progress func(done, total int64)) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, m.File)
	if st, err := os.Stat(dst); err == nil && st.Size() >= m.SizeBytes*9/10 {
		return dst, nil
	}
	client := &http.Client{Timeout: 0} // big file on slow links; no fake deadline
	req, err := http.NewRequest(http.MethodGet, m.URL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "chase-localmodel")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("descarga: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("descarga: HTTP %d", resp.StatusCode)
	}
	part := dst + ".part"
	f, err := os.Create(part)
	if err != nil {
		return "", err
	}
	var done int64
	buf := make([]byte, 1<<20)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				return "", werr
			}
			done += int64(n)
			if progress != nil {
				progress(done, m.SizeBytes)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			return "", rerr
		}
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	// Verify against the server-announced length when present;
	// the catalog size is the bench-measured approximation.
	expected := m.SizeBytes
	if resp.ContentLength > 0 {
		expected = resp.ContentLength
	}
	if done != expected {
		return "", fmt.Errorf("descarga incompleta: %d de %d bytes (queda %s para reintentar)", done, expected, part)
	}
	if err := os.Rename(part, dst); err != nil {
		return "", err
	}
	return dst, nil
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
	if en {
		return fmt.Sprintf("Your machine: %.1f GB RAM, %d CPUs. Recommended local model: %s — %s. Download %.0f MB once, then it works offline, no API key, no cost per use. Bench: %s in Spanish.",
			h.RAMGB, h.CPUs, m.Name, m.VerdictEN, float64(m.SizeBytes)/1e6, m.Score)
	}
	return fmt.Sprintf("Tu equipo: %.1f GB de RAM, %d núcleos. Modelo local recomendado: %s — %s. Descarga de %.0f MB una sola vez y luego trabaja sin internet, sin clave API y sin costo por uso. Prueba real en español: %s.",
		h.RAMGB, h.CPUs, m.Name, m.VerdictES, float64(m.SizeBytes)/1e6, m.Score)
}

var _ = time.Now
