package localmodel

// Managed engine: Chase downloads and runs its OWN local engine.
// Lucas (2026-12-16): "no quiero depender de Ollama o asi, yo
// quiero que el pueda descargar y utilizar". So the default local
// route installs nothing by hand: Chase fetches a pinned,
// SHA-256-verified llama.cpp release (MIT) once, starts it
// invisibly on 127.0.0.1 with the downloaded GGUF, points itself
// at it and stops it on exit. Ollama/LM Studio/etc. stay optional
// providers for people who already use them; they are never
// required. The engine is a managed subprocess, not a service the
// user must install, configure or keep running.

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/httpx"
)

// EngineVersion is pinned: an update is a deliberate Chase change
// with new hashes, never a silent floating "latest".
const EngineVersion = "b13361"

type engineAsset struct {
	File   string
	Size   int64
	SHA256 string
}

// Official ggml-org/llama.cpp release assets (MIT), sizes and
// digests read from the GitHub release API on 2026-12-16.
var engineAssets = map[string]engineAsset{
	"linux/amd64":   {"llama-b13361-bin-ubuntu-x64.tar.gz", 24399106, "873e899923e62c25cf0619b2ce06af144f1442c0ebc6d80501e91a9e1f6066bb"},
	"linux/arm64":   {"llama-b13361-bin-ubuntu-arm64.tar.gz", 19857970, "4968070211299844f27eace7a427f02d1dbd67fa1e1eac0d94360c41f1efb01d"},
	"darwin/arm64":  {"llama-b13361-bin-macos-arm64.tar.gz", 17622670, "37b5ee4943c0beba867aa256c050c895eaf85ba7c238afbe09a3bf4e75568dc9"},
	"windows/amd64": {"llama-b13361-bin-win-cpu-x64.zip", 27350584, "1f5697de2e5a40aedc7ac3397603e1ff48babf8ee0e9fdabbb48155e68ba30dd"},
	"windows/arm64": {"llama-b13361-bin-win-cpu-arm64.zip", 15280674, "b554f8a766b709bc2887a29148a84ed99f1c683adbf06aed0edf50153168586f"},
	"android/arm64": {"llama-b13361-bin-android-arm64.tar.gz", 87306448, "90adcb6566a50d434e2fdd14ec7e3c26c3f69221cf4b376707e9ad5dc02f0b05"},
}

// EngineAssetFor returns the pinned asset for a platform.
func EngineAssetFor(goos, goarch string) (engineAsset, bool) {
	a, ok := engineAssets[goos+"/"+goarch]
	return a, ok
}

func engineBinaryName(goos string) string {
	if goos == "windows" {
		return "llama-server.exe"
	}
	return "llama-server"
}

// absPath makes a path absolute against the current directory.
// M-289: a relative engine path ("modelos/motor-.../llama-server")
// combined with cmd.Dir = its own folder made exec resolve it
// twice ("modelos/motor/modelos/motor/...") and Telegram failed
// with "no such file or directory". Every path that reaches exec
// or is persisted must be absolute.
func absPath(path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	if abs, err := filepath.Abs(path); err == nil {
		return abs
	}
	return path
}

// EngineDir is where the managed engine lives, next to the models.
func EngineDir(modelDir string) string {
	return filepath.Join(absPath(modelDir), "motor-"+EngineVersion)
}

