package tools

// Oleada 9 — autonomía avanzada con compuertas, general todo
// dominio (0.31): auto-mejora gobernada de skills (cuarentena,
// compuerta con regresión, aprobación humana, reversión), GLMM
// Poisson/binomial cero-inflado, ARIMA/SARIMA acotado con selección
// AICc, overlay GIS de áreas exactas, simulación de escenarios con
// incertidumbre y procedencia obligatoria, puerta ONNX de modelo
// pequeño firmado y contratos de actuación (dron, sandbox, modelo
// local, riego) solo compuertas y simulación: EjecutarReal siempre
// devuelve error, la actuación real es imposible por construcción.
// Despacho «autonomia: …» y herramienta_autonomia, 0 tokens.

import (
	"fmt"
	"strings"

	"github.com/iglm/chase/internal/autonomia/arima"
	"github.com/iglm/chase/internal/autonomia/contratos"
	"github.com/iglm/chase/internal/autonomia/overlay"
)

// Oleada9Catalog declara la familia autonomía para catálogo y ayuda.
func Oleada9Catalog() []Tool {
	return []Tool{{
		Name:        "oleada-autonomia",
		Aliases:     []string{"oleada-autonomia", "autonomia"},
		Description: "Autonomía con compuertas todo dominio (oleada 9): auto-mejora gobernada de skills con cuarentena, compuerta de regresión y aprobación humana (nadie se aprueba solo), GLMM Poisson/binomial cero-inflado con intercepto aleatorio, ARIMA/SARIMA acotado con selección AICc y pronóstico con intervalos, overlay GIS de áreas exactas intersección/unión/diferencia, simulación de escenarios con Monte Carlo P10/P50/P90 y procedencia de parámetros obligatoria, puerta ONNX (hash firmado, lista blanca de ops, sin datos externos) y contratos dron/sandbox/modelo local/riego solo interlocks, simulación y parada manual: la actuación real es imposible por construcción. Despacho «autonomia: …» o herramienta del modelo, 0 tokens.",
		Examples: []string{
			"autonomia: arima: 10 11 12 11 13 14 13 15 16 15 17 18",
			"autonomia: overlay interseccion: 0,0 10,0 10,10 0,10 | 5,5 15,5 15,15 5,15",
			"autonomia: contratos",
		},
	}}
}

