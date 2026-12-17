// Package cosecha reúne piezas cosechadas y adaptadas para Chase.
//
// Este archivo (chunk INVESTIGACION) implementa, solo con la biblioteca
// estándar de Go 1.23:
//
//   - Investigación profunda: plan con subpreguntas, huecos, segunda
//     búsqueda y costo estimado ANTES de gastar; evidencia etiquetada
//     (hecho / reporte / inferencia / desconocido) y perspectivas tipo
//     STORM (productor, agrónomo, clima, mercado, suelo, sanidad) con
//     fuentes por sección, sin inventar ninguna.
//   - Navegador accesible: parseo de HTML a texto visible y elementos
//     numerados (enlaces, botones, campos), sin stealth y con pausa
//     obligada ante login o CAPTCHA.
//   - Modo clase: guion con roles y fases explica / pregunta / evalúa.
//   - Ayuda offline embebible, checklist humanizador de español natural,
//     qué tamaño de modelo cabe según la RAM y ficha de conector
//     (licencia / costo / local-nube / offline).
//
// Todas las funciones y tipos exportados llevan prefijo Investigacion,
// Navegador, Clase o Ayuda para no colisionar con otros chunks del paquete.
package cosecha

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

// ---------------------------------------------------------------------------
// Utilidades internas (prefijo inv para no colisionar con otros chunks)
// ---------------------------------------------------------------------------

var invReEspacios = regexp.MustCompile(`\s+`)

// invNormalizar pasa a minúsculas, quita tildes y colapsa espacios.
// Sirve para comparar texto en español sin que una tilde rompa la búsqueda.
func invNormalizar(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	reemplazos := strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u", "ñ", "n",
	)
	s = reemplazos.Replace(s)
	return invReEspacios.ReplaceAllString(s, " ")
}