func findEngineBinary(dir, goos string) string {
	want := engineBinaryName(goos)
	var found string
	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && info.Name() == want {
			found = path
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

// EnsureEngine downloads (once) and unpacks Chase's own engine
// into modelDir/motor-<version>, verifying exact size and SHA-256
// before extraction. Returns the llama-server path.
func EnsureEngine(modelDir string, progress func(done, total int64)) (string, error) {
	return EnsureEngineContext(context.Background(), modelDir, progress)
}

// EnsureEngineContext es EnsureEngine con contexto real para la
// descarga del motor (cancelable, con lock de destino y timeout
// por estancamiento, igual que la del modelo).
func EnsureEngineContext(ctx context.Context, modelDir string, progress func(done, total int64)) (string, error) {
	return ensureEngine(ctx, modelDir, runtime.GOOS, runtime.GOARCH, progress)
}

func ensureEngine(ctx context.Context, modelDir, goos, goarch string, progress func(done, total int64)) (string, error) {
	dir := EngineDir(modelDir)
	if bin := findEngineBinary(dir, goos); bin != "" {
		_ = os.Chmod(bin, 0o755) // repair a lost exec bit
		return absPath(bin), nil
	}
	asset, ok := EngineAssetFor(goos, goarch)
	if !ok {
		return "", fmt.Errorf("todavía no hay motor propio de Chase para %s/%s; usa una clave API (chase setup) o un motor local que ya tengas", goos, goarch)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	url := "https://github.com/ggml-org/llama.cpp/releases/download/" + EngineVersion + "/" + asset.File
	archivePath := filepath.Join(dir, asset.File)
	if err := downloadVerified(ctx, url, archivePath, asset.Size, asset.SHA256, progress); err != nil {
		return "", err
	}
	if err := extractArchive(archivePath, dir); err != nil {
		return "", err
	}
	bin := findEngineBinary(dir, goos)
	if bin == "" {
		return "", fmt.Errorf("el paquete del motor no traía %s", engineBinaryName(goos))
	}
	_ = os.Chmod(bin, 0o755)
	return absPath(bin), nil
}

func downloadVerified(ctx context.Context, url, dst string, size int64, sha string, progress func(done, total int64)) error {
	if st, err := os.Stat(dst); err == nil && st.Size() == size {
		if sum, err := fileSHA256(dst); err == nil && sum == sha {
			return nil
		}
	}
	lock, err := acquireDestLock(ctx, dst)
	if err != nil {
		return err
	}
	defer lock.Release()
	if st, err := os.Stat(dst); err == nil && st.Size() == size {
		if sum, err := fileSHA256(dst); err == nil && sum == sha {
			return nil
		}
	}
	part := dst + ".part"
	var lastErr error
	for attempt := 1; attempt <= 4; attempt++ {
		err := downloadVerifiedAttempt(ctx, url, part, size, sha, progress)
		if err == nil {
			return os.Rename(part, dst)
		}
		lastErr = err
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if attempt < 4 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(downloadRetryDelay(attempt)):
			}
		}
	}
	return fmt.Errorf("descarga del motor: %w. Revisa tu conexión y vuelve a intentarlo; Chase reanudará lo que ya haya bajado", lastErr)
}

func downloadVerifiedAttempt(ctx context.Context, url, part string, size int64, sha string, progress func(done, total int64)) error {
	var offset int64
	if st, err := os.Stat(part); err == nil {
		offset = st.Size()
		if offset > size {
			_ = os.Remove(part)
			offset = 0
		}
	}
	reqCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	// Android-safe DNS, same as the model download: Termux must
	// not die on [::1]:53 when fetching Chase's own engine.
	resp, err := httpx.Client(0).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable && offset == size {
		// Already complete: verify below without network body.
	} else {
		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
			return fmt.Errorf("HTTP %d", resp.StatusCode)
		}
		if offset > 0 && resp.StatusCode == http.StatusOK {
			offset = 0
		}
		flags := os.O_CREATE | os.O_WRONLY
		if offset > 0 {
			flags |= os.O_APPEND
		} else {
			flags |= os.O_TRUNC
		}
		f, err := os.OpenFile(part, flags, 0o644)
		if err != nil {
			return err
		}
		done, cerr := copyDownload(cancel, resp.Body, f, offset, size, progress)
		if cerr != nil {
			f.Close()
			return cerr
		}
		if err := f.Close(); err != nil {
			return err
		}
		if done != size {
			return fmt.Errorf("descarga incompleta: %d de %d bytes", done, size)
		}
	}
	sum, err := fileSHA256(part)
	if err != nil {
		return err
	}
	if sum != sha {
		_ = os.Remove(part)
		return fmt.Errorf("el motor descargado no coincide con el esperado; no se usa, reintenta")
	}
	return nil
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// extractArchive unpacks .zip or .tar.gz with a path-traversal
// guard: nothing may land outside dir.
func extractArchive(archivePath, dir string) error {
	cleanDir := filepath.Clean(dir)
	write := func(name string, mode os.FileMode, r io.Reader) error {
		target := filepath.Join(cleanDir, name)
		if target != cleanDir && !strings.HasPrefix(target, cleanDir+string(os.PathSeparator)) {
			return fmt.Errorf("archivo con ruta insegura: %s", name)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		f, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
		if err != nil {
			return err
		}
		_, cerr := io.Copy(f, r)
		if cerr != nil {
			f.Close()
			return cerr
		}
		return f.Close()
	}
	if strings.HasSuffix(archivePath, ".zip") {
		zr, err := zip.OpenReader(archivePath)
		if err != nil {
			return err
		}
		defer zr.Close()
		for _, entry := range zr.File {
			if entry.FileInfo().IsDir() {
				continue
			}
			rc, err := entry.Open()
			if err != nil {
				return err
			}
			err = write(entry.Name, entry.Mode(), rc)
			rc.Close()
			if err != nil {
				return err
			}
		}
		return nil
	}
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if hdr.Typeflag == tar.TypeSymlink {
			// llama.cpp ships libllama.so.1 -> libllama.so.1.x links;
			// without them the engine cannot start. Only relative
			// links that stay inside the engine dir are recreated.
			target := filepath.Join(cleanDir, hdr.Name)
			if !strings.HasPrefix(target, cleanDir+string(os.PathSeparator)) || filepath.IsAbs(hdr.Linkname) {
				return fmt.Errorf("enlace inseguro en el paquete: %s", hdr.Name)
			}
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			_ = os.Remove(target)
			if err := os.Symlink(hdr.Linkname, target); err != nil {
				return err
			}
			continue
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		if err := write(hdr.Name, os.FileMode(hdr.Mode), tr); err != nil {
			return err
		}
	}
}

// ringBuffer es el log del motor: acotado y seguro entre
// goroutines. Antes era un bytes.Buffer pelado compartido por
// stdout y stderr (dos goroutines de copia de os/exec escribiendo
// a la vez = carrera) leído sin lock al fallar el arranque, y
// crecía sin cota mientras el motor viviera.
type ringBuffer struct {
	mu  sync.Mutex
	buf []byte
	cap int
}

func newRingBuffer(capacity int) *ringBuffer { return &ringBuffer{cap: capacity} }

func (r *ringBuffer) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf = append(r.buf, p...)
	if len(r.buf) > r.cap {
		// Conservar la cola: es lo que explica un fallo.
		r.buf = append(r.buf[:0], r.buf[len(r.buf)-r.cap:]...)
	}
	return len(p), nil
}

func (r *ringBuffer) String() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return string(r.buf)
}

