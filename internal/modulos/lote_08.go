package modulos

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/nuevas/labores"
	"github.com/iglm/chase/internal/nuevas/linderos"
	"github.com/iglm/chase/internal/nuevas/lluvia"
	"github.com/iglm/chase/internal/nuevas/manuscrito"
	"github.com/iglm/chase/internal/nuevas/muestreo"
	"github.com/iglm/chase/internal/nuevas/poscosecha"
	"github.com/iglm/chase/internal/nuevas/xref"
	"github.com/iglm/chase/internal/ocr"
	"github.com/iglm/chase/internal/optimizacion"
)

const helpLote08 = "\n- chase modulos labores-evaluar <labor> <YYYY-MM-DD> <lluviaMm> <prob0a1> <vientoKmh> <tempMaxC>\n" +
	"- chase modulos linderos-distancia <lat1> <lon1> <lat2> <lon2>\n" +
	"- chase modulos lluvia-deficit <acumuladoMm> <normalMm> <rachaSecaDias>\n" +
	"- chase modulos manuscrito-auditar <archivo>\n" +
	"- chase modulos muestreo-proporcion <p> <errorAbs> <confianza> <poblacion>\n" +
	"- chase modulos poscosecha-secado <masaKg> <humedadInicialPct> <humedadObjetivoPct>\n" +
	"- chase modulos xref-auditar <archivo>\n" +
	"- chase modulos ocr-estado\n" +
	"- chase modulos optimizacion-anomalias <v1> <v2> ..."

func runLote08(cmd string, rest []string) (string, bool, error) {
	switch cmd {
	case "labores-evaluar":
		const usage = "uso: chase modulos labores-evaluar <labor> <YYYY-MM-DD> <lluviaMm> <prob0a1> <vientoKmh> <tempMaxC>"
		if len(rest) != 6 {
			return "", true, fmt.Errorf("%s", usage)
		}
		fecha, err := time.Parse("2006-01-02", rest[1])
		if err != nil {
			return "", true, fmt.Errorf("fecha inválida: %w", err)
		}
		nums, err := parseFloats(rest[2:], 4, usage)
		if err != nil {
			return "", true, err
		}
		ev, err := labores.Evaluar(labores.Labor(strings.ToLower(rest[0])), labores.Dia{
			Fecha:      fecha,
			LluviaMm:   nums[0],
			ProbLluvia: nums[1],
			VientoKmh:  nums[2],
			TempMaxC:   nums[3],
		}, true)
		if err != nil {
			return "", true, err
		}
		apto := "no"
		if ev.Apto {
			apto = "sí"
		}
		out := fmt.Sprintf("puntaje %.1f/100 | apto: %s | luna: %s", ev.Puntaje, apto, ev.Luna.Nombre)
		if len(ev.Motivos) > 0 {
			out += " | motivos: " + strings.Join(ev.Motivos, "; ")
		}
		return out, true, nil

	case "linderos-distancia":
		nums, err := parseFloats(rest, 4, "uso: chase modulos linderos-distancia <lat1> <lon1> <lat2> <lon2>")
		if err != nil {
			return "", true, err
		}
		a := linderos.Punto{Lat: nums[0], Lon: nums[1]}
		b := linderos.Punto{Lat: nums[2], Lon: nums[3]}
		dist := linderos.DistanciaM(a, b)
		rumbo := linderos.RumboGrados(a, b)
		return fmt.Sprintf("%.2f m | rumbo %.1f°", dist, rumbo), true, nil

	case "lluvia-deficit":
		const usage = "uso: chase modulos lluvia-deficit <acumuladoMm> <normalMm> <rachaSecaDias>"
		if len(rest) != 3 {
			return "", true, fmt.Errorf("%s", usage)
		}
		nums, err := parseFloats(rest[:2], 2, usage)
		if err != nil {
			return "", true, err
		}
		racha, err := strconv.Atoi(rest[2])
		if err != nil {
			return "", true, fmt.Errorf("racha seca inválida: %w", err)
		}
		def, err := lluvia.DeficitPct(nums[0], nums[1])
		if err != nil {
			return "", true, err
		}
		cls := lluvia.ClasificarSequia(def, racha)
		return fmt.Sprintf("%.1f%% (%s)", def, cls), true, nil

	case "manuscrito-auditar":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos manuscrito-auditar <archivo>")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		hs := manuscrito.Analizar(string(b))
		if len(hs) == 0 {
			return "sin hallazgos", true, nil
		}
		var out strings.Builder
		for _, h := range hs {
			fmt.Fprintf(&out, "- L%d [%s] %s\n", h.Linea, h.Tipo, h.Detalle)
		}
		return strings.TrimSpace(out.String()), true, nil

	case "muestreo-proporcion":
		const usage = "uso: chase modulos muestreo-proporcion <p> <errorAbs> <confianza> <poblacion>"
		if len(rest) != 4 {
			return "", true, fmt.Errorf("%s", usage)
		}
		nums, err := parseFloats(rest[:3], 3, usage)
		if err != nil {
			return "", true, err
		}
		pob, err := strconv.Atoi(rest[3])
		if err != nil {
			return "", true, fmt.Errorf("población inválida: %w", err)
		}
		n, err := muestreo.TamanoProporcion(nums[0], nums[1], nums[2], pob)
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("%d muestras", n), true, nil

	case "poscosecha-secado":
		nums, err := parseFloats(rest, 3, "uso: chase modulos poscosecha-secado <masaKg> <humedadInicialPct> <humedadObjetivoPct>")
		if err != nil {
			return "", true, err
		}
		masa, err := poscosecha.MasaFinalSecado(nums[0], nums[1], nums[2])
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("%.2f kg", masa), true, nil

	case "xref-auditar":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos xref-auditar <archivo>")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		hs := xref.Analizar(string(b))
		if len(hs) == 0 {
			return "sin hallazgos", true, nil
		}
		var out strings.Builder
		for _, h := range hs {
			fmt.Fprintf(&out, "- [%s] %s\n", h.Tipo, h.Detalle)
		}
		return strings.TrimSpace(out.String()), true, nil

	case "ocr-estado":
		if len(rest) != 0 {
			return "", true, fmt.Errorf("uso: chase modulos ocr-estado")
		}
		return ocr.Preflight(ocr.SinMotor{}).Declaracion(), true, nil

	case "optimizacion-anomalias":
		if len(rest) == 0 {
			return "", true, fmt.Errorf("uso: chase modulos optimizacion-anomalias <v1> <v2> [vN]")
		}
		vals := make([]float64, len(rest))
		for i, s := range rest {
			v, err := strconv.ParseFloat(s, 64)
			if err != nil {
				return "", true, fmt.Errorf("valor inválido %q: %w", s, err)
			}
			vals[i] = v
		}
		res, err := optimizacion.DetectAnomalies(vals, 0)
		if err != nil {
			return "", true, err
		}
		if len(res.Indices) == 0 {
			return fmt.Sprintf("0 anomalías (mediana %.2f, MAD %.2f)", res.Median, res.MAD), true, nil
		}
		var partes []string
		for _, idx := range res.Indices {
			partes = append(partes, fmt.Sprintf("#%d=%.2f(z=%.2f)", idx, vals[idx], res.Scores[idx]))
		}
		return fmt.Sprintf("%d anomalías (mediana %.2f, MAD %.2f): %s", len(res.Indices), res.Median, res.MAD, strings.Join(partes, ", ")), true, nil

	default:
		return "", false, nil
	}
}
