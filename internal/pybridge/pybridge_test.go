package pybridge

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCheckEmptyAndMissing(t *testing.T) {
	st := Check("")
	if st.Ready || st.VenvExists {
		t.Fatalf("expected empty stateDir not ready, got %+v", st)
	}
	if st.Error == "" {
		t.Fatalf("expected error for empty stateDir")
	}

	dir := t.TempDir()
	st = Check(dir)
	if st.Ready || st.VenvExists {
		t.Fatalf("expected missing venv not ready, got %+v", st)
	}
	if st.VenvDir != filepath.Join(dir, "pybridge", "venv") {
		t.Fatalf("unexpected VenvDir: %q", st.VenvDir)
	}
	if len(st.Tasks) == 0 || len(st.AllowedPackages) == 0 {
		t.Fatalf("expected non-empty tasks and allowed packages")
	}
}

func TestListTasksAndAllowedPackagesSortedAndCopied(t *testing.T) {
	tasks := ListTasks()
	if len(tasks) == 0 {
		t.Fatal("expected tasks")
	}
	if !slices.IsSorted(tasks) {
		t.Fatalf("tasks not sorted: %v", tasks)
	}
	orig := tasks[0]
	tasks[0] = "tampered"
	if ListTasks()[0] != orig {
		t.Fatal("ListTasks returned shared slice")
	}

	pkgs := ListAllowedPackages()
	if len(pkgs) == 0 {
		t.Fatal("expected allowed packages")
	}
	if !slices.IsSorted(pkgs) {
		t.Fatalf("allowed packages not sorted: %v", pkgs)
	}
	origPkg := pkgs[0]
	pkgs[0] = "evil-pkg"
	if ListAllowedPackages()[0] != origPkg {
		t.Fatal("ListAllowedPackages returned shared slice")
	}
}

func TestFilteredEnvStripsSecretsAndKeepsMinimal(t *testing.T) {
	in := []string{
		"PATH=/usr/bin:/bin",
		"LANG=C.UTF-8",
		"OPENAI_API_KEY=sk-123",
		"GITHUB_TOKEN=ghp_abc",
		"APP_SECRET=shh",
		"AWS_SECRET_ACCESS_KEY=xyz",
		"PRIVATE_KEY=pem",
		"API_ENDPOINT=https://example.com",
		"DB_PASSWORD=pw",
		"UNRELATED_CUSTOM_VAR=dropme",
		"AUTH_HEADER=bearer",
		"BAD_ENTRY_NO_EQUALS",
	}
	got := filteredEnv(in)
	gotMap := map[string]string{}
	for _, kv := range got {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			t.Fatalf("invalid env entry: %q", kv)
		}
		gotMap[k] = v
	}

	for _, mustDrop := range []string{
		"OPENAI_API_KEY",
		"GITHUB_TOKEN",
		"APP_SECRET",
		"AWS_SECRET_ACCESS_KEY",
		"PRIVATE_KEY",
		"API_ENDPOINT",
		"DB_PASSWORD",
		"UNRELATED_CUSTOM_VAR",
		"AUTH_HEADER",
	} {
		if _, exists := gotMap[mustDrop]; exists {
			t.Fatalf("expected %s to be stripped, got env=%v", mustDrop, got)
		}
	}

	if gotMap["PATH"] != "/usr/bin:/bin" {
		t.Fatalf("expected PATH preserved, got %q", gotMap["PATH"])
	}
	if gotMap["LANG"] != "C.UTF-8" {
		t.Fatalf("expected LANG preserved, got %q", gotMap["LANG"])
	}
	if gotMap["PYTHONDONTWRITEBYTECODE"] != "1" || gotMap["PYTHONNOUSERSITE"] != "1" || gotMap["PYTHONUTF8"] != "1" {
		t.Fatalf("expected python isolation env vars set, got %v", gotMap)
	}
}

func TestInitVenvRequiresOwnerConfirm(t *testing.T) {
	dir := t.TempDir()
	_, err := InitVenv(context.Background(), dir, false)
	if !errors.Is(err, ErrOwnerConfirmRequired) {
		t.Fatalf("expected ErrOwnerConfirmRequired, got %v", err)
	}
	_, err = InitVenv(context.Background(), "", true)
	if !errors.Is(err, ErrStateDirRequired) {
		t.Fatalf("expected ErrStateDirRequired, got %v", err)
	}
}