// RunningEngine is Chase's own engine subprocess.
type RunningEngine struct {
	BaseURL  string // http://127.0.0.1:<port>/v1
	cmd      *exec.Cmd
	exited   chan struct{}
	log      *ringBuffer
	cancel   context.CancelFunc
	stopOnce sync.Once
}

// Every live engine is registered so shutdown paths (API,
// Telegram, desktop, one-shot errors, signals) can kill ALL
// local-model children, including one started mid-chat by the
// installer flow whose stop func lives inside the agent.
var (
	enginesMu sync.Mutex
	engines   = map[*RunningEngine]bool{}
)

func registerEngine(e *RunningEngine) {
	enginesMu.Lock()
	engines[e] = true
	enginesMu.Unlock()
}

func unregisterEngine(e *RunningEngine) {
	enginesMu.Lock()
	delete(engines, e)
	enginesMu.Unlock()
}

// StopAllEngines kills the process group of every running
// local-model engine. Safe to call when none run, and twice.
func StopAllEngines() {
	enginesMu.Lock()
	live := make([]*RunningEngine, 0, len(engines))
	for e := range engines {
		live = append(live, e)
	}
	enginesMu.Unlock()
	for _, e := range live {
		e.Stop()
	}
}

// Stop kills the engine's whole process group (engine plus any
// child it spawned), never just the direct process: a surviving
// grandchild kept the port/RAM and held the stdout pipe open,
// which also hung Wait. Safe to call twice.
// Stop es seguro llamarlo en concurrencia y repetido: el cuerpo
// corre una sola vez (sync.Once); los demás llamadores esperan a
// que ese único cierre termine. Antes dos Stop simultáneos
// leían/escribían e.cmd en carrera y podían matar dos veces.
func (e *RunningEngine) Stop() {
	if e == nil {
		return
	}
	e.stopOnce.Do(func() {
		unregisterEngine(e)
		if e.cancel != nil {
			e.cancel() // CommandContext: Cancel mata el grupo entero
		} else if e.cmd != nil && e.cmd.Process != nil {
			killEngineTree(e.cmd)
		}
		if e.exited != nil {
			select {
			case <-e.exited:
			case <-time.After(5 * time.Second):
			}
		}
	})
}

