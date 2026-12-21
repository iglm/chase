package tools

// Oleada 6 — estadística y ciencia general (0.31): diseño
// experimental, comparaciones con letras, potencia, AMMI/GGE,
// mixto REML, GLM conteos, GAM, supervivencia, área bajo curva,
// kriging, Moran/LISA, ETS, puntos de cambio, diversidad y
// ordenación, metaanálisis, ridge/lasso/Huber/cuantílica, boosting,
// explicabilidad, gramática de gráficos SVG, ODE/SDE/DDE, MCMC,
// optimización global/multiobjetivo y Louvain. Todo dominio
// (salud, educación, industria, ambiente, negocios, ciencia; la
// agricultura es un caso más). MILP/HiGHS fuera declarado: exige
// plásmido Wasm firmado verificado, no se improvisa. Despacho
// «ciencia: …» y herramienta_ciencia, 0 tokens.

import (
	"fmt"
	"strings"

	"github.com/iglm/chase/internal/cienciageneral"
)

// Oleada6Catalog declara la familia ciencia para catálogo y ayuda.
func Oleada6Catalog() []Tool {
	return []Tool{{
		Name:        "oleada-ciencia",
		Aliases:     []string{"oleada-ciencia", "ciencia"},
		Description: "Estadística y ciencia general todo dominio (oleada 6): diseño experimental con croquis, comparaciones Tukey/LSD/Duncan con letras, potencia y tamaño de muestra, AMMI/GGE, modelo mixto REML, GLM Poisson/binomial negativa, GAM, Kaplan-Meier/Cox/AFT, área bajo curva de progreso, kriging y variograma, Moran/LISA, ETS automático, PELT/CUSUM, diversidad y ordenación (PCA/PCoA/NMDS), metaanálisis DL/REML con I², ridge/lasso/Huber/cuantílica, boosting por histogramas, explicabilidad, gráficos SVG por capas, ODE/SDE/DDE, MCMC con R-hat/ESS, evolución diferencial/NSGA-II y Louvain. MILP fuera declarado (plásmido firmado). Despacho «ciencia: …» o herramienta del modelo, 0 tokens.",
		Examples: []string{
			"ciencia: diversidad: 10 5 3 1",
			"ciencia: diseno bloques: A B C bloques 4",
			"ciencia: tamano muestra delta 0.5 sigma 1",
		},
	}}
}

