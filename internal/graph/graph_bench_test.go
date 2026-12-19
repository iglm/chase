package graph

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkBuildMuchasNotas(b *testing.B) {
	dir := b.TempDir()
	body := strings.Repeat("La finca enlaza [[nota-001]] y #cafe con registro de poda y abono. ", 80)
	for i := 0; i < 400; i++ {
		name := filepath.Join(dir, fmt.Sprintf("nota-%03d.md", i))
		if err := os.WriteFile(name, []byte(fmt.Sprintf("# Nota %d\n\n%s\n", i, body)), 0o644); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g, err := Build(dir)
		if err != nil || len(g.Nodes) == 0 {
			b.Fatalf("nodes=%d err=%v", len(g.Nodes), err)
		}
	}
}
