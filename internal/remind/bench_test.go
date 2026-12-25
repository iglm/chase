package remind

import (
	"testing"
	"time"
)

func BenchmarkParse(b *testing.B) {
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _ = Parse("recuérdame mañana a las 7 pagar agua", now, time.UTC)
	}
}
