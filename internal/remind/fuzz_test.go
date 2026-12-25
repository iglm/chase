package remind

import (
	"testing"
	"time"
)

func FuzzRemindParser(f *testing.F) {
	f.Add("recuérdame mañana a las 7 pagar agua")
	f.Add("en 15 minutos revisar café")
	f.Add("cada lunes a las 8:30 respaldo")
	f.Add("")
	now := time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)
	f.Fuzz(func(t *testing.T, text string) {
		if len(text) > 4096 {
			return
		}
		_, _, _ = Parse(text, now, time.UTC)
	})
}
