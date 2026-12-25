package repomap

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildAndRenderGoAndPython(t *testing.T) {
	dir := t.TempDir()
	goSrc := "package demo\n\ntype Engine struct{}\n\nfunc (e *Engine) Run() {}\nfunc Helper() {}\n"
	pySrc := "class Worker:\n    pass\n\ndef compute(x):\n    return x\n"
	if err := os.WriteFile(filepath.Join(dir, "engine.go"), []byte(goSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "worker.py"), []byte(pySrc), 0o600); err != nil {
		t.Fatal(err)
	}
	sums, err := Build(dir, Options{MaxTokens: 200})
	if err != nil {
		t.Fatal(err)
	}
	if len(sums) != 2 {
		t.Fatalf("got %d summaries, want 2", len(sums))
	}
	rendered := Render(sums, 200)
	for _, want := range []string{"engine.go", "type Engine", "func *Engine.Run", "worker.py", "Worker", "compute"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered map missing %q:\n%s", want, rendered)
		}
	}
}

func TestBuildExtractsCCPP(t *testing.T) {
	dir := t.TempDir()
	cSrc := "struct Node {\n    int val;\n};\n\nstatic int compute_sum(int a, int b) {\n    return a + b;\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "node.c"), []byte(cSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	sums, err := Build(dir, Options{MaxTokens: 200})
	if err != nil {
		t.Fatal(err)
	}
	rendered := Render(sums, 200)
	if !strings.Contains(rendered, "Node") || !strings.Contains(rendered, "compute_sum") {
		t.Fatalf("C symbols missing in rendered map:\n%s", rendered)
	}
}