func TestInstallPackageGuards(t *testing.T) {
	dir := t.TempDir()

	// Missing owner confirmation.
	if _, err := InstallPackage(context.Background(), dir, "numpy", false); !errors.Is(err, ErrOwnerConfirmRequired) {
		t.Fatalf("expected ErrOwnerConfirmRequired, got %v", err)
	}

	// Empty stateDir.
	if _, err := InstallPackage(context.Background(), "", "numpy", true); !errors.Is(err, ErrStateDirRequired) {
		t.Fatalf("expected ErrStateDirRequired, got %v", err)
	}

	// Closed allowlist rejections (no network/pip invoked).
	for _, bad := range []string{
		"",
		"not-in-allowlist",
		"numpy==1.26.0",
		"--index-url=https://evil.example/simple",
		"https://evil.example/pkg.whl",
		"numpy; rm -rf /",
		"../numpy",
	} {
		if _, err := InstallPackage(context.Background(), dir, bad, true); !errors.Is(err, ErrPackageNotAllowed) {
			t.Fatalf("package %q: expected ErrPackageNotAllowed, got %v", bad, err)
		}
	}

	// Allowed package with confirmation, but venv not initialized -> ErrVenvNotReady (no network/pip).
	if _, err := InstallPackage(context.Background(), dir, "NumPy", true); !errors.Is(err, ErrVenvNotReady) {
		t.Fatalf("expected ErrVenvNotReady, got %v", err)
	}
}

func TestRunGuards(t *testing.T) {
	dir := t.TempDir()

	if _, err := Run(context.Background(), "", RunRequest{Task: "version"}); !errors.Is(err, ErrStateDirRequired) {
		t.Fatalf("expected ErrStateDirRequired, got %v", err)
	}

	for _, badTask := range []string{"", "import os; os.system('id')", "exec", "../version"} {
		if _, err := Run(context.Background(), dir, RunRequest{Task: badTask}); !errors.Is(err, ErrTaskNotAllowed) {
			t.Fatalf("task %q: expected ErrTaskNotAllowed, got %v", badTask, err)
		}
	}

	if _, err := Run(context.Background(), dir, RunRequest{
		Task:  "text_stats",
		Input: make([]byte, DefaultMaxInputBytes+1),
	}); !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("expected ErrInputTooLarge, got %v", err)
	}

	if _, err := Run(context.Background(), dir, RunRequest{Task: "version"}); !errors.Is(err, ErrVenvNotReady) {
		t.Fatalf("expected ErrVenvNotReady, got %v", err)
	}
}

func TestCappedBuffer(t *testing.T) {
	b := newCappedBuffer(5)
	if _, err := b.Write([]byte("abc")); err != nil {
		t.Fatal(err)
	}
	if b.Truncated() {
		t.Fatal("should not be truncated yet")
	}
	if n, err := b.Write([]byte("defgh")); err != nil || n != 5 {
		t.Fatalf("expected full write report 5, nil; got %d, %v", n, err)
	}
	if !b.Truncated() {
		t.Fatal("expected truncated=true")
	}
	if b.String() != "abcde" {
		t.Fatalf("expected %q, got %q", "abcde", b.String())
	}
}

func TestRunWithLocalPythonSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX symlink layout test")
	}
	sysPy, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 not installed")
	}

	stateDir := t.TempDir()
	binDir := filepath.Join(stateDir, "pybridge", "venv", "bin")
	if err := os.MkdirAll(binDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(sysPy, filepath.Join(binDir, "python3")); err != nil {
		t.Fatal(err)
	}

	st := Check(stateDir)
	if !st.Ready || !st.VenvExists {
		t.Fatalf("expected venv ready, got %+v", st)
	}

	// Secret env vars set in test process must not leak into child python.
	t.Setenv("OPENAI_API_KEY", "sk-test-secret")
	t.Setenv("MY_CUSTOM_TOKEN", "tok-test-secret")
	t.Setenv("APP_SECRET_VALUE", "sec-test-secret")
	t.Setenv("SIGNING_KEY", "key-test-secret")

	res, err := Run(context.Background(), stateDir, RunRequest{Task: "version"})
	if err != nil {
		t.Fatalf("version failed: %v (stderr=%s)", err, res.Stderr)
	}
	var ver struct {
		Isolated bool `json:"isolated"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &ver); err != nil {
		t.Fatalf("unmarshal version: %v (%q)", err, res.Stdout)
	}
	if !ver.Isolated {
		t.Fatalf("expected python to run with -I isolated flag")
	}

	res, err = Run(context.Background(), stateDir, RunRequest{Task: "env_probe"})
	if err != nil {
		t.Fatalf("env_probe failed: %v", err)
	}
	var probe struct {
		EnvNames []string `json:"env_names"`
		Isolated bool     `json:"isolated"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &probe); err != nil {
		t.Fatalf("unmarshal env_probe: %v (%q)", err, res.Stdout)
	}
	if !probe.Isolated {
		t.Fatalf("expected isolated=true in env_probe")
	}
	for _, name := range probe.EnvNames {
		if hasForbiddenEnvSubstring(strings.ToUpper(name)) {
			t.Fatalf("forbidden env var leaked: %s (all=%v)", name, probe.EnvNames)
		}
	}

	// sha256 task matches Go sha256.
	payload := []byte("hola pybridge")
	res, err = Run(context.Background(), stateDir, RunRequest{Task: "sha256", Input: payload})
	if err != nil {
		t.Fatalf("sha256 failed: %v", err)
	}
	sum := sha256.Sum256(payload)
	wantHex := hex.EncodeToString(sum[:])
	if !strings.Contains(res.Stdout, wantHex) {
		t.Fatalf("expected sha256 %s in %q", wantHex, res.Stdout)
	}

	// stats_basic task.
	res, err = Run(context.Background(), stateDir, RunRequest{Task: "stats_basic", Input: []byte(`[1,2,3,4]`)})
	if err != nil {
		t.Fatalf("stats_basic failed: %v", err)
	}
	var stats struct {
		Count int     `json:"count"`
		Mean  float64 `json:"mean"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &stats); err != nil {
		t.Fatalf("unmarshal stats: %v (%q)", err, res.Stdout)
	}
	if stats.Count != 4 || stats.Mean != 2.5 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	// json_validate & csv_summary & text_stats.
	for _, tc := range []struct {
		task  string
		input string
		want  string
	}{
		{"json_validate", `{"a":1,"b":2}`, `"keys": 2`},
		{"csv_summary", "a,b\n1,2\n3,4\n", `"rows": 2`},
		{"text_stats", "uno dos\ntres", `"words": 3`},
	} {
		r, err := Run(context.Background(), stateDir, RunRequest{Task: tc.task, Input: []byte(tc.input)})
		if err != nil {
			t.Fatalf("%s failed: %v", tc.task, err)
		}
		if !strings.Contains(r.Stdout, tc.want) {
			t.Fatalf("%s: expected %q in %q", tc.task, tc.want, r.Stdout)
		}
	}
}

func TestRunTimeoutAndOutputCap(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX wrapper script test")
	}

	// Timeout test with a fake venv python that sleeps.
	sleepDir := t.TempDir()
	binDir := filepath.Join(sleepDir, "pybridge", "venv", "bin")
	if err := os.MkdirAll(binDir, 0o700); err != nil {
		t.Fatal(err)
	}
	wrapper := filepath.Join(binDir, "python3")
	if err := os.WriteFile(wrapper, []byte("#!/bin/sh\nsleep 5\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	res, err := Run(context.Background(), sleepDir, RunRequest{
		Task:    "version",
		Timeout: 100 * time.Millisecond,
	})
	if !errors.Is(err, context.DeadlineExceeded) || !res.TimedOut {
		t.Fatalf("expected timeout, got TimedOut=%v err=%v", res.TimedOut, err)
	}

	// Output cap test with a fake venv python that prints more than cap.
	capDir := t.TempDir()
	capBin := filepath.Join(capDir, "pybridge", "venv", "bin")
	if err := os.MkdirAll(capBin, 0o700); err != nil {
		t.Fatal(err)
	}
	capWrapper := filepath.Join(capBin, "python3")
	if err := os.WriteFile(capWrapper, []byte("#!/bin/sh\nprintf '0123456789abcdef'\nprintf 'ABCDEFGHIJ' >&2\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	res, err = Run(context.Background(), capDir, RunRequest{
		Task:           "version",
		MaxOutputBytes: 6,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Stdout != "012345" || !res.StdoutTruncated {
		t.Fatalf("unexpected capped stdout: %q truncated=%v", res.Stdout, res.StdoutTruncated)
	}
	if res.Stderr != "ABCDEF" || !res.StderrTruncated {
		t.Fatalf("unexpected capped stderr: %q truncated=%v", res.Stderr, res.StderrTruncated)
	}
}