func invContieneAlguno(texto string, agujas ...string) bool {
	for _, a := range agujas {
		if a != "" && strings.Contains(texto, a) {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Evidencia etiquetada: hecho / reporte / inferencia / desconocido
// ---------------------------------------------------------------------------

// InvestigacionEtiqueta clasifica qué tan firme es una afirmación.
// La regla de la casa: sin fuente no hay hecho ni reporte; lo que se
// deduce se marca inferencia y lo que no se sabe se dice desconocido.
type InvestigacionEtiqueta string

const (
	// InvestigacionHecho: verificado directamente en una fuente citada.
	InvestigacionHecho InvestigacionEtiqueta = "hecho"
	// InvestigacionReporte: alguien o una fuente lo reporta; no verificado
	// de primera mano, pero la fuente queda citada.
	InvestigacionReporte InvestigacionEtiqueta = "reporte"
	// InvestigacionInferencia: conclusión deducida de otros datos; debe
	// decir de qué se deduce.
	InvestigacionInferencia InvestigacionEtiqueta = "inferencia"
	// InvestigacionDesconocido: no se sabe todavía; es un hueco honesto,
	// nunca se rellena inventando.
	InvestigacionDesconocido InvestigacionEtiqueta = "desconocido"
)

// InvestigacionEvidencia es una afirmación con su etiqueta y su fuente.
type InvestigacionEvidencia struct {
	Texto    string
	Etiqueta InvestigacionEtiqueta
	// Fuente es la cita verificable (autor, entidad, documento o URL).
	// Obligatoria para hecho y reporte; vacía solo en inferencia
	// (que cita su base en Base) y en desconocido.
	Fuente string
	// Base explica de qué datos se deduce una inferencia.
	Base string
}

// InvestigacionValidarEvidencia devuelve error si la evidencia viola las
// reglas de etiquetado (por ejemplo, un "hecho" sin fuente).
func InvestigacionValidarEvidencia(e InvestigacionEvidencia) error {
	if strings.TrimSpace(e.Texto) == "" {
		return fmt.Errorf("evidencia sin texto")
	}
	switch e.Etiqueta {
	case InvestigacionHecho, InvestigacionReporte:
		if strings.TrimSpace(e.Fuente) == "" {
			return fmt.Errorf("%q sin fuente: no puede etiquetarse %s, baje a inferencia o desconocido",
				e.Texto, e.Etiqueta)
		}
	case InvestigacionInferencia:
		if strings.TrimSpace(e.Base) == "" && strings.TrimSpace(e.Fuente) == "" {
			return fmt.Errorf("inferencia %q sin base: diga de qué datos se deduce", e.Texto)
		}
	case InvestigacionDesconocido:
		// Un desconocido honesto no necesita fuente: es un hueco declarado.
	default:
		return fmt.Errorf("etiqueta de evidencia desconocida: %q", string(e.Etiqueta))
	}
	return nil
}

// InvestigacionEtiquetar decide la etiqueta correcta según lo que de
// verdad se tiene, para que nadie suba de categoría una afirmación:
//   - verificado de primera mano y con fuente  -> hecho
//   - con fuente pero no verificado            -> reporte
//   - deducido de una base declarada           -> inferencia
//   - cualquier otra cosa                      -> desconocido
func InvestigacionEtiquetar(fuente string, verificado bool, base string) InvestigacionEtiqueta {
	switch {
	case strings.TrimSpace(fuente) != "" && verificado:
		return InvestigacionHecho
	case strings.TrimSpace(fuente) != "":
		return InvestigacionReporte
	case strings.TrimSpace(base) != "":
		return InvestigacionInferencia
	default:
		return InvestigacionDesconocido
	}
}

// InvestigacionSanearEvidencia baja la etiqueta de una evidencia que no
// cumple las reglas (hecho/reporte sin fuente pasa a desconocido,
// inferencia sin base pasa a desconocido) en vez de dejarla pasar.
// Nunca inventa una fuente para "arreglarla".
func InvestigacionSanearEvidencia(e InvestigacionEvidencia) InvestigacionEvidencia {
	if InvestigacionValidarEvidencia(e) == nil {
		return e
	}
	e.Etiqueta = InvestigacionEtiquetar(e.Fuente, false, e.Base)
	// Si aun así no valida (texto vacío), queda como desconocido.
	if InvestigacionValidarEvidencia(e) != nil && strings.TrimSpace(e.Texto) != "" {
		e.Etiqueta = InvestigacionDesconocido
	}
	return e
}

// InvestigacionResumenEvidencia cuenta cuántas evidencias hay por etiqueta.
func InvestigacionResumenEvidencia(evidencias []InvestigacionEvidencia) map[InvestigacionEtiqueta]int {
	resumen := map[InvestigacionEtiqueta]int{
		InvestigacionHecho:       0,
		InvestigacionReporte:     0,
		InvestigacionInferencia:  0,
		InvestigacionDesconocido: 0,
	}
	for _, e := range evidencias {
		resumen[InvestigacionSanearEvidencia(e).Etiqueta]++
	}
	return resumen
}

// InvestigacionFormatearEvidencia deja una evidencia en una línea legible
// con su etiqueta y su fuente (o la ausencia declarada de fuente).
func InvestigacionFormatearEvidencia(e InvestigacionEvidencia) string {
	e = InvestigacionSanearEvidencia(e)
	switch e.Etiqueta {
	case InvestigacionHecho, InvestigacionReporte:
		return fmt.Sprintf("[%s] %s (fuente: %s)", e.Etiqueta, e.Texto, e.Fuente)
	case InvestigacionInferencia:
		base := e.Base
		if base == "" {
			base = e.Fuente
		}
		return fmt.Sprintf("[%s] %s (se deduce de: %s)", e.Etiqueta, e.Texto, base)
	default:
		return fmt.Sprintf("[%s] %s (sin fuente verificada todavía)", e.Etiqueta, e.Texto)
	}
}

// ---------------------------------------------------------------------------
// Plan de investigación profunda
// ---------------------------------------------------------------------------

// InvestigacionSubpregunta es una pregunta hija con su consulta de búsqueda.
type InvestigacionSubpregunta struct {
	ID        int
	Texto     string
	Tipo      string // evidencia, mecanismo, contraejemplo, costo, alternativas, verificacion, datos-locales, actualidad
	Consulta  string // texto listo para buscar
	Prioridad int    // mayor = más importante
}

// InvestigacionCosto es la estimación de gasto ANTES de ejecutar nada.
type InvestigacionCosto struct {
	Consultas            int
	TokensEstimados      int
	CostoUSD             float64
	PresupuestoUSD       float64
	RequiereConfirmacion bool
	Nota                 string
}

// InvestigacionOpciones ajusta el plan. Los ceros usan valores prudentes.
type InvestigacionOpciones struct {
	// MaxSubpreguntas limita las subpreguntas (1..8). Cero = según Profundidad.
	MaxSubpreguntas int
	// Profundidad: "rapida" (4 subpreguntas), "normal" (6) o "profunda" (8).
	Profundidad string
	// PresupuestoUSD es el tope autorizado. Cero = nada autorizado todavía:
	// cualquier costo mayor que cero exige confirmación expresa.
	PresupuestoUSD float64
	// CostoPorConsultaUSD es el precio por búsqueda/consulta del proveedor.
	// Cero = sin precio configurado (no se inventa un precio).
	CostoPorConsultaUSD float64
	// TokensPorConsulta estima tokens por consulta. Cero = 4000.
	TokensPorConsulta int
}

// InvestigacionPlan es el plan completo antes de gastar un solo peso.
type InvestigacionPlan struct {
	Pregunta        string
	Tema            string
	Subpreguntas    []InvestigacionSubpregunta
	Huecos          []string // lo que se sabe que no se sabe, desde el inicio
	SegundaBusqueda []string // consultas de la segunda pasada, tras ver huecos
	Costo           InvestigacionCosto
	Pasos           []string
}

var invPlantillasSubpregunta = []struct {
	tipo     string
	pregunta string
	consulta string
}{
	{"evidencia", "¿Qué se sabe con evidencia verificable sobre %s?", "%s evidencia estudio datos"},
	{"mecanismo", "¿Qué causas o mecanismos explican %s?", "%s causas mecanismo cómo funciona"},
	{"contraejemplo", "¿Qué evidencia contradice la idea principal sobre %s?", "%s críticas riesgos no funciona contraejemplo"},
	{"costo", "¿Cuánto cuesta y qué riesgos tiene aplicar %s?", "%s costo precio riesgos"},
	{"alternativas", "¿Qué alternativas existen frente a %s?", "%s alternativas comparación opciones"},
	{"verificacion", "¿Cómo se verifica en la práctica, en campo, %s?", "%s verificación práctica campo medición"},
	{"datos-locales", "¿Qué datos locales faltan para decidir sobre %s?", "%s Colombia datos locales condiciones"},
	{"actualidad", "¿Qué cambió recientemente sobre %s?", "%s actualización reciente cambios"},
}

// InvestigacionPlanificar arma el plan de investigación profunda:
// subpreguntas, huecos declarados, segunda búsqueda y costo estimado.
// No ejecuta ninguna búsqueda ni gasta nada: eso se decide después de
// ver el costo con InvestigacionCostoAntesDeGastar.
func InvestigacionPlanificar(pregunta string, opciones InvestigacionOpciones) (InvestigacionPlan, error) {
	tema := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(pregunta), "?"))
	tema = strings.TrimSpace(strings.TrimPrefix(tema, "¿"))
	if tema == "" {
		return InvestigacionPlan{}, fmt.Errorf("pregunta de investigación vacía")
	}

	maxSub := opciones.MaxSubpreguntas
	if maxSub == 0 {
		switch invNormalizar(opciones.Profundidad) {
		case "rapida":
			maxSub = 4
		case "profunda":
			maxSub = len(invPlantillasSubpregunta)
		default: // "normal" o vacío
			maxSub = 6
		}
	}
	if maxSub < 1 {
		maxSub = 1
	}
	if maxSub > len(invPlantillasSubpregunta) {
		maxSub = len(invPlantillasSubpregunta)
	}

	plan := InvestigacionPlan{Pregunta: strings.TrimSpace(pregunta), Tema: tema}
	for i := 0; i < maxSub; i++ {
		p := invPlantillasSubpregunta[i]
		plan.Subpreguntas = append(plan.Subpreguntas, InvestigacionSubpregunta{
			ID:        i + 1,
			Texto:     fmt.Sprintf(p.pregunta, tema),
			Tipo:      p.tipo,
			Consulta:  fmt.Sprintf(p.consulta, tema),
			Prioridad: maxSub - i,
		})
	}

	// Huecos declarados desde el inicio: lo que casi siempre falta y
	// nadie debe rellenar inventando.
	plan.Huecos = []string{
		"fuente primaria verificable (no solo resúmenes de terceros)",
		"fecha de vigencia de los datos encontrados",
		"datos locales del contexto donde se va a aplicar",
		"evidencia en contra o casos donde no funcionó",
	}

	plan.SegundaBusqueda = InvestigacionSegundaBusqueda(tema, plan.Huecos)
	plan.Costo = invEstimarCosto(len(plan.Subpreguntas)+len(plan.SegundaBusqueda), opciones)
	plan.Pasos = []string{
		"1. Confirmar el costo estimado antes de gastar (InvestigacionCostoAntesDeGastar).",
		"2. Buscar cada subpregunta y etiquetar cada hallazgo: hecho, reporte, inferencia o desconocido.",
		"3. Revisar los huecos que queden y correr la segunda búsqueda solo sobre esos huecos.",
		"4. Armar el informe por perspectivas, con fuentes por sección; sección sin fuente se declara sin fuente.",
		"5. Cerrar con lo desconocido explícito y qué haría falta para resolverlo.",
	}
	return plan, nil
}

func invEstimarCosto(consultas int, opciones InvestigacionOpciones) InvestigacionCosto {
	tokensPorConsulta := opciones.TokensPorConsulta
	if tokensPorConsulta <= 0 {
		tokensPorConsulta = 4000
	}
	costo := InvestigacionCosto{
		Consultas:       consultas,
		TokensEstimados: consultas * tokensPorConsulta,
		PresupuestoUSD:  opciones.PresupuestoUSD,
	}
	if opciones.CostoPorConsultaUSD <= 0 {
		costo.Nota = "sin precio por consulta configurado: no se inventa un precio; configure el costo real antes de gastar"
		costo.RequiereConfirmacion = true
		return costo
	}
	costo.CostoUSD = float64(consultas) * opciones.CostoPorConsultaUSD
	switch {
	case opciones.PresupuestoUSD <= 0:
		costo.RequiereConfirmacion = true
		costo.Nota = "sin presupuesto autorizado: se necesita confirmación expresa antes de gastar"
	case costo.CostoUSD > opciones.PresupuestoUSD:
		costo.RequiereConfirmacion = true
		costo.Nota = "el costo estimado supera el presupuesto autorizado"
	default:
		costo.Nota = "dentro del presupuesto autorizado"
	}
	return costo
}

// InvestigacionCostoAntesDeGastar es la puerta de gasto: devuelve el
// mensaje para mostrarle a la persona y si el gasto ya está autorizado.
// Nunca autoriza por silencio: sin presupuesto o por encima de él,
// autorizado es false y toca pedir confirmación expresa.
func InvestigacionCostoAntesDeGastar(plan InvestigacionPlan, presupuestoUSD float64) (mensaje string, autorizado bool) {
	c := plan.Costo
	if c.CostoUSD <= 0 && c.RequiereConfirmacion {
		return fmt.Sprintf("Antes de gastar: %d consultas, ~%d tokens estimados, pero %s. No se gasta todavía.",
			c.Consultas, c.TokensEstimados, c.Nota), false
	}
	if presupuestoUSD > 0 && c.CostoUSD <= presupuestoUSD {
		return fmt.Sprintf("Antes de gastar: %d consultas, ~%d tokens, costo estimado US$%.4f dentro del presupuesto de US$%.4f.",
			c.Consultas, c.TokensEstimados, c.CostoUSD, presupuestoUSD), true
	}
	return fmt.Sprintf("Antes de gastar: %d consultas, ~%d tokens, costo estimado US$%.4f. Presupuesto autorizado US$%.4f: se necesita confirmación expresa antes de gastar.",
		c.Consultas, c.TokensEstimados, c.CostoUSD, presupuestoUSD), false
}

// InvestigacionSegundaBusqueda genera las consultas de la segunda pasada:
// una por hueco declarado, más crítica y actualización. La segunda
// búsqueda no repite la primera: persigue lo que quedó sin resolver.
func InvestigacionSegundaBusqueda(tema string, huecos []string) []string {
	tema = strings.TrimSpace(tema)
	var consultas []string
	for _, h := range huecos {
		h = strings.TrimSpace(h)
		if h == "" {
			continue
		}
		consultas = append(consultas, fmt.Sprintf("%s %s", tema, h))
	}
	consultas = append(consultas,
		fmt.Sprintf("%s críticas limitaciones estudio", tema),
		fmt.Sprintf("%s actualización reciente", tema),
	)
	return consultas
}

// InvestigacionHuecosDetectar revisa la evidencia reunida y declara los
// huecos que quedan: subpreguntas sin cobertura, ausencia de hechos con
// fuente, desconocidos sin resolver. Devuelve lista vacía solo si de
// verdad no falta nada según estas reglas.
func InvestigacionHuecosDetectar(plan InvestigacionPlan, evidencias []InvestigacionEvidencia) []string {
	var huecos []string
	if len(evidencias) == 0 {
		return []string{"sin evidencia reunida todavía: todas las subpreguntas están abiertas"}
	}
	resumen := InvestigacionResumenEvidencia(evidencias)
	if resumen[InvestigacionHecho] == 0 {
		huecos = append(huecos, "ningún hecho verificado con fuente: todo es reporte, inferencia o desconocido")
	}
	if len(evidencias) < len(plan.Subpreguntas) {
		huecos = append(huecos, fmt.Sprintf("cobertura incompleta: %d evidencias para %d subpreguntas",
			len(evidencias), len(plan.Subpreguntas)))
	}
	for _, e := range evidencias {
		if InvestigacionSanearEvidencia(e).Etiqueta == InvestigacionDesconocido {
			huecos = append(huecos, "desconocido sin resolver: "+strings.TrimSpace(e.Texto))
		}
	}
	// ¿Hay alguna evidencia en contra? Sin contraejemplo, la investigación
	// está sesgada a confirmar.
	hayContra := false
	for _, e := range evidencias {
		if invContieneAlguno(invNormalizar(e.Texto),
			"contradice", "no funciona", "riesgo", "limitacion", "falla", "en contra") {
			hayContra = true
			break
		}
	}
	if !hayContra {
		huecos = append(huecos, "sin evidencia en contra ni limitaciones: falta buscar el contraejemplo")
	}
	return huecos
}

// ---------------------------------------------------------------------------
// Perspectivas tipo STORM: productor / agrónomo / clima / mercado / suelo /
// sanidad, con fuentes por sección y sin inventar
// ---------------------------------------------------------------------------

// InvestigacionPerspectiva es un rol que mira el tema desde su oficio,
// con las preguntas que ese rol haría (estilo STORM: varias miradas
// antes de escribir, no una sola voz).
type InvestigacionPerspectiva struct {
	Rol       string
	Seccion   string // título de la sección del informe que alimenta
	Preguntas []string
}

// InvestigacionPerspectivas devuelve las seis miradas fijas para un tema.
// Las preguntas son plantillas de indagación, no afirmaciones: no traen
// ningún dato inventado.
func InvestigacionPerspectivas(tema string) []InvestigacionPerspectiva {
	tema = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(tema), "?"))
	if tema == "" {
		tema = "el tema"
	}
	defs := []struct {
		rol, seccion string
		preguntas    []string
	}{
		{"productor", "Mirada del productor", []string{
			"¿Cuánto trabajo y plata me cuesta %s en mi finca, semana a semana?",
			"¿Qué pasa si %s falla en plena cosecha: qué pierdo y cómo me recupero?",
			"¿Quién cerca de mí ya probó %s y qué cuenta, con nombre y vereda?",
		}},
		{"agronomo", "Mirada del agrónomo", []string{
			"¿Qué evidencia técnica respalda %s y en qué condiciones se midió?",
			"¿Qué dosis, momento y manejo exactos exige %s para que funcione?",
			"¿Con qué prácticas actuales choca %s o qué hay que cambiar antes?",
		}},
		{"clima", "Mirada del clima", []string{
			"¿Cómo se comporta %s con lluvia fuerte, sequía o cambios bruscos de temperatura?",
			"¿En qué meses del año %s es viable y en cuáles es botar la plata?",
			"¿Qué datos de clima local faltan para decidir sobre %s?",
		}},
		{"mercado", "Mirada del mercado", []string{
			"¿Quién compra el resultado de %s, a qué precio y con qué exigencias?",
			"¿El sobreprecio o el ahorro de %s paga su costo en cuánto tiempo?",
			"¿Qué pasa con %s si el precio de venta cae o el insumo sube?",
		}},
		{"suelo", "Mirada del suelo", []string{
			"¿Qué le hace %s al suelo a 1, 3 y 5 años: lo mejora o lo agota?",
			"¿Qué análisis de suelo hay que tener antes de aplicar %s?",
			"¿En qué suelos %s no se debe usar?",
		}},
		{"sanidad", "Mirada de sanidad", []string{
			"¿Qué plagas o enfermedades favorece o frena %s?",
			"¿Qué riesgos de salud tiene %s para quien lo aplica y para quien consume?",
			"¿Qué registro, permiso o período de carencia exige %s?",
		}},
	}
	perspectivas := make([]InvestigacionPerspectiva, 0, len(defs))
	for _, d := range defs {
		p := InvestigacionPerspectiva{Rol: d.rol, Seccion: d.seccion}
		for _, q := range d.preguntas {
			p.Preguntas = append(p.Preguntas, fmt.Sprintf(q, tema))
		}
		perspectivas = append(perspectivas, p)
	}
	return perspectivas
}