// engineContextTokens es la ventana real con la que arranca
// llama-server: la declarada para el cliente en
// CHASE_MODEL_CONTEXT_TOKENS, acotada a lo probado (2048-8192);
// sin declarar, el piso seguro 2048. Motor y cliente deben
// coincidir o el 400 de contexto vuelve.
func engineContextTokens() int {
	for _, key := range []string{"CHASE_MODEL_CONTEXT_TOKENS", "CHASE_CONTEXT_TOKENS"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				if n < 2048 {
					return 2048
				}
				if n > 8192 {
					return 8192
				}
				return n
			}
		}
	}
	return 2048
}

// StartEngine launches the managed engine with the model file on
// a free loopback port and waits until it answers. The user never
// sees or types this.
func StartEngine(engineBin, modelFile string) (*RunningEngine, error) {
	return StartEngineContext(context.Background(), engineBin, modelFile)
}

// StartEngineContext acota la ESPERA de arranque con ctx; el
// motor ya arrancado vive con contexto propio y muere solo con
// Stop/StopAllEngines (cancelar el turno que lo pidió no debe
// matar el motor que los demás turnos usan).
func StartEngineContext(ctx context.Context, engineBin, modelFile string) (*RunningEngine, error) {
	engineBin = absPath(engineBin)
	modelFile = absPath(modelFile)
	if st, err := os.Stat(engineBin); err != nil || st.IsDir() {
		return nil, fmt.Errorf("el motor local no está en %s; Chase lo vuelve a descargar con «descárgalo» o chase modelo-local", engineBin)
	}
	_ = os.Chmod(engineBin, 0o755)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	logBuf := newRingBuffer(64 << 10)
	engCtx, engCancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(engCtx, engineBin,
		"-m", modelFile,
		"--host", "127.0.0.1",
		"--port", fmt.Sprint(port),
		// El contexto real del motor debe ser el declarado en
		// CHASE_MODEL_CONTEXT_TOKENS (EnvLines lo dimensiona por
		// RAM: 2048-8192). Arrancar siempre en 2048 mientras el
		// cliente paginaba para 4096/8192 era el HTTP 400 del
		// Qwen2.5 1.5B en vivo (2026-12-20): llama.cpp rechaza
		// prompt+salida que excede su -c.
		"-c", fmt.Sprint(engineContextTokens()),
		"--embedding", // local embeddings auxiliary on the same GGUF (/v1/embeddings), chat unaffected
		"--no-webui",
	)
	cmd.Stdout = logBuf
	cmd.Stderr = logBuf
	cmd.Dir = filepath.Dir(engineBin)
	cmd.Env = entornoMotor(filepath.Dir(engineBin))
	prepareEngineCmd(cmd)                                         // own process group: shutdown kills the tree
	cmd.Cancel = func() error { killEngineTree(cmd); return nil } // cancelar = matar el grupo entero
	if err := cmd.Start(); err != nil {
		engCancel()
		return nil, fmt.Errorf("arrancar el motor local: %w", err)
	}
	exited := make(chan struct{})
	eng := &RunningEngine{BaseURL: fmt.Sprintf("http://127.0.0.1:%d/v1", port), cmd: cmd, log: logBuf, cancel: engCancel, exited: exited}
	go func() { _ = cmd.Wait(); close(exited) }()
	registerEngine(eng)
	deadline := time.Now().Add(3 * time.Minute) // old PCs load slowly
	client := &http.Client{Timeout: 2 * time.Second}
	for time.Now().Before(deadline) {
		resp, err := client.Get(strings.TrimSuffix(eng.BaseURL, "/v1") + "/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return eng, nil
			}
		}
		select {
		case <-ctx.Done():
			eng.Stop()
			return nil, ctx.Err()
		case <-exited:
			unregisterEngine(eng)
			engCancel()
			tail := logBuf.String()
			if len(tail) > 600 {
				tail = tail[len(tail)-600:]
			}
			return nil, fmt.Errorf("el motor local se detuvo al arrancar. Detalle: %s", strings.TrimSpace(tail))
		default:
		}
		select {
		case <-ctx.Done():
			eng.Stop()
			return nil, ctx.Err()
		case <-time.After(300 * time.Millisecond):
		}
	}
	eng.Stop()
	tail := logBuf.String()
	if len(tail) > 600 {
		tail = tail[len(tail)-600:]
	}
	return nil, fmt.Errorf("el motor local no respondió a tiempo. Detalle: %s", strings.TrimSpace(tail))
}

