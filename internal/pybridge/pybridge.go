// Package pybridge provides an optional, pure-Go, zero-CGO bridge to an
// isolated Python virtual environment for executing a closed allowlist of
// built-in helper tasks. It never executes arbitrary user- or model-supplied
// Python code.
package pybridge

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultTimeout is applied to Run calls when Request.Timeout <= 0.
	DefaultTimeout = 30 * time.Second
	// MaxTimeout caps any caller-requested Run timeout.
	MaxTimeout = 5 * time.Minute
	// DefaultInitTimeout is applied to InitVenv and InstallPackage operations.
	DefaultInitTimeout = 2 * time.Minute
	// DefaultMaxOutputBytes is the per-stream (stdout/stderr) capture limit.
	DefaultMaxOutputBytes = 1 << 20 // 1 MiB
	// MaxOutputBytesLimit caps caller-requested output limits.
	MaxOutputBytesLimit = 8 << 20 // 8 MiB
	// DefaultMaxInputBytes caps stdin passed to a task to avoid unbounded memory use.
	DefaultMaxInputBytes = 4 << 20 // 4 MiB
)

var (
	// ErrStateDirRequired indicates an empty stateDir was provided.
	ErrStateDirRequired = errors.New("pybridge: stateDir is required")
	// ErrVenvNotReady indicates the isolated venv Python binary is missing.
	ErrVenvNotReady = errors.New("pybridge: isolated venv is not initialized")
	// ErrTaskNotAllowed indicates the requested task is not in the closed allowlist.
	ErrTaskNotAllowed = errors.New("pybridge: task is not in allowlist")
	// ErrPackageNotAllowed indicates the requested package is not in the closed allowlist.
	ErrPackageNotAllowed = errors.New("pybridge: package is not in allowlist")
	// ErrOwnerConfirmRequired indicates a mutating action lacked explicit owner confirmation.
	ErrOwnerConfirmRequired = errors.New("pybridge: owner exact confirmation is required")
	// ErrPythonNotFound indicates no system Python interpreter was found in PATH.
	ErrPythonNotFound = errors.New("pybridge: python interpreter not found")
	// ErrInputTooLarge indicates RunRequest.Input exceeded DefaultMaxInputBytes.
	ErrInputTooLarge = errors.New("pybridge: input exceeds maximum allowed size")
)

// Status describes the current availability of the optional isolated Python venv.
type Status struct {
	StateDir          string   `json:"state_dir"`
	VenvDir           string   `json:"venv_dir"`
	PythonPath        string   `json:"python_path,omitempty"`
	SystemPython      string   `json:"system_python,omitempty"`
	VenvExists        bool     `json:"venv_exists"`
	Ready             bool     `json:"ready"`
	InstalledPackages []string `json:"installed_packages,omitempty"`
	AllowedPackages   []string `json:"allowed_packages"`
	Tasks             []string `json:"tasks"`
	Error             string   `json:"error,omitempty"`
}

// RunRequest configures execution of a single allowlisted task inside the venv.
type RunRequest struct {
	Task           string        `json:"task"`
	Input          []byte        `json:"input,omitempty"`
	Timeout        time.Duration `json:"timeout,omitempty"`
	MaxOutputBytes int           `json:"max_output_bytes,omitempty"`
}

// RunResult captures the bounded outcome of an allowlisted task execution.
type RunResult struct {
	Task            string        `json:"task"`
	Stdout          string        `json:"stdout"`
	Stderr          string        `json:"stderr,omitempty"`
	ExitCode        int           `json:"exit_code"`
	Duration        time.Duration `json:"duration"`
	StdoutTruncated bool          `json:"stdout_truncated,omitempty"`
	StderrTruncated bool          `json:"stderr_truncated,omitempty"`
	TimedOut        bool          `json:"timed_out,omitempty"`
}