// InvestigacionSeccion es una sección del informe con SOLO las fuentes
// que de verdad se le pasaron. Sin fuentes, lo declara: no inventa.
type InvestigacionSeccion struct {
	Rol     string
	Titulo  string
	Fuentes []InvestigacionEvidencia // ya saneadas (etiqueta honesta)
	Texto   string
}

// InvestigacionArmarSecciones cruza perspectivas con la evidencia reunida
// por rol (clave: el Rol de la perspectiva). Cada evidencia se sanea:
// un hecho sin fuente baja a desconocido en vez de colarse. Una sección
// sin evidencia queda declarada como sin fuentes verificadas todavía.
func InvestigacionArmarSecciones(perspectivas []InvestigacionPerspectiva, evidenciaPorRol map[string][]InvestigacionEvidencia) []InvestigacionSeccion {
	secciones := make([]InvestigacionSeccion, 0, len(perspectivas))
	for _, p := range perspectivas {
		s := InvestigacionSeccion{Rol: p.Rol, Titulo: p.Seccion}
		for _, e := range evidenciaPorRol[p.Rol] {
			if strings.TrimSpace(e.Texto) == "" {
				continue
			}
			s.Fuentes = append(s.Fuentes, InvestigacionSanearEvidencia(e))
		}
		if len(s.Fuentes) == 0 {
			s.Texto = "Sin fuentes verificadas todavía para esta mirada: queda como hueco declarado, no se rellena inventando."
		} else {
			var lineas []string
			for _, e := range s.Fuentes {
				lineas = append(lineas, "- "+InvestigacionFormatearEvidencia(e))
			}
			s.Texto = strings.Join(lineas, "\n")
		}
		secciones = append(secciones, s)
	}
	return secciones
}