// entornoMotor es la lista blanca de entorno para el binario
// externo llama.cpp (B4, M-398): antes heredaba os.Environ()
// entero, incluidas las claves API de nube del dueño, hacia un
// proceso que no las necesita para nada. Solo pasan las variables
// que un binario nativo necesita para arrancar (rutas, temporales,
// GPU visible) y las librerías del propio motor; ningún secreto
// de Chase ni del entorno del usuario viaja al subproceso.
func entornoMotor(dirMotor string) []string {
	permitidas := []string{
		"PATH", "HOME", "TMPDIR", "TEMP", "TMP", "LANG", "LC_ALL",
		"SystemRoot", "WINDIR", "USERPROFILE", "LOCALAPPDATA", "APPDATA",
		"CUDA_VISIBLE_DEVICES", "HIP_VISIBLE_DEVICES", "ROCR_VISIBLE_DEVICES",
		"GGML_CUDA_NO_PINNED", "OMP_NUM_THREADS",
	}
	env := make([]string, 0, len(permitidas)+2)
	for _, k := range permitidas {
		if v, ok := os.LookupEnv(k); ok {
			env = append(env, k+"="+v)
		}
	}
	return append(env,
		"LD_LIBRARY_PATH="+dirMotor,
		"DYLD_LIBRARY_PATH="+dirMotor)
}

// MaybeStartFromEnv is the invisible autostart: when Chase is
// configured with its downloaded local model (CHASE_LOCAL_MODEL_FILE)
// and no other API base was chosen by the user, Chase downloads
// its engine if missing, starts it and points itself at it.
// Returns a stop func (nil when nothing was started).
func MaybeStartFromEnv() (func(), error) {
	modelFile := os.Getenv("CHASE_LOCAL_MODEL_FILE")
	if modelFile == "" {
		return nil, nil
	}
	if p := os.Getenv("CHASE_PROVIDER"); p != "" && p != "llamacpp" {
		return nil, nil // user chose another provider; respect it
	}
	if base := os.Getenv("CHASE_API_BASE"); base != "" && base != "http://127.0.0.1:8080/v1" {
		return nil, nil // user pointed Chase somewhere explicit
	}
	if _, err := os.Stat(modelFile); err != nil {
		return nil, fmt.Errorf("el modelo local configurado no está en %s; ejecuta: chase modelo-local", modelFile)
	}
	// If something already answers on the classic port, use it
	// as-is (a user-run engine) instead of starting a second one.
	if base := os.Getenv("CHASE_API_BASE"); base == "http://127.0.0.1:8080/v1" && reachable(base) {
		return nil, nil
	}
	modelDir := filepath.Dir(modelFile)
	bin, err := EnsureEngine(modelDir, nil)
	if err != nil {
		return nil, err
	}
	eng, err := StartEngine(bin, modelFile)
	if err != nil {
		return nil, err
	}
	_ = os.Setenv("CHASE_API_BASE", eng.BaseURL)
	return eng.Stop, nil
}