// Closed allowlist of built-in Python scripts. Input is always read from stdin,
// never interpolated into source code or argv.
var taskScripts = map[string]string{
	"version": `
import json, platform, sys
print(json.dumps({
    "python_version": sys.version,
    "executable": sys.executable,
    "platform": platform.platform(),
    "isolated": bool(getattr(sys.flags, "isolated", 0)),
}))
`,
	"json_validate": `
import json, sys
raw = sys.stdin.read()
try:
    obj = json.loads(raw)
except Exception as exc:
    print(json.dumps({"valid": False, "error": str(exc)}))
    sys.exit(0)
info = {"valid": True, "type": type(obj).__name__}
if isinstance(obj, dict):
    info["keys"] = len(obj)
elif isinstance(obj, list):
    info["length"] = len(obj)
print(json.dumps(info))
`,
	"csv_summary": `
import csv, io, json, sys
raw = sys.stdin.read()
reader = csv.reader(io.StringIO(raw))
rows = list(reader)
if not rows:
    print(json.dumps({"columns": [], "rows": 0, "sample": []}))
else:
    print(json.dumps({"columns": rows[0], "rows": max(0, len(rows) - 1), "sample": rows[1:6]}))
`,
	"stats_basic": `
import json, math, statistics, sys
raw = sys.stdin.read().strip()
obj = json.loads(raw) if raw else []
if isinstance(obj, dict):
    vals = obj.get("values", [])
else:
    vals = obj
nums = [float(x) for x in vals]
if not nums:
    print(json.dumps({"count": 0}))
else:
    out = {
        "count": len(nums),
        "min": min(nums),
        "max": max(nums),
        "mean": statistics.fmean(nums),
        "median": statistics.median(nums),
        "stdev": statistics.pstdev(nums) if len(nums) > 1 else 0.0,
    }
    if any(not math.isfinite(v) for v in out.values() if isinstance(v, float)):
        print(json.dumps({"error": "non-finite result"}))
        sys.exit(1)
    print(json.dumps(out))
`,
	"text_stats": `
import json, sys
data = sys.stdin.buffer.read()
text = data.decode("utf-8", errors="replace")
print(json.dumps({
    "bytes": len(data),
    "chars": len(text),
    "words": len(text.split()),
    "lines": len(text.splitlines()),
}))
`,
	"sha256": `
import hashlib, json, sys
data = sys.stdin.buffer.read()
print(json.dumps({"sha256": hashlib.sha256(data).hexdigest(), "bytes": len(data)}))
`,
	"env_probe": `
import json, os, sys
print(json.dumps({
    "env_names": sorted(os.environ.keys()),
    "isolated": bool(getattr(sys.flags, "isolated", 0)),
}))
`,
}

// Closed allowlist of packages permitted for InstallPackage.
var allowedPackages = map[string]string{
	"matplotlib":   "matplotlib",
	"numpy":        "numpy",
	"openpyxl":     "openpyxl",
	"pandas":       "pandas",
	"pillow":       "pillow",
	"pypdf":        "pypdf",
	"python-docx":  "python-docx",
	"scikit-learn": "scikit-learn",
	"scipy":        "scipy",
	"sympy":        "sympy",
	"tabulate":     "tabulate",
}

// Substrings that must never survive in the child environment.
var forbiddenEnvSubstrings = []string{
	"API",
	"TOKEN",
	"SECRET",
	"KEY",
	"PASSWORD",
	"PASSWD",
	"CREDENTIAL",
	"AUTH",
	"COOKIE",
	"SESSION",
	"PRIVATE",
}

// Safe baseline environment variables preserved from the host when present
// (provided they do not match forbiddenEnvSubstrings).
var allowedEnvKeys = map[string]struct{}{
	"LANG":       {},
	"LC_ALL":     {},
	"LC_CTYPE":   {},
	"PATH":       {},
	"SYSTEMROOT": {},
	"TEMP":       {},
	"TERM":       {},
	"TMP":        {},
	"TMPDIR":     {},
	"TZ":         {},
}