// InvestigacionFormatearInforme deja el informe en Markdown con fuentes
// por sección. Las secciones sin fuente se ven como hueco, no se ocultan.
func InvestigacionFormatearInforme(titulo string, secciones []InvestigacionSeccion) string {
	var b strings.Builder
	if strings.TrimSpace(titulo) != "" {
		fmt.Fprintf(&b, "# %s\n\n", strings.TrimSpace(titulo))
	}
	for _, s := range secciones {
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", s.Titulo, s.Texto)
		if len(s.Fuentes) == 0 {
			b.WriteString("Fuentes: ninguna todavía (hueco declarado).\n\n")
			continue
		}
		b.WriteString("Fuentes de esta sección:\n")
		vistas := map[string]bool{}
		for _, e := range s.Fuentes {
			fuente := strings.TrimSpace(e.Fuente)
			if fuente == "" || vistas[fuente] {
				continue
			}
			vistas[fuente] = true
			fmt.Fprintf(&b, "- %s\n", fuente)
		}
		b.WriteString("\n")
	}
	return strings.TrimSpace(b.String()) + "\n"
}

// ---------------------------------------------------------------------------
// Navegador accesible: HTML -> texto visible + elementos numerados.
// Sin stealth: Chase se identifica, respeta login y CAPTCHA pausando.
// ---------------------------------------------------------------------------

// NavegadorElemento es un elemento accionable numerado, como lo leería
// una persona con lector de pantalla: "[3] enlace: Precios -> /precios".
type NavegadorElemento struct {
	Numero    int
	Tipo      string // enlace, boton, campo
	Texto     string // texto visible o etiqueta accesible
	Destino   string // href en enlaces
	Nombre    string // name/id del campo
	TipoInput string // text, password, submit, checkbox, ... en campos y botones de formulario
}

// NavegadorPausa indica que hay que detenerse y pedirle a la persona que
// resuelva el paso (login o CAPTCHA). Nunca se evade.
type NavegadorPausa struct {
	RequierePausa bool
	Motivo        string // "", "login", "captcha"
	Mensaje       string
}

// NavegadorPagina es el resultado de parsear un HTML.
type NavegadorPagina struct {
	Titulo        string
	TextoVisible  string
	TextoTruncado bool
	Elementos     []NavegadorElemento
	Pausa         NavegadorPausa
}

// NavegadorUserAgent es la identificación honesta de Chase al navegar.
// Sin stealth: nada de disfrazarse de navegador humano ni rotar huellas.
func NavegadorUserAgent(version string) string {
	version = strings.TrimSpace(version)
	if version == "" {
		version = "1.0"
	}
	return fmt.Sprintf("Chase/%s (agente personal; navegacion identificada, sin stealth)", version)
}

// NavegadorPoliticaSinStealth deja por escrito la regla de navegación.
func NavegadorPoliticaSinStealth() string {
	return "Navegación sin stealth: Chase se identifica con su propio User-Agent, " +
		"no finge ser un navegador humano, no rota huellas ni proxies para evadir bloqueos, " +
		"respeta el ritmo razonable de peticiones y, ante un login o un CAPTCHA, " +
		"se pausa y le pide a la persona que lo resuelva; nunca lo resuelve ni lo evade por su cuenta."
}

var (
	invReScriptStyle = regexp.MustCompile(`(?is)<(script|style|noscript|svg)\b[^>]*>.*?</(script|style|noscript|svg)\s*>`)
	invReComentario  = regexp.MustCompile(`(?is)<!--.*?-->`)
	invReTitulo      = regexp.MustCompile(`(?is)<title\b[^>]*>(.*?)</title\s*>`)
	invReCuerpo      = regexp.MustCompile(`(?is)<body\b[^>]*>(.*)</body\s*>`)
	invReElemento    = regexp.MustCompile(`(?is)<(a|button|input|textarea|select)\b([^>]*)>`)
	invReAtributo    = regexp.MustCompile(`(?i)([a-zA-Z][a-zA-Z0-9_-]*)\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)`)
	invReEtiqueta    = regexp.MustCompile(`(?is)<[^>]+>`)
	invReBloque      = regexp.MustCompile(`(?is)</(p|div|li|tr|h[1-6]|section|article|header|footer|br)\s*>|<br\s*/?>`)
)

func invAtributos(crudo string) map[string]string {
	attrs := map[string]string{}
	for _, m := range invReAtributo.FindAllStringSubmatch(crudo, -1) {
		valor := strings.Trim(m[2], `"'`)
		attrs[strings.ToLower(m[1])] = html.UnescapeString(strings.TrimSpace(valor))
	}
	return attrs
}

// invTextoDeHTML quita etiquetas y deja el texto limpio en una línea.
func invTextoDeHTML(fragmento string) string {
	sinTags := invReEtiqueta.ReplaceAllString(fragmento, " ")
	return strings.TrimSpace(invReEspacios.ReplaceAllString(html.UnescapeString(sinTags), " "))
}

// invInterior busca el contenido entre el fin de la etiqueta de apertura
// y su cierre, sin anidar (suficiente para enlaces y botones reales).
func invInterior(doc, etiqueta string, desde int) string {
	cierre := regexp.MustCompile(`(?is)</` + etiqueta + `\s*>`)
	loc := cierre.FindStringIndex(doc[desde:])
	if loc == nil {
		return ""
	}
	return doc[desde : desde+loc[0]]
}

