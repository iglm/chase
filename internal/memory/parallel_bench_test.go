package memory

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkLoadMuchasNotas(b *testing.B) {
	dir := b.TempDir()
	para := strings.Repeat("El café de la finca necesita poda, abono orgánico y registro de jornales cada semana. ", 40)
	for i := 0; i < 400; i++ {
		body := fmt.Sprintf("# Nota %d\n\n%s\n\n%s\n", i, para, para)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("nota-%03d.md", i)), []byte(body), 0o644); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s, err := Load(dir)
		if err != nil || len(s.current().docs) == 0 {
			b.Fatalf("docs=%d err=%v", len(s.current().docs), err)
		}
	}
}

func BenchmarkSearchConcurrente(b *testing.B) {
	dir := b.TempDir()
	para := strings.Repeat("El café de la finca necesita poda, abono orgánico, broca y registro de jornales cada semana. ", 40)
	for i := 0; i < 400; i++ {
		body := fmt.Sprintf("# Nota %d\n\n%s\n\n%s\n", i, para, para)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("nota-%03d.md", i)), []byte(body), 0o644); err != nil {
			b.Fatal(err)
		}
	}
	s, err := Load(dir)
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			if got := s.Search("broca café poda", 4000); len(got) == 0 {
				b.Fatal("sin resultados")
			}
		}
	})
}
