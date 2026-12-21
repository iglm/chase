package tools

// Oleada 7 — campo vivo y percepción general (0.31): gemelo de
// lotes/unidades, SIG offline (GeoJSON, teselas, PMTiles), visitas
// y rutas, mercado con datos dados (nunca inventa precios),
// trazabilidad con hash encadenado y QR, visión clásica por regla
// de color declarada, correo/calendario/contactos gobernados,
// Termux:API por allowlist, MQTT nativo, etiquetas QR/ESC-POS/IPP
// y tablero HTML autocontenido. Condicionales (Whisper, Piper,
// Tesseract, ONNX, spaCy, Opus, CDP, WhatsApp, Modbus) solo puerta:
// sin activo firmado verificado el motor está fuera y se declara.
// Despacho «campovivo: …» y herramienta_campovivo, 0 tokens.

import (
	"fmt"
	"strings"
	"time"

	"github.com/iglm/chase/internal/campovivo/condicionales"
	"github.com/iglm/chase/internal/campovivo/etiquetas"
	"github.com/iglm/chase/internal/campovivo/mercado"
	"github.com/iglm/chase/internal/campovivo/sigoffline"
	"github.com/iglm/chase/internal/campovivo/visitas"
)

// Oleada7Catalog declara la familia campo vivo para catálogo y ayuda.
func Oleada7Catalog() []Tool {
	return []Tool{{
		Name:        "oleada-campovivo",
		Aliases:     []string{"oleada-campovivo", "campovivo"},
		Description: "Campo vivo y percepción general (oleada 7): gemelo digital de lotes/unidades con margen y costo/kg, SIG offline (GeoJSON, área, punto-en-polígono, teselas XYZ/quadkey, PMTiles), visitas con acuerdos vencidos y ruta vecino-más-cercano, mercado solo con datos dados con fecha y fuente (ingreso neto, bolsa+ diferencial+TRM a COP/kg, equilibrio; no inventa precios), trazabilidad lote→venta con hash encadenado y QR, visión clásica (severidad %, cobertura, Otsu), gobernados correo/calendario/contactos con aprobación, Termux:API allowlist, MQTT 3.1.1 nativo, etiquetas QR propio/ESC-POS/IPP y tablero HTML sin recursos externos. Condicionales Whisper/Piper/Tesseract/ONNX/spaCy/Opus/CDP/WhatsApp/Modbus solo puerta firmada. Despacho «campovivo: …» o herramienta del modelo, 0 tokens.",
		Examples: []string{
			"campovivo: mercado neto kg 100 precio 10000 transporte 200 comision 2",
			"campovivo: qr: CHASE1|lote-1",
			"campovivo: quadkey lon -75.5 lat 4.8 zoom 12",
		},
	}}
}

func tryOleada7(payload, folded string) (string, bool) {
	if !strings.HasPrefix(folded, "campovivo:") {
		return "", false
	}
	rest := strings.TrimSpace(payload[len("campovivo:"):])
	low := fold(rest)
	nums := cienciaNumeros(rest)
	switch {
	case strings.Contains(low, "mercado") && strings.Contains(low, "bolsa"):
		if len(nums) < 3 {
			return "campovivo: mercado bolsa así: «campovivo: mercado bolsa 250 diferencial 30 trm 4100» (datos dados hoy; no consulto precios)", true
		}
		hoy := time.Now()
		v, err := mercado.PrecioBolsaCOPkg(
			mercado.Dato{Valor: nums[0], Fecha: hoy, Fuente: "dado por el usuario"},
			nums[1],
			mercado.Dato{Valor: nums[2], Fecha: hoy, Fuente: "dado por el usuario"})
		if err != nil {
			return "campovivo: mercado: " + err.Error(), true
		}
		return fmt.Sprintf("Bolsa+ diferencial+TRM dados (0 tokens): %g COP/kg. Aritmética con tus datos, no cotización propia.", v), true
	case strings.Contains(low, "mercado"):
		if len(nums) < 2 {
			return "campovivo: mercado neto así: «campovivo: mercado neto kg 100 precio 10000 transporte 200 comision 2»", true
		}
		o := mercado.Oferta{Comprador: "oferta dada", PrecioKgCOP: mercado.Dato{Valor: nums[1], Fecha: time.Now(), Fuente: "dado por el usuario"}}
		if len(nums) > 2 {
			o.TransporteKg = nums[2]
		}
		if len(nums) > 3 {
			o.ComisionPct = nums[3]
		}
		r, err := mercado.IngresoNeto(nums[0], o)
		if err != nil {
			return "campovivo: mercado: " + err.Error(), true
		}
		return fmt.Sprintf("Ingreso neto con datos dados (0 tokens): %g COP/kg neto, %g COP por %g kg.", r.NetoKgCOP, r.IngresoNetoCOP, r.Kg), true
	case strings.HasPrefix(low, "qr"):
		txt := trasDosPuntos(rest)
		qr, err := etiquetas.QRTexto(txt)
		if err != nil {
			return "campovivo: qr: " + err.Error(), true
		}
		return "QR propio EC-M (0 tokens):\n" + qr, true
	case strings.Contains(low, "quadkey") || strings.Contains(low, "tesela"):
		if len(nums) < 3 {
			return "campovivo: quadkey así: «campovivo: quadkey lon -75.5 lat 4.8 zoom 12»", true
		}
		x, y := sigoffline.TeselaDeLonLat(nums[0], nums[1], int(nums[2]))
		return fmt.Sprintf("Tesela XYZ (0 tokens): x=%d y=%d z=%d, quadkey %s (para precargar SIG offline).", x, y, int(nums[2]), sigoffline.Quadkey(x, y, int(nums[2]))), true
	case strings.Contains(low, "distancia"):
		if len(nums) < 4 {
			return "campovivo: distancia así: «campovivo: distancia lat1 lon1 lat2 lon2»", true
		}
		return fmt.Sprintf("Distancia haversine (0 tokens): %g km.", visitas.DistanciaKm(nums[0], nums[1], nums[2], nums[3])), true
	case strings.Contains(low, "condicional") || strings.Contains(low, "motores"):
		var nombres []string
		for _, c := range condicionales.Declaradas() {
			nombres = append(nombres, string(c.Capacidad))
		}
		return fmt.Sprintf("Condicionales oleada 7 (0 tokens): %s. Solo puerta: sin manifiesto firmado ed25519 + hash del activo + runner declarado, el motor está fuera y no se finge la capacidad.", strings.Join(nombres, ", ")), true
	}
	return "campovivo: mercado neto/bolsa, qr, quadkey, distancia o condicionales, con datos. Ejemplo: «campovivo: mercado neto kg 100 precio 10000 transporte 200 comision 2».", true
}
