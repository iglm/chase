package modulos

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/iglm/chase/internal/androidaudit"
	"github.com/iglm/chase/internal/autonomia/cultivo"
	"github.com/iglm/chase/internal/autonomia/glmm"
	"github.com/iglm/chase/internal/autonomia/onnxpuerta"
	"github.com/iglm/chase/internal/campovivo/gemelo"
	"github.com/iglm/chase/internal/campovivo/gobernados"
	"github.com/iglm/chase/internal/campovivo/mqtt"
	"github.com/iglm/chase/internal/campovivo/tablero"
	"github.com/iglm/chase/internal/campovivo/trazabilidad"
	"github.com/iglm/chase/internal/campovivo/vision"
)

const helpLote01 = "\n- chase modulos android-audit <directorio>\n" +
	"- chase modulos cultivo-sim <dias> <tmin> <tmax> <lluviaMm> <riegoMm>\n" +
	"- chase modulos glmm-fit <poisson|binomial> <archivo.json>\n" +
	"- chase modulos onnx-check <archivo.onnx> [sha256]\n" +
	"- chase modulos finca-gemelo <archivo.json> <loteID>\n" +
	"- chase modulos correo-triaje <contiene:etiqueta> <de> <asunto>\n" +
	"- chase modulos mqtt-len <entero>\n" +
	"- chase modulos tablero-html <titulo> <etiqueta=valor> [...]\n" +
	"- chase modulos traza-nueva <loteID> <finca> <detalle> <kg>\n" +
	"- chase modulos vision-hsv <r> <g> <b>"