func tryOleada6(payload, folded string) (string, bool) {
	if !strings.HasPrefix(folded, "ciencia:") {
		return "", false
	}
	rest := strings.TrimSpace(payload[len("ciencia:"):])
	low := fold(rest)
	nums := cienciaNumeros(rest)
	switch {
	case strings.HasPrefix(low, "diversidad"):
		d, err := cienciageneral.Diversidad(nums)
		if err != nil {
			return "ciencia: diversidad: " + err.Error(), true
		}
		return fmt.Sprintf("Diversidad (0 tokens): riqueza %d, Shannon %g, Simpson %g, Pielou %g, Chao1 %g.", d.Riqueza, d.Shannon, d.Simpson, d.Pielou, d.Chao1), true
	case strings.HasPrefix(low, "area bajo curva") || strings.HasPrefix(low, "audpc"):
		// «ciencia: audpc: 0 7 14 | 0 10 25»
		partes := strings.SplitN(rest, "|", 2)
		if len(partes) != 2 {
			return "ciencia: audpc así: «ciencia: audpc: 0 7 14 | 0 10 25» (tiempos | valores)", true
		}
		v, err := cienciageneral.AreaBajoCurvaProgreso(cienciaNumeros(partes[0]), cienciaNumeros(partes[1]))
		if err != nil {
			return "ciencia: audpc: " + err.Error(), true
		}
		return fmt.Sprintf("Área bajo la curva de progreso (0 tokens): %g.", v), true
	case strings.Contains(low, "tamano muestra") || strings.Contains(low, "tamaño muestra"):
		if len(nums) < 2 {
			return "ciencia: tamano muestra así: «ciencia: tamano muestra delta 0.5 sigma 1»", true
		}
		n, pot, err := cienciageneral.TamanoMuestraDosMedias(nums[0], nums[1], 0.05, 0.8)
		if err != nil {
			return "ciencia: tamano muestra: " + err.Error(), true
		}
		return fmt.Sprintf("Tamaño de muestra por grupo (0 tokens): n=%d (potencia alcanzada %g, alfa 0.05, objetivo 0.8).", n, pot), true
	case strings.Contains(low, "potencia"):
		if len(nums) < 3 {
			return "ciencia: potencia así: «ciencia: potencia n 30 delta 0.5 sigma 1»", true
		}
		p, err := cienciageneral.PotenciaDosMedias(int(nums[0]), nums[1], nums[2], 0.05)
		if err != nil {
			return "ciencia: potencia: " + err.Error(), true
		}
		return fmt.Sprintf("Potencia dos medias (0 tokens): %g (alfa 0.05).", p), true
	case strings.Contains(low, "diseno") || strings.Contains(low, "diseño"):
		return oleada6Diseno(rest, low)
	case strings.HasPrefix(low, "metaanalisis") || strings.HasPrefix(low, "metaanálisis"):
		// «ciencia: metaanalisis: 0.2 0.5 0.3 | 0.04 0.09 0.01» (efectos | varianzas)
		partes := strings.SplitN(rest, "|", 2)
		if len(partes) != 2 {
			return "ciencia: metaanalisis así: «ciencia: metaanalisis: 0.2 0.5 0.3 | 0.04 0.09 0.01» (efectos | varianzas)", true
		}
		r, err := cienciageneral.Metaanalisis(cienciaNumeros(partes[0]), cienciaNumeros(partes[1]), cienciageneral.Tau2REML, 0.05, false)
		if err != nil {
			return "ciencia: metaanalisis: " + err.Error(), true
		}
		return fmt.Sprintf("Metaanálisis REML (0 tokens): efecto %g, IC95 [%g, %g], p=%g, I²=%g%%, tau²=%g, k=%d.", r.Efecto, r.ICInferior, r.ICSuperior, r.P, r.I2, r.Tau2, r.K), true
	case strings.HasPrefix(low, "ets") || strings.Contains(low, "pronostico ets"):
		r, err := cienciageneral.ETSAutomatico(nums, 1)
		if err != nil {
			return "ciencia: ets: " + err.Error(), true
		}
		media, _, _, inf95, sup95, err := r.PronosticoETS(3, 42)
		if err != nil {
			return "ciencia: ets: " + err.Error(), true
		}
		return fmt.Sprintf("ETS automático %s (0 tokens): pronóstico 3 pasos %v, IC95 [%g..%g] en el último.", r.Modelo, media, inf95[len(inf95)-1], sup95[len(sup95)-1]), true
	case strings.HasPrefix(low, "pelt") || strings.Contains(low, "puntos de cambio"):
		cambios, err := cienciageneral.PELT(nums, 0, 2)
		if err != nil {
			return "ciencia: pelt: " + err.Error(), true
		}
		return fmt.Sprintf("Puntos de cambio PELT (0 tokens): %v; medias por segmento %v.", cambios, cienciageneral.MediasSegmentos(nums, cambios)), true
	case strings.HasPrefix(low, "milp"):
		_, _, err := cienciageneral.ResolverMILP(cienciageneral.ProblemaMILP{})
		return "ciencia: milp fuera declarado — " + err.Error(), true
	}
	return "ciencia: diversidad, audpc, tamano muestra, potencia, diseno bloques, metaanalisis, ets, pelt o milp, con datos. Ejemplo: «ciencia: diversidad: 10 5 3 1».", true
}

func oleada6Diseno(rest, low string) (string, bool) {
	// «ciencia: diseno bloques: A B C D bloques 4 semilla 7»
	cuerpo := trasDosPuntos(rest)
	f := strings.Fields(cuerpo)
	var tratamientos []string
	bloques, semilla := 3, int64(42)
	for i := 0; i < len(f); i++ {
		fl := fold(f[i])
		if fl == "bloques" && i+1 < len(f) {
			fmt.Sscanf(f[i+1], "%d", &bloques)
			i++
		} else if fl == "semilla" && i+1 < len(f) {
			fmt.Sscanf(f[i+1], "%d", &semilla)
			i++
		} else {
			tratamientos = append(tratamientos, f[i])
		}
	}
	if len(tratamientos) < 2 {
		return "ciencia: diseno así: «ciencia: diseno bloques: A B C D bloques 4 semilla 7»", true
	}
	d, err := cienciageneral.DisenoBloquesCompletosAlAzar(tratamientos, bloques, semilla, false)
	if err != nil {
		return "ciencia: diseno: " + err.Error(), true
	}
	var filas []string
	for _, fila := range d.Croquis {
		filas = append(filas, strings.Join(fila, " "))
	}
	return fmt.Sprintf("Diseño en bloques completos al azar (0 tokens, semilla %d, reproducible):\n%s", semilla, strings.Join(filas, "\n")), true
}