func tryOleada9(payload, folded string) (string, bool) {
	if !strings.HasPrefix(folded, "autonomia:") {
		return "", false
	}
	rest := strings.TrimSpace(payload[len("autonomia:"):])
	low := fold(rest)
	nums := cienciaNumeros(rest)
	switch {
	case strings.HasPrefix(low, "arima"):
		if len(nums) < 20 {
			return "autonomia: arima así: «autonomia: arima: <serie de 20+ valores>» (ventas, demanda, temperatura, precio…)", true
		}
		m, err := arima.Seleccionar(nums, 1, 0, 1, 2, 0)
		if err != nil {
			m, err = arima.Ajustar(nums, arima.Orden{P: 1, D: 1, Periodo: 1})
			if err != nil {
				return "autonomia: arima: " + err.Error(), true
			}
		}
		p, err := m.Pronosticar(3)
		if err != nil {
			return "autonomia: arima: " + err.Error(), true
		}
		return fmt.Sprintf("ARIMA %+v por AICc (0 tokens): pronóstico 3 pasos %v, IC95 último [%g, %g]. CSS acotado, no Kalman exacto.", m.Orden, p.Media, p.Inf95[len(p.Inf95)-1], p.Sup95[len(p.Sup95)-1]), true
	case strings.HasPrefix(low, "overlay"):
		return oleada9Overlay(rest, low)
	case strings.Contains(low, "contrato") || strings.Contains(low, "actuacion") || strings.Contains(low, "dron") || strings.Contains(low, "riego"):
		c, err := contratos.NuevoContrato(contratos.Plan{ID: "ejemplo", Dominio: contratos.DronSensores, Descripcion: "plan de ejemplo", Pasos: []string{"simular"}, DuracionMaxSeg: 60, AlturaMaxM: 50, PropuestoPor: "usuario"}, contratos.PoliticaDron())
		if err != nil {
			return "autonomia: contratos: " + err.Error(), true
		}
		errReal := c.EjecutarReal()
		return fmt.Sprintf("Contratos de actuación (0 tokens): solo interlocks por dominio, simulación previa obligatoria, aprobación humana ligada al hash del plan con vencimiento y parada manual con pestillo. Actuación real imposible por construcción: %v. Llevarlo a hardware exige decisión expresa y código revisado aparte.", errReal), true
	case strings.Contains(low, "automejora") || strings.Contains(low, "skill"):
		return "Automejora gobernada (0 tokens): la skill candidata entra en cuarentena, pasa compuerta de pruebas con regresión contra línea base y casos críticos, un humano aprueba (el proponente no se aprueba solo) y si empeora se revierte; todo auditado. Pídela en palabras ordinarias con la skill y los casos.", true
	case strings.Contains(low, "onnx"):
		return "Puerta ONNX (0 tokens): ningún modelo entra sin manifiesto con SHA256 firmado que coincida, operadores en lista blanca, límites y cero datos externos; intérprete diminuto propio (MatMul/Gemm/Add/Relu/Sigmoid/Tanh/Softmax/Transpose/Identity). Inferencia general = plásmido Wasm firmado.", true
	}
	return "autonomia: arima, overlay, contratos, automejora u onnx, con datos. Ejemplo: «autonomia: arima: 10 11 12 11 13 14 13 15 16 15 17 18».", true
}

func oleada9Overlay(rest, low string) (string, bool) {
	// «autonomia: overlay interseccion: 0,0 10,0 10,10 0,10 | 5,5 15,5 15,15 5,15»
	partes := strings.SplitN(rest, "|", 2)
	if len(partes) != 2 {
		return "autonomia: overlay así: «autonomia: overlay interseccion: 0,0 10,0 10,10 0,10 | 5,5 15,5 15,15 5,15»", true
	}
	a, errA := parsePoligono(partes[0])
	b, errB := parsePoligono(partes[1])
	if errA != nil || errB != nil {
		return "autonomia: overlay: polígonos como puntos x,y separados por espacios, dos polígonos separados por |", true
	}
	var area float64
	var err error
	op := "intersección"
	switch {
	case strings.Contains(low, "union"):
		op = "unión"
		area, err = overlay.AreaUnion(a, b)
	case strings.Contains(low, "diferencia"):
		op = "diferencia"
		area, err = overlay.AreaDiferencia(a, b)
	default:
		area, err = overlay.AreaInterseccion(a, b)
	}
	if err != nil {
		return "autonomia: overlay: " + err.Error(), true
	}
	return fmt.Sprintf("Overlay GIS área exacta de %s (0 tokens): %g (coordenadas planas proyectadas; sin huecos ni multipolígonos de salida).", op, area), true
}

func parsePoligono(s string) (overlay.Poligono, error) {
	// Quita el encabezado «overlay interseccion:» si viene.
	if i := strings.Index(s, ":"); i >= 0 && !strings.Contains(s[:i], ",") {
		s = s[i+1:]
	}
	var pol overlay.Poligono
	for _, tok := range strings.Fields(s) {
		xy := strings.Split(tok, ",")
		if len(xy) != 2 {
			continue
		}
		nums := cienciaNumeros(xy[0] + " " + xy[1])
		if len(nums) != 2 {
			return nil, fmt.Errorf("punto inválido %q", tok)
		}
		pol = append(pol, overlay.Punto{X: nums[0], Y: nums[1]})
	}
	if len(pol) < 3 {
		return nil, fmt.Errorf("polígono con menos de 3 puntos")
	}
	return pol, nil
}
