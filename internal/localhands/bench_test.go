package localhands

import "testing"

func BenchmarkResolve(b *testing.B) {
	h := &Hands{Roots: []string{b.TempDir()}, Home: b.TempDir()}
	h.Home = h.Roots[0]
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = h.Resolve("notas/resumen.md")
	}
}