// NavegadorParsearHTML convierte un HTML en página accesible: título,
// texto visible y elementos accionables numerados en orden de documento.
// Los campos ocultos (type=hidden) no se listan porque una persona no
// los ve ni los puede accionar. Si la página pide login o CAPTCHA, la
// pausa viene marcada y toca detenerse.
func NavegadorParsearHTML(documento string) NavegadorPagina {
	doc := invReComentario.ReplaceAllString(documento, " ")
	doc = invReScriptStyle.ReplaceAllString(doc, " ")

	pagina := NavegadorPagina{}
	if m := invReTitulo.FindStringSubmatch(doc); m != nil {
		pagina.Titulo = invTextoDeHTML(m[1])
	}

	cuerpo := doc
	if m := invReCuerpo.FindStringSubmatch(doc); m != nil {
		cuerpo = m[1]
	}
	pagina.TextoVisible, pagina.TextoTruncado = invTextoVisible(cuerpo, 20000)

	numero := 0
	for _, loc := range invReElemento.FindAllStringSubmatchIndex(cuerpo, -1) {
		etiqueta := strings.ToLower(cuerpo[loc[2]:loc[3]])
		attrs := invAtributos(cuerpo[loc[4]:loc[5]])
		elemento := NavegadorElemento{
			Nombre: attrs["name"],
		}
		if elemento.Nombre == "" {
			elemento.Nombre = attrs["id"]
		}
		etiquetaAccesible := attrs["aria-label"]

		switch etiqueta {
		case "a":
			elemento.Tipo = "enlace"
			elemento.Destino = attrs["href"]
			elemento.Texto = invTextoDeHTML(invInterior(cuerpo, "a", loc[1]))
			if elemento.Texto == "" {
				elemento.Texto = etiquetaAccesible
			}
			if elemento.Texto == "" {
				elemento.Texto = elemento.Destino
			}
			if elemento.Destino == "" && elemento.Texto == "" {
				continue
			}
		case "button":
			elemento.Tipo = "boton"
			elemento.TipoInput = strings.ToLower(attrs["type"])
			elemento.Texto = invTextoDeHTML(invInterior(cuerpo, "button", loc[1]))
			if elemento.Texto == "" {
				elemento.Texto = etiquetaAccesible
			}
			if elemento.Texto == "" {
				elemento.Texto = attrs["value"]
			}
			if elemento.Texto == "" {
				elemento.Texto = "botón sin texto"
			}
		case "input":
			tipo := strings.ToLower(attrs["type"])
			if tipo == "" {
				tipo = "text"
			}
			if tipo == "hidden" {
				continue // invisible para la persona: no se lista
			}
			elemento.TipoInput = tipo
			if tipo == "submit" || tipo == "button" || tipo == "image" || tipo == "reset" {
				elemento.Tipo = "boton"
				elemento.Texto = attrs["value"]
				if elemento.Texto == "" {
					elemento.Texto = etiquetaAccesible
				}
				if elemento.Texto == "" {
					elemento.Texto = "enviar"
				}
			} else {
				elemento.Tipo = "campo"
				elemento.Texto = etiquetaAccesible
				if elemento.Texto == "" {
					elemento.Texto = attrs["placeholder"]
				}
				if elemento.Texto == "" {
					elemento.Texto = elemento.Nombre
				}
				if elemento.Texto == "" {
					elemento.Texto = "campo " + tipo
				}
			}
		case "textarea", "select":
			elemento.Tipo = "campo"
			elemento.TipoInput = etiqueta
			elemento.Texto = etiquetaAccesible
			if elemento.Texto == "" {
				elemento.Texto = attrs["placeholder"]
			}
			if elemento.Texto == "" {
				elemento.Texto = elemento.Nombre
			}
			if elemento.Texto == "" {
				elemento.Texto = "campo " + etiqueta
			}
		}
		numero++
		elemento.Numero = numero
		pagina.Elementos = append(pagina.Elementos, elemento)
	}

	pagina.Pausa = NavegadorDetectarPausa(pagina.TextoVisible, pagina.Elementos)
	return pagina
}

func invTextoVisible(cuerpo string, maxRunas int) (string, bool) {
	conSaltos := invReBloque.ReplaceAllString(cuerpo, "\n")
	sinTags := invReEtiqueta.ReplaceAllString(conSaltos, " ")
	texto := html.UnescapeString(sinTags)
	var lineas []string
	for _, linea := range strings.Split(texto, "\n") {
		linea = strings.TrimSpace(invReEspacios.ReplaceAllString(linea, " "))
		if linea != "" {
			lineas = append(lineas, linea)
		}
	}
	visible := strings.Join(lineas, "\n")
	runas := []rune(visible)
	if len(runas) > maxRunas {
		return string(runas[:maxRunas]), true
	}
	return visible, false
}

// NavegadorDetectarPausa decide si hay que pausar: CAPTCHA primero
// (nunca se resuelve ni se evade) y luego login (campo de contraseña o
// invitación clara a iniciar sesión con campo de clave).
func NavegadorDetectarPausa(textoVisible string, elementos []NavegadorElemento) NavegadorPausa {
	texto := invNormalizar(textoVisible)
	if invContieneAlguno(texto,
		"captcha", "recaptcha", "hcaptcha", "no soy un robot",
		"verify you are human", "verifica que eres humano",
		"demuestra que no eres un robot", "i am not a robot") {
		return NavegadorPausa{
			RequierePausa: true,
			Motivo:        "captcha",
			Mensaje: "Pausa: la página pide un CAPTCHA. Chase no lo resuelve ni lo evade; " +
				"la persona debe resolverlo en su navegador y luego se continúa.",
		}
	}
	hayClave := false
	for _, e := range elementos {
		if e.TipoInput == "password" {
			hayClave = true
			break
		}
	}
	if hayClave {
		return NavegadorPausa{
			RequierePausa: true,
			Motivo:        "login",
			Mensaje: "Pausa: la página pide iniciar sesión (campo de contraseña). " +
				"Chase no escribe credenciales; la persona inicia sesión y luego se continúa.",
		}
	}
	return NavegadorPausa{}
}

// NavegadorListarAccesibilidad deja los elementos numerados en texto
// plano, listos para que la persona diga "el 3" y Chase sepa cuál es.
func NavegadorListarAccesibilidad(pagina NavegadorPagina) string {
	var b strings.Builder
	if pagina.Titulo != "" {
		fmt.Fprintf(&b, "Página: %s\n", pagina.Titulo)
	}
	if pagina.Pausa.RequierePausa {
		fmt.Fprintf(&b, "%s\n", pagina.Pausa.Mensaje)
	}
	if len(pagina.Elementos) == 0 {
		b.WriteString("Sin enlaces, botones ni campos accionables en esta página.\n")
		return strings.TrimSpace(b.String())
	}
	for _, e := range pagina.Elementos {
		switch e.Tipo {
		case "enlace":
			fmt.Fprintf(&b, "[%d] enlace: %s -> %s\n", e.Numero, e.Texto, e.Destino)
		case "boton":
			fmt.Fprintf(&b, "[%d] botón: %s\n", e.Numero, e.Texto)
		default:
			fmt.Fprintf(&b, "[%d] campo (%s): %s\n", e.Numero, e.TipoInput, e.Texto)
		}
	}
	return strings.TrimSpace(b.String())
}

// NavegadorElementoPorNumero busca un elemento por su número accesible.
func NavegadorElementoPorNumero(pagina NavegadorPagina, numero int) (NavegadorElemento, bool) {
	for _, e := range pagina.Elementos {
		if e.Numero == numero {
			return e, true
		}
	}
	return NavegadorElemento{}, false
}

// ---------------------------------------------------------------------------
// Modo clase: explica / pregunta / evalúa, con guion y roles
// ---------------------------------------------------------------------------

// ClaseRol es un papel dentro de la clase (quién hace qué).
type ClaseRol struct {
	Nombre  string
	Funcion string
}

// ClaseBloque es un momento del guion. Fase es explica, pregunta o evalua.
type ClaseBloque struct {
	Fase      string
	Titulo    string
	Guion     string // lo que dice quien enseña, en español natural
	Preguntas []string
}

// ClaseGuion es la clase completa lista para dictar o seguir en chat.
type ClaseGuion struct {
	Tema     string
	Nivel    string
	Objetivo string
	Roles    []ClaseRol
	Bloques  []ClaseBloque
}