// ListTasks returns a sorted copy of the allowlisted task names.
func ListTasks() []string {
	out := make([]string, 0, len(taskScripts))
	for k := range taskScripts {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ListAllowedPackages returns a sorted copy of the closed package allowlist.
func ListAllowedPackages() []string {
	out := make([]string, 0, len(allowedPackages))
	for k := range allowedPackages {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Check inspects stateDir and reports whether the isolated Python venv is ready.
func Check(stateDir string) Status {
	st := Status{
		StateDir:        stateDir,
		AllowedPackages: ListAllowedPackages(),
		Tasks:           ListTasks(),
	}
	if strings.TrimSpace(stateDir) == "" {
		st.Error = ErrStateDirRequired.Error()
		return st
	}

	st.VenvDir = venvPath(stateDir)
	if info, err := os.Stat(st.VenvDir); err == nil && info.IsDir() {
		st.VenvExists = true
	}

	if sysPy, err := findSystemPython(); err == nil {
		st.SystemPython = sysPy
	}

	if pyPath := findVenvPython(st.VenvDir); pyPath != "" {
		st.PythonPath = pyPath
		st.Ready = true
		st.InstalledPackages = listInstalledPackages(st.VenvDir)
	}
	return st
}

// InitVenv creates the isolated Python virtual environment under stateDir.
// It requires ownerExactConfirm == true.
func InitVenv(ctx context.Context, stateDir string, ownerExactConfirm bool) (Status, error) {
	if !ownerExactConfirm {
		return Check(stateDir), ErrOwnerConfirmRequired
	}
	if strings.TrimSpace(stateDir) == "" {
		return Check(stateDir), ErrStateDirRequired
	}
	sysPy, err := findSystemPython()
	if err != nil {
		return Check(stateDir), err
	}

	vDir := venvPath(stateDir)
	if err := os.MkdirAll(filepath.Dir(vDir), 0o700); err != nil {
		return Check(stateDir), fmt.Errorf("pybridge: create parent dir: %w", err)
	}

	runCtx, cancel := withBoundedTimeout(ctx, DefaultInitTimeout, MaxTimeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, sysPy, "-I", "-m", "venv", vDir)
	cmd.Env = filteredEnv(os.Environ())
	cmd.Dir = filepath.Dir(vDir)
	stdout := newCappedBuffer(DefaultMaxOutputBytes)
	stderr := newCappedBuffer(DefaultMaxOutputBytes)
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = strings.TrimSpace(stdout.String())
		}
		if msg != "" {
			return Check(stateDir), fmt.Errorf("pybridge: init venv failed: %w: %s", err, msg)
		}
		return Check(stateDir), fmt.Errorf("pybridge: init venv failed: %w", err)
	}
	return Check(stateDir), nil
}

// InstallPackage installs a single package from the closed allowlist into the
// isolated venv. It requires BOTH ownerExactConfirm == true AND an exact
// allowlisted package name.
func InstallPackage(ctx context.Context, stateDir string, pkg string, ownerExactConfirm bool) (RunResult, error) {
	if !ownerExactConfirm {
		return RunResult{}, ErrOwnerConfirmRequired
	}
	if strings.TrimSpace(stateDir) == "" {
		return RunResult{}, ErrStateDirRequired
	}

	canonical, ok := allowedPackages[strings.ToLower(strings.TrimSpace(pkg))]
	if !ok {
		return RunResult{}, fmt.Errorf("%w: %q", ErrPackageNotAllowed, pkg)
	}

	vDir := venvPath(stateDir)
	pyPath := findVenvPython(vDir)
	if pyPath == "" {
		return RunResult{}, ErrVenvNotReady
	}

	runCtx, cancel := withBoundedTimeout(ctx, DefaultInitTimeout, MaxTimeout)
	defer cancel()

	start := time.Now()
	cmd := exec.CommandContext(runCtx, pyPath, "-I", "-m", "pip", "install",
		"--disable-pip-version-check", "--no-input", "--only-binary=:all:", canonical)
	cmd.Env = filteredEnv(os.Environ())
	cmd.Dir = vDir

	stdout := newCappedBuffer(DefaultMaxOutputBytes)
	stderr := newCappedBuffer(DefaultMaxOutputBytes)
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	err := cmd.Run()
	res := RunResult{
		Task:            "pip_install:" + canonical,
		Stdout:          stdout.String(),
		Stderr:          stderr.String(),
		Duration:        time.Since(start),
		StdoutTruncated: stdout.Truncated(),
		StderrTruncated: stderr.Truncated(),
		TimedOut:        errors.Is(runCtx.Err(), context.DeadlineExceeded),
	}
	if err != nil {
		if exitErr := (*exec.ExitError)(nil); errors.As(err, &exitErr) {
			res.ExitCode = exitErr.ExitCode()
		} else {
			res.ExitCode = -1
		}
		return res, fmt.Errorf("pybridge: install package %q: %w", canonical, err)
	}
	return res, nil
}

// Run executes an allowlisted task inside the isolated Python venv using -I,
// a minimal filtered environment, a bounded timeout, and capped stdout/stderr.
func Run(ctx context.Context, stateDir string, req RunRequest) (RunResult, error) {
	if strings.TrimSpace(stateDir) == "" {
		return RunResult{}, ErrStateDirRequired
	}
	script, ok := taskScripts[req.Task]
	if !ok {
		return RunResult{}, fmt.Errorf("%w: %q", ErrTaskNotAllowed, req.Task)
	}
	if len(req.Input) > DefaultMaxInputBytes {
		return RunResult{}, ErrInputTooLarge
	}

	vDir := venvPath(stateDir)
	pyPath := findVenvPython(vDir)
	if pyPath == "" {
		return RunResult{}, ErrVenvNotReady
	}

	timeout := req.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	if timeout > MaxTimeout {
		timeout = MaxTimeout
	}
	maxOut := req.MaxOutputBytes
	if maxOut <= 0 {
		maxOut = DefaultMaxOutputBytes
	}
	if maxOut > MaxOutputBytesLimit {
		maxOut = MaxOutputBytesLimit
	}

	runCtx, cancel := withBoundedTimeout(ctx, timeout, MaxTimeout)
	defer cancel()

	start := time.Now()
	cmd := exec.CommandContext(runCtx, pyPath, "-I", "-c", script)
	cmd.Env = filteredEnv(os.Environ())
	cmd.Dir = vDir
	if len(req.Input) > 0 {
		cmd.Stdin = bytes.NewReader(req.Input)
	}

	stdout := newCappedBuffer(maxOut)
	stderr := newCappedBuffer(maxOut)
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	err := cmd.Run()
	res := RunResult{
		Task:            req.Task,
		Stdout:          stdout.String(),
		Stderr:          stderr.String(),
		Duration:        time.Since(start),
		StdoutTruncated: stdout.Truncated(),
		StderrTruncated: stderr.Truncated(),
		TimedOut:        errors.Is(runCtx.Err(), context.DeadlineExceeded),
	}
	if err != nil {
		if exitErr := (*exec.ExitError)(nil); errors.As(err, &exitErr) {
			res.ExitCode = exitErr.ExitCode()
		} else {
			res.ExitCode = -1
		}
		if res.TimedOut {
			return res, context.DeadlineExceeded
		}
		return res, fmt.Errorf("pybridge: task %q failed: %w", req.Task, err)
	}
	return res, nil
}

func venvPath(stateDir string) string {
	return filepath.Join(stateDir, "pybridge", "venv")
}

func findSystemPython() (string, error) {
	for _, candidate := range []string{"python3", "python"} {
		if p, err := exec.LookPath(candidate); err == nil {
			return p, nil
		}
	}
	return "", ErrPythonNotFound
}

func findVenvPython(vDir string) string {
	var candidates []string
	if runtime.GOOS == "windows" {
		candidates = []string{
			filepath.Join(vDir, "Scripts", "python.exe"),
			filepath.Join(vDir, "Scripts", "python3.exe"),
		}
	} else {
		candidates = []string{
			filepath.Join(vDir, "bin", "python3"),
			filepath.Join(vDir, "bin", "python"),
		}
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	return ""
}

func listInstalledPackages(vDir string) []string {
	var globs []string
	if runtime.GOOS == "windows" {
		globs = []string{filepath.Join(vDir, "Lib", "site-packages", "*.dist-info")}
	} else {
		globs = []string{filepath.Join(vDir, "lib", "python*", "site-packages", "*.dist-info")}
	}
	seen := map[string]struct{}{}
	for _, g := range globs {
		matches, err := filepath.Glob(g)
		if err != nil {
			continue
		}
		for _, m := range matches {
			base := strings.TrimSuffix(filepath.Base(m), ".dist-info")
			if i := strings.IndexByte(base, '-'); i > 0 {
				base = base[:i]
			}
			base = strings.ToLower(strings.ReplaceAll(base, "_", "-"))
			if base != "" {
				seen[base] = struct{}{}
			}
		}
	}
	if len(seen) == 0 {
		return nil
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func filteredEnv(environ []string) []string {
	out := make([]string, 0, len(allowedEnvKeys)+3)
	for _, kv := range environ {
		idx := strings.IndexByte(kv, '=')
		if idx <= 0 {
			continue
		}
		key := kv[:idx]
		upper := strings.ToUpper(key)
		if _, ok := allowedEnvKeys[upper]; !ok {
			continue
		}
		if hasForbiddenEnvSubstring(upper) {
			continue
		}
		out = append(out, kv)
	}
	out = append(out,
		"PYTHONDONTWRITEBYTECODE=1",
		"PYTHONNOUSERSITE=1",
		"PYTHONUTF8=1",
	)
	return out
}

func hasForbiddenEnvSubstring(upperKey string) bool {
	for _, sub := range forbiddenEnvSubstrings {
		if strings.Contains(upperKey, sub) {
			return true
		}
	}
	return false
}

func withBoundedTimeout(ctx context.Context, d, maxD time.Duration) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if d <= 0 || d > maxD {
		d = maxD
	}
	return context.WithTimeout(ctx, d)
}

type cappedBuffer struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func newCappedBuffer(limit int) *cappedBuffer {
	if limit <= 0 {
		limit = DefaultMaxOutputBytes
	}
	return &cappedBuffer{limit: limit}
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	rem := c.limit - c.buf.Len()
	if rem <= 0 {
		c.truncated = true
		return len(p), nil
	}
	if len(p) > rem {
		_, _ = c.buf.Write(p[:rem])
		c.truncated = true
		return len(p), nil
	}
	_, _ = c.buf.Write(p)
	return len(p), nil
}

func (c *cappedBuffer) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.buf.String()
}

func (c *cappedBuffer) Truncated() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.truncated
}
