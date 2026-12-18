package termuxexpert

import (
	"fmt"
	"strings"
)

// Measurement is the before/after scorecard. Zero = not measured.
type Measurement struct {
	FreeGB        float64
	WhatsAppOpenS float64
	BankOpenS     float64
	CameraOpenS   float64
	ReloadsPerDay int
	ScreenHours   float64
	TempC         float64
	TokensPerTask int
}

// Verdict compares before/after; without measured improvement the
// change is reverted. It never declares victory on vibes.
func Verdict(before, after Measurement) (bool, string) {
	score, compared := 0, 0
	cmp := func(better bool, ok bool) {
		if ok {
			compared++
			if better {
				score++
			}
		}
	}
	cmp(after.FreeGB > before.FreeGB, before.FreeGB > 0 && after.FreeGB > 0)
	cmp(after.WhatsAppOpenS < before.WhatsAppOpenS, before.WhatsAppOpenS > 0 && after.WhatsAppOpenS > 0)
	cmp(after.BankOpenS < before.BankOpenS, before.BankOpenS > 0 && after.BankOpenS > 0)
	cmp(after.CameraOpenS < before.CameraOpenS, before.CameraOpenS > 0 && after.CameraOpenS > 0)
	cmp(after.ReloadsPerDay < before.ReloadsPerDay, before.ReloadsPerDay > 0)
	cmp(after.ScreenHours > before.ScreenHours, before.ScreenHours > 0 && after.ScreenHours > 0)
	cmp(after.TempC < before.TempC, before.TempC > 0 && after.TempC > 0)
	if compared == 0 {
		return false, "sin medición antes/después no hay veredicto: medir primero, opinar después"
	}
	if score*2 > compared {
		return true, fmt.Sprintf("mejora medida en %d de %d indicadores: se conserva", score, compared)
	}
	return false, fmt.Sprintf("mejora solo en %d de %d indicadores: se revierte a como estaba", score, compared)
}

// ABPlan is the reversible A/B test for virtual RAM and 90 Hz:
// never a blind recipe, always per-device with a way back.
func ABPlan(brand string) []string {
	a := AdapterFor(brand)
	return []string{
		"foto del antes: anota RAM virtual actual y Hz actuales (" + a.Brand + ")",
		"prueba A (un día): RAM virtual +2 GB o apagada, pantalla fija 90 Hz si el equipo la ofrece",
		"mide apertura de WhatsApp/banco/cámara, recargas y horas de pantalla igual que en la foto del antes",
		"si no mejora medido, reversa exacta a los valores anotados; si mejora, se queda y se anota en la skill del modelo",
		"nunca +6 GB de RAM virtual por receta ciega: en almacenamiento casi lleno empeora el equipo",
	}
}

var redList = []string{
	"whatsapp", "banco", "bank", "telefono", "phone", "mensajes", "messages",
	"reloj", "clock", "webview", "launcher", "teclado", "keyboard",
	"google play services", "servicios de google", "systemui", "knox",
	"autenticador", "authenticator", "2fa",
}

// IsRed reports whether an app is untouchable for debloat.
func IsRed(app string) bool {
	low := strings.ToLower(app)
	for _, r := range redList {
		if strings.Contains(low, r) {
			return true
		}
	}
	return false
}

// DebloatBatches splits green-list apps into batches of 5, one day
// apart, refusing red apps outright.
func DebloatBatches(apps []string) ([][]string, []string) {
	var green, refused []string
	for _, app := range apps {
		if IsRed(app) {
			refused = append(refused, app+" (lista roja, intocable)")
		} else {
			green = append(green, app)
		}
	}
	var batches [][]string
	for i := 0; i < len(green); i += 5 {
		end := i + 5
		if end > len(green) {
			end = len(green)
		}
		batches = append(batches, green[i:end])
	}
	return batches, refused
}