// ClaseCrearGuion arma una clase corta sobre un tema con el ciclo
// explica -> pregunta -> explica con ejemplo -> pregunta -> evalúa.
// El guion trae la estructura y las preguntas; el contenido de fondo lo
// pone quien enseña con sus fuentes (aquí no se inventa materia).
func ClaseCrearGuion(tema, nivel string) (ClaseGuion, error) {
	tema = strings.TrimSpace(tema)
	if tema == "" {
		return ClaseGuion{}, fmt.Errorf("tema de clase vacío")
	}
	nivel = strings.TrimSpace(nivel)
	if nivel == "" {
		nivel = "principiante"
	}
	return ClaseGuion{
		Tema:     tema,
		Nivel:    nivel,
		Objetivo: fmt.Sprintf("Que al terminar, la persona explique %s con sus propias palabras y lo aplique a un caso real suyo.", tema),
		Roles: []ClaseRol{
			{"docente", "explica en español natural, con un ejemplo concreto y sin jerga sin traducir"},
			{"estudiante", "pregunta sin pena, responde con sus palabras y trae un caso propio"},
			{"evaluador", "revisa las respuestas contra lo esperado y dice qué quedó claro y qué no, sin regañar"},
		},
		Bloques: []ClaseBloque{
			{
				Fase:   "explica",
				Titulo: "Qué es y para qué sirve",
				Guion: fmt.Sprintf("Vamos a ver %s desde cero, nivel %s. Primero la idea en una frase, "+
					"luego para qué sirve en la vida real y qué pasa si se hace mal.", tema, nivel),
				Preguntas: []string{
					fmt.Sprintf("Antes de seguir: ¿qué crees que es %s?", tema),
				},
			},
			{
				Fase:      "pregunta",
				Titulo:    "Primera comprobación",
				Guion:     "Paro aquí y pregunto, porque si esto no quedó claro, lo demás se cae.",
				Preguntas: ClasePreguntas(tema),
			},
			{
				Fase:   "explica",
				Titulo: "Ejemplo concreto, paso a paso",
				Guion:  fmt.Sprintf("Ahora un ejemplo completo de %s, paso a paso, con números y con el error más común marcado en voz alta.", tema),
			},
			{
				Fase:   "pregunta",
				Titulo: "Aplicarlo a tu caso",
				Guion:  "Tu turno: aterriza el ejemplo a tu caso real.",
				Preguntas: []string{
					fmt.Sprintf("¿Cómo aplicarías %s en tu caso concreto, esta semana?", tema),
					"¿Qué es lo primero que podría salir mal y cómo lo notarías?",
				},
			},
			{
				Fase:   "evalua",
				Titulo: "Evaluación corta y cierre",
				Guion: "Cerramos con una evaluación corta: no es examen de castigo, " +
					"es para saber qué quedó firme y qué toca repasar la próxima vez.",
				Preguntas: []string{
					fmt.Sprintf("Explica %s en dos frases, como si se lo contaras a un vecino.", tema),
					"¿Qué parte te quedó menos clara?",
				},
			},
		},
	}, nil
}

// ClasePreguntas devuelve preguntas de comprobación para un tema.
func ClasePreguntas(tema string) []string {
	tema = strings.TrimSpace(tema)
	if tema == "" {
		tema = "el tema"
	}
	return []string{
		fmt.Sprintf("¿Qué es %s, dicho con tus palabras?", tema),
		fmt.Sprintf("¿Para qué sirve %s y cuándo NO conviene usarlo?", tema),
		fmt.Sprintf("¿Cuál es el primer paso para empezar con %s?", tema),
	}
}

// ClaseResultado es el resultado de evaluar respuestas.
type ClaseResultado struct {
	Aciertos          int
	Total             int
	NotaPorcentaje    int
	Retroalimentacion []string
}

// ClaseEvaluar compara respuestas contra ideas esperadas. Una respuesta
// acierta si contiene la idea esperada (sin importar tildes ni mayúsculas)
// o si comparte la mayoría de sus palabras clave. La retroalimentación
// dice qué faltó, sin inventar que algo estuvo bien si no estuvo.
func ClaseEvaluar(respuestas, esperadas []string) ClaseResultado {
	resultado := ClaseResultado{Total: len(esperadas)}
	for i, esperada := range esperadas {
		respuesta := ""
		if i < len(respuestas) {
			respuesta = respuestas[i]
		}
		if invRespuestaAcierta(respuesta, esperada) {
			resultado.Aciertos++
			resultado.Retroalimentacion = append(resultado.Retroalimentacion,
				fmt.Sprintf("Pregunta %d: bien, la idea central está (%s).", i+1, strings.TrimSpace(esperada)))
		} else if strings.TrimSpace(respuesta) == "" {
			resultado.Retroalimentacion = append(resultado.Retroalimentacion,
				fmt.Sprintf("Pregunta %d: sin respuesta; lo esperado era: %s.", i+1, strings.TrimSpace(esperada)))
		} else {
			resultado.Retroalimentacion = append(resultado.Retroalimentacion,
				fmt.Sprintf("Pregunta %d: todavía no; lo esperado era: %s. Repasemos esa parte.", i+1, strings.TrimSpace(esperada)))
		}
	}
	if resultado.Total > 0 {
		resultado.NotaPorcentaje = resultado.Aciertos * 100 / resultado.Total
	}
	return resultado
}

func invRespuestaAcierta(respuesta, esperada string) bool {
	r := invNormalizar(respuesta)
	e := invNormalizar(esperada)
	if r == "" || e == "" {
		return false
	}
	if strings.Contains(r, e) {
		return true
	}
	// Palabras clave: las de 4+ letras de lo esperado; acierta si la
	// respuesta trae al menos la mitad (redondeando hacia arriba).
	var claves []string
	for _, palabra := range strings.Fields(e) {
		if len([]rune(palabra)) >= 4 {
			claves = append(claves, palabra)
		}
	}
	if len(claves) == 0 {
		return false
	}
	presentes := 0
	for _, clave := range claves {
		if strings.Contains(r, clave) {
			presentes++
		}
	}
	return presentes*2 >= len(claves)
}

// ClaseFormatearGuion deja el guion en texto plano listo para leer o dictar.
func ClaseFormatearGuion(guion ClaseGuion) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Clase: %s (nivel %s)\nObjetivo: %s\n\nRoles:\n", guion.Tema, guion.Nivel, guion.Objetivo)
	for _, r := range guion.Roles {
		fmt.Fprintf(&b, "- %s: %s\n", r.Nombre, r.Funcion)
	}
	for i, bloque := range guion.Bloques {
		fmt.Fprintf(&b, "\n%d. [%s] %s\n%s\n", i+1, bloque.Fase, bloque.Titulo, bloque.Guion)
		for _, q := range bloque.Preguntas {
			fmt.Fprintf(&b, "   ? %s\n", q)
		}
	}
	return strings.TrimSpace(b.String()) + "\n"
}

// ---------------------------------------------------------------------------
// Ayuda offline embebible
// ---------------------------------------------------------------------------

type invAyudaSeccion struct {
	titulo string
	cuerpo string
}

// Texto de ayuda pensado para ir embebido en el binario (go:embed o
// constante) y funcionar sin internet, sin cuenta y sin gastar tokens.
var invAyudaSecciones = []invAyudaSeccion{
	{"Investigación profunda", "Pide «investiga a fondo X». Chase arma subpreguntas, declara los huecos, " +
		"estima el costo ANTES de gastar y solo gasta con tu confirmación si supera el presupuesto. " +
		"Cada hallazgo va etiquetado: hecho (verificado con fuente), reporte (una fuente lo dice), " +
		"inferencia (se deduce de datos) o desconocido (no se sabe todavía). Lo desconocido nunca se rellena inventando."},
	{"Perspectivas", "Un tema se mira desde seis oficios antes de concluir: productor, agrónomo, clima, " +
		"mercado, suelo y sanidad. Cada sección del informe cita sus fuentes; la sección sin fuente " +
		"se declara como hueco, no se disimula."},
	{"Navegador accesible", "Chase lee páginas como texto con enlaces, botones y campos numerados: " +
		"di «el 3» y sabe cuál es. Navega identificado, sin stealth: no se disfraza ni evade bloqueos. " +
		"Ante un login o un CAPTCHA se pausa y te pide que lo resuelvas tú; nunca escribe tus credenciales."},
	{"Modo clase", "Pide «enséñame X» o «modo clase». Chase explica, pregunta para comprobar, pone un " +
		"ejemplo concreto, te hace aplicarlo a tu caso y evalúa al final qué quedó claro y qué repasar."},
	{"Modelo local según tu RAM", "Sin internet, Chase puede usar un modelo local si cabe en tu memoria. " +
		"Regla rápida en cuantización Q4: 4 GB de RAM alcanza para modelos de 1 a 3 mil millones de " +
		"parámetros; 8 GB para 3 a 8; 16 GB para 8 a 14; 32 GB para 14 a 32. Si no cabe, mejor un modelo " +
		"en la nube con costo estimado antes de gastar."},
	{"Conectores", "Cada conector trae su ficha: licencia, costo, si vive local o en la nube y si funciona " +
		"sin internet. Si la ficha está incompleta, Chase lo dice antes de conectarlo, no después."},
	{"Privacidad y gasto", "Lo offline no sale de tu equipo. Lo que gasta (búsquedas, modelos en la nube) " +
		"se estima antes y se confirma contigo cuando supera el presupuesto que autorizaste."},
}