func runLote01(cmd string, rest []string) (string, bool, error) {
	switch cmd {
	case "android-audit":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos android-audit <directorio>")
		}
		inf, err := androidaudit.Auditar(rest[0], time.Now())
		if err != nil {
			return "", true, err
		}
		return inf.Resumen(), true, nil

	case "cultivo-sim":
		if len(rest) != 5 {
			return "", true, fmt.Errorf("uso: chase modulos cultivo-sim <dias> <tmin> <tmax> <lluviaMm> <riegoMm>")
		}
		dias, err := strconv.Atoi(rest[0])
		if err != nil || dias < 1 || dias > 730 {
			return "", true, fmt.Errorf("dias inválido %q (rango 1..730)", rest[0])
		}
		nums, err := parseFloats(rest[1:], 4, "uso: chase modulos cultivo-sim <dias> <tmin> <tmax> <lluviaMm> <riegoMm>")
		if err != nil {
			return "", true, err
		}
		clima := make([]cultivo.DiaClima, dias)
		for i := range clima {
			clima[i] = cultivo.DiaClima{
				Tmin:      nums[0],
				Tmax:      nums[1],
				LluviaMM:  nums[2],
				Radiacion: 18,
				ET0:       4,
			}
		}
		p := cultivo.Parametros{
			TempBase:         10,
			TempOptima:       30,
			GDDFloracion:     600,
			GDDMadurez:       1200,
			LAIMax:           4,
			CoefExtincion:    0.6,
			RUE:              1.8,
			IndiceCosecha:    0.45,
			CapacidadCampoMM: 120,
			FraccionEstres:   0.4,
			Procedencia:      "demo-cli-no-calibrado",
			Calibrado:        false,
		}
		esc := cultivo.Escenario{
			Nombre:          "cli",
			RiegoMM:         []float64{nums[3]},
			FactorNitrogeno: 1,
			FactorSombra:    1,
			AguaInicialMM:   60,
		}
		res, err := cultivo.Simular(p, clima, esc)
		if err != nil {
			return "", true, err
		}
		out := fmt.Sprintf("Rendimiento: %.1f kg/ha | Biomasa: %.1f kg/ha | Ciclo: %d días | Floreció: %t | Estrés: %d días | Agua final: %.1f mm",
			res.RendimientoKgHa, res.BiomasaKgHa, res.DiasCiclo, res.Florecio, res.DiasEstresHidrico, res.AguaFinalMM)
		if len(res.Advertencias) > 0 {
			out += "\nAdvertencia: " + strings.Join(res.Advertencias, "; ")
		}
		return out, true, nil

	case "glmm-fit":
		if len(rest) != 2 {
			return "", true, fmt.Errorf("uso: chase modulos glmm-fit <poisson|binomial> <archivo.json>")
		}
		var fam glmm.Familia
		switch strings.ToLower(rest[0]) {
		case "poisson":
			fam = glmm.Poisson
		case "binomial":
			fam = glmm.Binomial
		default:
			return "", true, fmt.Errorf("familia inválida %q (usa poisson o binomial)", rest[0])
		}
		b, err := os.ReadFile(rest[1])
		if err != nil {
			return "", true, err
		}
		var datos glmm.Datos
		if err := json.Unmarshal(b, &datos); err != nil {
			return "", true, fmt.Errorf("json inválido: %w", err)
		}
		res, err := glmm.Ajustar(datos, glmm.Opciones{Familia: fam})
		if err != nil {
			return "", true, err
		}
		return fmt.Sprintf("Beta: %v | EE: %v | Sigma: %.4f | AIC: %.2f | Convergió: %t | Iter: %d",
			res.Beta, res.ErrorEstandar, res.Sigma, res.AIC, res.Convergio, res.Iteraciones), true, nil

	case "onnx-check":
		if len(rest) < 1 || len(rest) > 2 {
			return "", true, fmt.Errorf("uso: chase modulos onnx-check <archivo.onnx> [sha256]")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		man := onnxpuerta.Manifiesto{}
		if len(rest) == 2 {
			man.SHA256 = strings.ToLower(strings.TrimSpace(rest[1]))
		}
		inf := onnxpuerta.Verificar(b, man)
		out := fmt.Sprintf("Aprobado: %t | SHA256: %s | Nodos: %d | Ops: %s",
			inf.Aprobado, inf.SHA256, inf.Nodos, strings.Join(inf.Ops, ","))
		if len(inf.Motivos) > 0 {
			out += "\nMotivos: " + strings.Join(inf.Motivos, "; ")
		}
		return out, true, nil

	case "finca-gemelo":
		if len(rest) != 2 {
			return "", true, fmt.Errorf("uso: chase modulos finca-gemelo <archivo.json> <loteID>")
		}
		b, err := os.ReadFile(rest[0])
		if err != nil {
			return "", true, err
		}
		f, err := gemelo.DesdeJSON(b)
		if err != nil {
			return "", true, err
		}
		r, err := f.ResumenLote(rest[1], time.Time{}, time.Time{})
		if err != nil {
			return "", true, err
		}
		costoKg := "sin cosecha"
		if !math.IsNaN(r.CostoPorKgCOP) {
			costoKg = fmt.Sprintf("%.2f COP/kg", r.CostoPorKgCOP)
		}
		return fmt.Sprintf("Lote: %s (%.2f ha) | Labores: %d | Cosecha: %.1f kg (%.1f kg/ha) | Lluvia: %.1f mm | Costos: %.0f | Ingresos: %.0f | Margen: %.0f | Costo/kg: %s",
			r.LoteID, r.AreaHa, r.Labores, r.CosechaKg, r.RendimientoKgHa, r.LluviaMm, r.CostosCOP, r.IngresosCOP, r.MargenCOP, costoKg), true, nil

	case "correo-triaje":
		if len(rest) < 3 {
			return "", true, fmt.Errorf("uso: chase modulos correo-triaje <contiene:etiqueta> <de> <asunto>")
		}
		contiene, etiqueta, ok := strings.Cut(rest[0], ":")
		if !ok || strings.TrimSpace(contiene) == "" || strings.TrimSpace(etiqueta) == "" {
			return "", true, fmt.Errorf("regla inválida %q (usa contiene:etiqueta)", rest[0])
		}
		asunto := strings.Join(rest[2:], " ")
		res := gobernados.Triaje(
			[]gobernados.Correo{{ID: "cli-1", De: rest[1], Asunto: asunto}},
			[]gobernados.ReglaTriaje{{Contiene: contiene, Etiqueta: etiqueta}},
		)
		if len(res[0].Etiquetas) == 0 {
			return "etiquetas: (ninguna)", true, nil
		}
		return "etiquetas: " + strings.Join(res[0].Etiquetas, ", "), true, nil

	case "mqtt-len":
		if len(rest) != 1 {
			return "", true, fmt.Errorf("uso: chase modulos mqtt-len <entero>")
		}
		n, err := strconv.Atoi(rest[0])
		if err != nil {
			return "", true, fmt.Errorf("entero inválido %q", rest[0])
		}
		b, err := mqtt.CodificarLongitudRestante(n)
		if err != nil {
			return "", true, err
		}
		return hex.EncodeToString(b), true, nil

	case "tablero-html":
		if len(rest) < 2 {
			return "", true, fmt.Errorf("uso: chase modulos tablero-html <titulo> <etiqueta=valor> [...]")
		}
		titulo := rest[0]
		puntos := make([]tablero.Punto, 0, len(rest)-1)
		for _, tok := range rest[1:] {
			k, vStr, ok := strings.Cut(tok, "=")
			if !ok || k == "" {
				return "", true, fmt.Errorf("par inválido %q (usa etiqueta=valor)", tok)
			}
			v, err := strconv.ParseFloat(vStr, 64)
			if err != nil {
				return "", true, fmt.Errorf("valor inválido en %q: %w", tok, err)
			}
			puntos = append(puntos, tablero.Punto{Etiqueta: k, Valor: v})
		}
		svg, err := tablero.BarrasSVG(puntos, 640)
		if err != nil {
			return "", true, err
		}
		page, err := tablero.Pagina(titulo, svg)
		if err != nil {
			return "", true, err
		}
		return page, true, nil

	case "traza-nueva":
		if len(rest) != 4 {
			return "", true, fmt.Errorf("uso: chase modulos traza-nueva <loteID> <finca> <detalle> <kg>")
		}
		kg, err := strconv.ParseFloat(rest[3], 64)
		if err != nil {
			return "", true, fmt.Errorf("kg inválido %q", rest[3])
		}
		c, err := trazabilidad.Nueva(rest[0], rest[1])
		if err != nil {
			return "", true, err
		}
		if err := c.Agregar(trazabilidad.Eslabon{
			Etapa:   trazabilidad.Cosecha,
			Fecha:   time.Now().UTC(),
			Detalle: rest[2],
			Kg:      kg,
		}); err != nil {
			return "", true, err
		}
		qr, err := c.PayloadQR()
		if err != nil {
			return "", true, err
		}
		return qr, true, nil

	case "vision-hsv":
		if len(rest) != 3 {
			return "", true, fmt.Errorf("uso: chase modulos vision-hsv <r> <g> <b>")
		}
		var rgb [3]uint8
		for i := 0; i < 3; i++ {
			v, err := strconv.Atoi(rest[i])
			if err != nil || v < 0 || v > 255 {
				return "", true, fmt.Errorf("canal RGB inválido %q (0..255)", rest[i])
			}
			rgb[i] = uint8(v)
		}
		col := color.RGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}
		h, s, v := vision.HSV(col)
		clase := "fondo"
		switch vision.ReglaDefecto().Clasificar(col) {
		case vision.Sano:
			clase = "sano"
		case vision.Lesion:
			clase = "lesion"
		}
		return fmt.Sprintf("H=%.1f S=%.3f V=%.3f clase=%s", h, s, v, clase), true, nil

	default:
		return "", false, nil
	}
}