func reachable(base string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(base, "/v1")+"/health", nil)
	if err != nil {
		return false
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// MaybeStartOfflineReserve starts the downloaded local model as
// the OFFLINE RESERVE (M-315) when the user chose a remote API:
// with internet the API answers; without signal the chain falls
// through to this engine. It never changes provider/model/key.
// No-op when: no model file, reserve disabled, or the local
// model already IS the primary (MaybeStartFromEnv owns that).
func MaybeStartOfflineReserve() (func(), error) {
	if v := strings.ToLower(os.Getenv("CHASE_OFFLINE_FALLBACK")); v == "off" || v == "no" || v == "0" {
		return nil, nil
	}
	modelFile := os.Getenv("CHASE_LOCAL_MODEL_FILE")
	if modelFile == "" {
		return nil, nil
	}
	if p := os.Getenv("CHASE_PROVIDER"); p == "llamacpp" || p == "" && os.Getenv("CHASE_API_KEY") == "" && os.Getenv("CHASE_API_BASE") == "" {
		return nil, nil // local is primary (or nothing chosen): not a reserve
	}
	modelFile = absPath(modelFile)
	if _, err := os.Stat(modelFile); err != nil {
		return nil, nil // reserve not downloaded: honest no-op, offer lives in chat/setup
	}
	bin, err := EnsureEngine(filepath.Dir(modelFile), nil)
	if err != nil {
		return nil, err
	}
	eng, err := StartEngine(bin, modelFile)
	if err != nil {
		return nil, err
	}
	_ = os.Setenv("CHASE_OFFLINE_BASE_URL", eng.BaseURL)
	if os.Getenv("CHASE_OFFLINE_MODEL_ID") == "" {
		_ = os.Setenv("CHASE_OFFLINE_MODEL_ID", strings.TrimSuffix(filepath.Base(modelFile), filepath.Ext(modelFile)))
	}
	return eng.Stop, nil
}

// --- Lazy engine start (0.38) -------------------------------------
// A resident process (daemon, scheduler, telegram, api) must not
// keep llama-server resident just for existing: the engine starts
// on the first real model call. EnsureEnginesFromEnv is the
// one-time gate; concurrent first calls serialize on the mutex,
// a failure is retried on the next model call (never cached as
// permanent), and StopAllEngines still owns shutdown.

var (
	lazyMu      sync.Mutex
	lazyDone    bool
	primaryDone bool
	reserveDone bool
	// injectable for tests
	startPrimaryFn = MaybeStartFromEnv
	startReserveFn = MaybeStartOfflineReserve
)

// EnsureEnginesFromEnv starts the primary local engine and/or the
// offline reserve if configured, exactly once on success. It
// reports whether this call performed the start. The stop funcs
// are intentionally dropped: engines register themselves and
// StopAllEngines kills the whole tree at shutdown.
func EnsureEnginesFromEnv() (started bool, err error) {
	lazyMu.Lock()
	defer lazyMu.Unlock()
	if lazyDone {
		return false, nil
	}
	if !primaryDone {
		if _, err := startPrimaryFn(); err != nil {
			return false, err
		}
		primaryDone = true
	}
	if !reserveDone {
		if _, err := startReserveFn(); err != nil {
			return false, err
		}
		reserveDone = true
	}
	// Auxiliar de embeddings propio (M-627): si el paquete
	// auxiliar está descargado, su motor arranca junto al
	// principal y publica su endpoint en el proceso. Un fallo
	// aquí no tumba el modelo principal: embeddings degrada a
	// memoria local BM25/semántica y /status lo declara.
	_, _ = MaybeStartAuxEmbeddings()
	lazyDone = true
	return true, nil
}

// EnginesStarted reports whether the lazy gate already ran.
func EnginesStarted() bool {
	lazyMu.Lock()
	defer lazyMu.Unlock()
	return lazyDone
}

// MaybeStartAuxEmbeddings starts the downloaded local embeddings
// auxiliary (nomic-embed-text) on its own llama.cpp instance and
// publishes CHASE_MODEL_EMBEDDINGS/_BASE in this process (dynamic
// loopback port, never persisted). No-op when the pack was not
// downloaded or the owner already pointed embeddings elsewhere.
func MaybeStartAuxEmbeddings() (func(), error) {
	if os.Getenv("CHASE_MODEL_EMBEDDINGS_BASE") != "" {
		return nil, nil // owner pointed it somewhere explicit
	}
	modelFile := os.Getenv("CHASE_LOCAL_MODEL_FILE")
	if modelFile == "" {
		return nil, nil
	}
	modelDir := filepath.Dir(absPath(modelFile))
	var aux *LocalAux
	for i := range LocalAuxPack() {
		la := LocalAuxPack()[i]
		if la.Class == "embeddings" {
			aux = &la
			break
		}
	}
	if aux == nil {
		return nil, nil
	}
	path := filepath.Join(AuxDir(modelDir), aux.Model.File)
	if fi, err := os.Stat(path); err != nil || fi.Size() != aux.Model.SizeBytes {
		return nil, nil // not downloaded: honest no-op, status declares it
	}
	bin, err := EnsureEngine(modelDir, nil)
	if err != nil {
		return nil, err
	}
	eng, err := StartEngine(bin, path)
	if err != nil {
		return nil, err
	}
	_ = os.Setenv("CHASE_MODEL_EMBEDDINGS", aux.Model.ID)
	_ = os.Setenv("CHASE_MODEL_EMBEDDINGS_BASE", eng.BaseURL)
	return eng.Stop, nil
}