// AyudaTemas lista los temas de ayuda disponibles sin internet.
func AyudaTemas() []string {
	temas := make([]string, 0, len(invAyudaSecciones))
	for _, s := range invAyudaSecciones {
		temas = append(temas, s.titulo)
	}
	return temas
}

// AyudaTextoOffline devuelve toda la ayuda en un solo texto, lista para
// embeber en el binario y mostrar sin conexión.
func AyudaTextoOffline() string {
	var b strings.Builder
	b.WriteString("Ayuda de Chase (sin internet)\n")
	for _, s := range invAyudaSecciones {
		fmt.Fprintf(&b, "\n## %s\n%s\n", s.titulo, s.cuerpo)
	}
	return b.String()
}

// AyudaBuscar encuentra la sección de ayuda que responde a una consulta.
// Devuelve false si ninguna sección coincide: mejor decirlo que inventar.
func AyudaBuscar(consulta string) (string, bool) {
	q := invNormalizar(consulta)
	if q == "" {
		return "", false
	}
	// Primero coincidencia en el título, luego en el cuerpo.
	for _, s := range invAyudaSecciones {
		if strings.Contains(invNormalizar(s.titulo), q) {
			return fmt.Sprintf("## %s\n%s", s.titulo, s.cuerpo), true
		}
	}
	for _, s := range invAyudaSecciones {
		if strings.Contains(invNormalizar(s.cuerpo), q) {
			return fmt.Sprintf("## %s\n%s", s.titulo, s.cuerpo), true
		}
	}
	// Último intento: alguna palabra larga de la consulta en título o cuerpo.
	for _, palabra := range strings.Fields(q) {
		if len([]rune(palabra)) < 5 {
			continue
		}
		for _, s := range invAyudaSecciones {
			if strings.Contains(invNormalizar(s.titulo+" "+s.cuerpo), palabra) {
				return fmt.Sprintf("## %s\n%s", s.titulo, s.cuerpo), true
			}
		}
	}
	return "", false
}

// ---------------------------------------------------------------------------
// Checklist humanizador: español natural, sin olor a plantilla
// ---------------------------------------------------------------------------

// AyudaItemChecklist es una regla del checklist con su veredicto.
type AyudaItemChecklist struct {
	Regla      string
	Cumple     bool
	Sugerencia string // qué corregir si no cumple
}

// AyudaRevision es el resultado de revisar un texto.
type AyudaRevision struct {
	Items   []AyudaItemChecklist
	Puntaje int // 0..100, porcentaje de reglas cumplidas
}

var invMuletillasIA = []string{
	"en conclusion", "es importante destacar", "cabe mencionar",
	"cabe destacar", "en el mundo actual", "en la era digital",
	"sin lugar a dudas", "es fundamental entender", "en resumen,",
	"profundicemos", "sumergirse", "un viaje fascinante",
	"en el vasto", "juega un papel crucial", "papel fundamental",
}

// AyudaChecklistHumanizador revisa un texto en español contra las marcas
// típicas de texto de plantilla: muletillas, frases eternas, gritos en
// mayúscula, trato mezclado, falta de ejemplo concreto. No reescribe por
// su cuenta: señala, y quien escribe decide.
func AyudaChecklistHumanizador(texto string) AyudaRevision {
	normalizado := invNormalizar(texto)
	palabras := strings.Fields(texto)
	frases := invFrases(texto)

	var items []AyudaItemChecklist
	agregar := func(regla string, cumple bool, sugerencia string) {
		items = append(items, AyudaItemChecklist{Regla: regla, Cumple: cumple, Sugerencia: sugerencia})
	}

	agregar("sin muletillas de plantilla («en conclusión», «cabe mencionar»…)",
		!invContieneAlguno(normalizado, invMuletillasIA...),
		"quita la muletilla y di la idea directa, como se la contarías a un vecino")

	agregar("sin presentarse como modelo de lenguaje",
		!invContieneAlguno(normalizado, "como modelo de lenguaje", "como ia,", "como inteligencia artificial"),
		"borra la presentación de robot; entra directo al tema")

	fraseLarga := false
	for _, f := range frases {
		if len(strings.Fields(f)) > 35 {
			fraseLarga = true
			break
		}
	}
	agregar("frases de máximo 35 palabras", !fraseLarga,
		"parte la frase larga en dos; una idea por frase se entiende mejor")

	agregar("exclamaciones con medida (máximo 2)",
		strings.Count(texto, "!") <= 2,
		"deja una exclamación donde de verdad importe y quita las demás")

	gritos := 0
	for _, p := range palabras {
		limpia := strings.Trim(p, ".,;:()¡!¿?\"'")
		if len([]rune(limpia)) > 3 && limpia == strings.ToUpper(limpia) && limpia != strings.ToLower(limpia) {
			gritos++
		}
	}
	agregar("sin gritos en MAYÚSCULA sostenida", gritos <= 2,
		"pasa las mayúsculas a minúscula; el énfasis se hace con la idea, no gritando")

	agregar("inicios de frase variados", !invIniciosRepetidos(frases),
		"varía cómo empieza cada frase; tres seguidas iguales suenan a plantilla")

	tieneEjemplo := invContieneAlguno(normalizado, "por ejemplo", "en la finca", "en tu caso") ||
		strings.ContainsAny(texto, "0123456789")
	agregar("ejemplo concreto o dato con número (en textos largos)",
		len(palabras) < 40 || tieneEjemplo,
		"agrega un ejemplo concreto o un número real; lo abstracto solo no convence")

	mezclaTrato := strings.Contains(normalizado, " usted ") &&
		invContieneAlguno(normalizado, " tu ", " tienes ", " quieres ", " puedes ")
	agregar("trato consistente (tú o usted, no mezclados)", !mezclaTrato,
		"escoge tú o usted y manténlo en todo el texto")

	lineasLista := 0
	lineas := strings.Split(texto, "\n")
	for _, l := range lineas {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "- ") || strings.HasPrefix(l, "* ") || strings.HasPrefix(l, "• ") {
			lineasLista++
		}
	}
	agregar("listas sin abusar (menos de la mitad del texto)",
		len(lineas) == 0 || lineasLista*2 <= len(lineas),
		"convierte parte de la lista en frases corridas; todo en viñetas suena a informe de robot")

	cumplidas := 0
	for _, item := range items {
		if item.Cumple {
			cumplidas++
		}
	}
	puntaje := 0
	if len(items) > 0 {
		puntaje = cumplidas * 100 / len(items)
	}
	return AyudaRevision{Items: items, Puntaje: puntaje}
}

func invFrases(texto string) []string {
	var frases []string
	for _, parte := range strings.FieldsFunc(texto, func(r rune) bool {
		return r == '.' || r == '!' || r == '?' || r == ';' || r == '\n'
	}) {
		if strings.TrimSpace(parte) != "" {
			frases = append(frases, strings.TrimSpace(parte))
		}
	}
	return frases
}

func invIniciosRepetidos(frases []string) bool {
	if len(frases) < 3 {
		return false
	}
	inicio := func(f string) string {
		campos := strings.Fields(invNormalizar(f))
		if len(campos) == 0 {
			return ""
		}
		return campos[0]
	}
	for i := 0; i+2 < len(frases); i++ {
		if inicio(frases[i]) != "" &&
			inicio(frases[i]) == inicio(frases[i+1]) &&
			inicio(frases[i]) == inicio(frases[i+2]) {
			return true
		}
	}
	return false
}

// AyudaHumanizarSugerencias devuelve solo las correcciones pendientes,
// en lenguaje llano, para aplicarlas una a una.
func AyudaHumanizarSugerencias(texto string) []string {
	var sugerencias []string
	for _, item := range AyudaChecklistHumanizador(texto).Items {
		if !item.Cumple {
			sugerencias = append(sugerencias, item.Sugerencia)
		}
	}
	return sugerencias
}

// ---------------------------------------------------------------------------
// Qué modelo cabe según la RAM
// ---------------------------------------------------------------------------

// AyudaModelo describe una clase de tamaño de modelo local que cabe en
// cierta RAM. Son clases de tamaño, no promesas de un modelo concreto.
type AyudaModelo struct {
	Clase          string // por ejemplo "1-3B Q4"
	ParametrosMinB float64
	ParametrosMaxB float64
	Cuantizacion   string
	RAMMinimaGB    float64
	Nota           string
}

var invClasesModelo = []AyudaModelo{
	{"0.5-1B Q4", 0.5, 1, "Q4", 2, "para equipos muy justos: tareas cortas, clasificación y respuestas breves"},
	{"1-3B Q4", 1, 3, "Q4", 4, "el punto dulce de un portátil modesto: chat básico y resúmenes cortos sin internet"},
	{"3-8B Q4", 3, 8, "Q4", 8, "uso general cómodo en un equipo de 8 GB, dejando aire al sistema"},
	{"8-14B Q4/Q5", 8, 14, "Q4/Q5", 16, "razonamiento y redacción decentes en 16 GB"},
	{"14-32B Q4", 14, 32, "Q4", 32, "equipo fuerte o estación de trabajo; ya compite con nube pequeña"},
	{"32-70B Q4", 32, 70, "Q4", 64, "solo equipos con mucha RAM; para la mayoría, la nube sale más barata"},
}

// AyudaModelosQueCaben lista las clases de modelo que caben en la RAM dada.
func AyudaModelosQueCaben(ramGB float64) []AyudaModelo {
	var caben []AyudaModelo
	for _, m := range invClasesModelo {
		if ramGB >= m.RAMMinimaGB {
			caben = append(caben, m)
		}
	}
	return caben
}

// AyudaModeloSegunRAM recomienda la clase más grande que cabe con holgura.
// Si ni la más pequeña cabe, lo dice en la nota en vez de prometer magia.
func AyudaModeloSegunRAM(ramGB float64) AyudaModelo {
	caben := AyudaModelosQueCaben(ramGB)
	if len(caben) == 0 {
		return AyudaModelo{
			Clase: "ninguno local",
			Nota: fmt.Sprintf("con %.1f GB de RAM no cabe un modelo local útil; "+
				"usa funciones offline sin modelo o un modelo en la nube con costo estimado antes de gastar", ramGB),
		}
	}
	return caben[len(caben)-1]
}

// AyudaEstimarRAMModelo estima la RAM de un modelo: pesos según
// parámetros y bits por peso, más 20 % de contexto/sobrecarga y 0.5 GB
// del programa que lo corre. Es estimación para decidir, no medición.
func AyudaEstimarRAMModelo(parametrosMilesMillones float64, bitsPorPeso int) float64 {
	if parametrosMilesMillones <= 0 || bitsPorPeso <= 0 {
		return 0
	}
	pesosGB := parametrosMilesMillones * float64(bitsPorPeso) / 8
	return pesosGB*1.2 + 0.5
}

// ---------------------------------------------------------------------------
// Ficha de conector: licencia / costo / local-nube / offline
// ---------------------------------------------------------------------------

// AyudaFichaConector es la ficha que todo conector debe declarar antes
// de conectarse: licencia, costo, dónde vive y si funciona offline.
type AyudaFichaConector struct {
	Nombre         string
	Licencia       string // por ejemplo MIT, Apache-2.0, propietaria, desconocida
	Costo          string // por ejemplo gratis, US$0.01 por consulta, suscripción
	Ubicacion      string // local, nube o hibrido
	Offline        bool   // funciona sin internet
	RequiereCuenta bool
	Notas          string
}

// AyudaValidarFichaConector devuelve los problemas de la ficha (lista
// vacía = ficha completa y coherente). No inventa datos que falten:
// los señala para que se completen antes de conectar nada.
func AyudaValidarFichaConector(ficha AyudaFichaConector) []string {
	var problemas []string
	if strings.TrimSpace(ficha.Nombre) == "" {
		problemas = append(problemas, "falta el nombre del conector")
	}
	licencia := invNormalizar(ficha.Licencia)
	if licencia == "" || licencia == "desconocida" || licencia == "desconocido" {
		problemas = append(problemas, "licencia desconocida: verificar código, pesos y datos antes de adoptar")
	}
	if strings.TrimSpace(ficha.Costo) == "" {
		problemas = append(problemas, "costo sin declarar: decir gratis o el precio antes de conectar")
	}
	ubicacion := invNormalizar(ficha.Ubicacion)
	switch ubicacion {
	case "local", "nube", "hibrido":
	default:
		problemas = append(problemas, "ubicación sin declarar: debe ser local, nube o hibrido")
	}
	if ubicacion == "nube" && ficha.Offline {
		problemas = append(problemas, "contradicción: un conector solo-nube no puede funcionar offline (salvo caché declarada en notas)")
	}
	if ubicacion == "local" && ficha.RequiereCuenta {
		problemas = append(problemas, "revisar: un conector local que exige cuenta puede estar llamando a la nube")
	}
	return problemas
}

// AyudaFichaConectorCompleta dice si la ficha pasa la validación.
func AyudaFichaConectorCompleta(ficha AyudaFichaConector) bool {
	return len(AyudaValidarFichaConector(ficha)) == 0
}

// AyudaFormatearFichaConector deja la ficha en Markdown legible, con los
// problemas al final si los hay (no se esconden).
func AyudaFormatearFichaConector(ficha AyudaFichaConector) string {
	offline := "no"
	if ficha.Offline {
		offline = "sí"
	}
	cuenta := "no"
	if ficha.RequiereCuenta {
		cuenta = "sí"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "### Conector: %s\n\n", strings.TrimSpace(ficha.Nombre))
	fmt.Fprintf(&b, "- Licencia: %s\n", invValorOFalta(ficha.Licencia))
	fmt.Fprintf(&b, "- Costo: %s\n", invValorOFalta(ficha.Costo))
	fmt.Fprintf(&b, "- Ubicación: %s\n", invValorOFalta(ficha.Ubicacion))
	fmt.Fprintf(&b, "- Funciona offline: %s\n", offline)
	fmt.Fprintf(&b, "- Requiere cuenta: %s\n", cuenta)
	if strings.TrimSpace(ficha.Notas) != "" {
		fmt.Fprintf(&b, "- Notas: %s\n", strings.TrimSpace(ficha.Notas))
	}
	if problemas := AyudaValidarFichaConector(ficha); len(problemas) > 0 {
		b.WriteString("\nProblemas por resolver antes de conectar:\n")
		for _, p := range problemas {
			fmt.Fprintf(&b, "- %s\n", p)
		}
	}
	return strings.TrimSpace(b.String()) + "\n"
}

func invValorOFalta(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(sin declarar)"
	}
	return strings.TrimSpace(s)
}
