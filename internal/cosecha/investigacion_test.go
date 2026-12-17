package cosecha

import (
	"strings"
	"testing"
)

func TestInvestigacionPlanificarProfunda(t *testing.T) {
	plan, err := InvestigacionPlanificar("¿Sirve el biochar en café?", InvestigacionOpciones{
		Profundidad:         "profunda",
		PresupuestoUSD:      1.0,
		CostoPorConsultaUSD: 0.01,
	})
	if err != nil {
		t.Fatalf("planificar: %v", err)
	}
	if len(plan.Subpreguntas) != 8 {
		t.Fatalf("profunda debe dar 8 subpreguntas, dio %d", len(plan.Subpreguntas))
	}
	tipos := map[string]bool{}
	for i, s := range plan.Subpreguntas {
		if s.ID != i+1 || s.Texto == "" || s.Consulta == "" {
			t.Fatalf("subpregunta incompleta: %+v", s)
		}
		if !strings.Contains(s.Texto, "biochar") {
			t.Fatalf("subpregunta sin tema: %q", s.Texto)
		}
		tipos[s.Tipo] = true
	}
	for _, tipo := range []string{"evidencia", "contraejemplo", "costo", "datos-locales"} {
		if !tipos[tipo] {
			t.Fatalf("falta subpregunta tipo %s", tipo)
		}
	}
	if len(plan.Huecos) == 0 {
		t.Fatal("el plan debe declarar huecos desde el inicio")
	}
	if len(plan.SegundaBusqueda) != len(plan.Huecos)+2 {
		t.Fatalf("segunda búsqueda: %d consultas para %d huecos", len(plan.SegundaBusqueda), len(plan.Huecos))
	}
	esperadas := len(plan.Subpreguntas) + len(plan.SegundaBusqueda)
	if plan.Costo.Consultas != esperadas {
		t.Fatalf("consultas %d, esperadas %d", plan.Costo.Consultas, esperadas)
	}
	if plan.Costo.TokensEstimados != esperadas*4000 {
		t.Fatalf("tokens %d", plan.Costo.TokensEstimados)
	}
	if plan.Costo.CostoUSD <= 0 || plan.Costo.RequiereConfirmacion {
		t.Fatalf("dentro de presupuesto no debe pedir confirmación: %+v", plan.Costo)
	}
	mensaje, autorizado := InvestigacionCostoAntesDeGastar(plan, 1.0)
	if !autorizado || !strings.Contains(mensaje, "Antes de gastar") {
		t.Fatalf("puerta de gasto: autorizado=%v mensaje=%q", autorizado, mensaje)
	}
}

func TestInvestigacionPlanificarErroresYLimites(t *testing.T) {
	if _, err := InvestigacionPlanificar("  ¿? ", InvestigacionOpciones{}); err == nil {
		t.Fatal("pregunta vacía debe dar error")
	}
	plan, err := InvestigacionPlanificar("riego por goteo", InvestigacionOpciones{MaxSubpreguntas: 99})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Subpreguntas) != 8 {
		t.Fatalf("MaxSubpreguntas debe recortarse a 8, dio %d", len(plan.Subpreguntas))
	}
	rapida, _ := InvestigacionPlanificar("riego por goteo", InvestigacionOpciones{Profundidad: "rapida"})
	if len(rapida.Subpreguntas) != 4 {
		t.Fatalf("rapida debe dar 4, dio %d", len(rapida.Subpreguntas))
	}
}

func TestInvestigacionCostoAntesDeGastarPuertas(t *testing.T) {
	// Sin precio configurado: no se inventa precio ni se autoriza.
	sinPrecio, _ := InvestigacionPlanificar("biochar en café", InvestigacionOpciones{})
	if sinPrecio.Costo.CostoUSD != 0 || !sinPrecio.Costo.RequiereConfirmacion {
		t.Fatalf("sin precio: %+v", sinPrecio.Costo)
	}
	if _, autorizado := InvestigacionCostoAntesDeGastar(sinPrecio, 100); autorizado {
		t.Fatal("sin precio configurado nunca debe autorizar")
	}
	// Con precio pero sin presupuesto: confirmación expresa.
	sinPresupuesto, _ := InvestigacionPlanificar("biochar en café",
		InvestigacionOpciones{CostoPorConsultaUSD: 0.05})
	if !sinPresupuesto.Costo.RequiereConfirmacion {
		t.Fatalf("sin presupuesto debe pedir confirmación: %+v", sinPresupuesto.Costo)
	}
	if _, autorizado := InvestigacionCostoAntesDeGastar(sinPresupuesto, 0); autorizado {
		t.Fatal("sin presupuesto no debe autorizar")
	}
	// Por encima del presupuesto: tampoco.
	if _, autorizado := InvestigacionCostoAntesDeGastar(sinPresupuesto, 0.01); autorizado {
		t.Fatal("por encima del presupuesto no debe autorizar")
	}
	mensaje, _ := InvestigacionCostoAntesDeGastar(sinPresupuesto, 0)
	if !strings.Contains(mensaje, "confirmación expresa") {
		t.Fatalf("mensaje debe pedir confirmación: %q", mensaje)
	}
}

func TestInvestigacionEvidenciaEtiquetas(t *testing.T) {
	casos := []struct {
		fuente     string
		verificado bool
		base       string
		esperada   InvestigacionEtiqueta
	}{
		{"Cenicafé 2024", true, "", InvestigacionHecho},
		{"Cenicafé 2024", false, "", InvestigacionReporte},
		{"", false, "tres ensayos con igual resultado", InvestigacionInferencia},
		{"", false, "", InvestigacionDesconocido},
		{"  ", true, "", InvestigacionDesconocido},
	}
	for _, c := range casos {
		if got := InvestigacionEtiquetar(c.fuente, c.verificado, c.base); got != c.esperada {
			t.Fatalf("Etiquetar(%q,%v,%q)=%s, esperaba %s", c.fuente, c.verificado, c.base, got, c.esperada)
		}
	}
	if err := InvestigacionValidarEvidencia(InvestigacionEvidencia{
		Texto: "sube 20 %", Etiqueta: InvestigacionHecho,
	}); err == nil {
		t.Fatal("hecho sin fuente debe ser inválido")
	}
	if err := InvestigacionValidarEvidencia(InvestigacionEvidencia{
		Texto: "sube 20 %", Etiqueta: InvestigacionHecho, Fuente: "ensayo X 2025",
	}); err != nil {
		t.Fatalf("hecho con fuente debe valer: %v", err)
	}
	// Sanear baja la etiqueta, nunca inventa la fuente.
	saneada := InvestigacionSanearEvidencia(InvestigacionEvidencia{
		Texto: "sube 20 %", Etiqueta: InvestigacionHecho,
	})
	if saneada.Etiqueta != InvestigacionDesconocido || saneada.Fuente != "" {
		t.Fatalf("saneada debe bajar a desconocido sin fuente inventada: %+v", saneada)
	}
	resumen := InvestigacionResumenEvidencia([]InvestigacionEvidencia{
		{Texto: "a", Etiqueta: InvestigacionHecho, Fuente: "F1"},
		{Texto: "b", Etiqueta: InvestigacionHecho}, // sin fuente: cuenta desconocido
		{Texto: "c", Etiqueta: InvestigacionInferencia, Base: "a y b"},
	})
	if resumen[InvestigacionHecho] != 1 || resumen[InvestigacionDesconocido] != 1 ||
		resumen[InvestigacionInferencia] != 1 {
		t.Fatalf("resumen: %v", resumen)
	}
	if linea := InvestigacionFormatearEvidencia(InvestigacionEvidencia{
		Texto: "dato", Etiqueta: InvestigacionReporte, Fuente: "entidad Y",
	}); !strings.Contains(linea, "[reporte]") || !strings.Contains(linea, "entidad Y") {
		t.Fatalf("formato evidencia: %q", linea)
	}
}

func TestInvestigacionHuecosYSegundaBusqueda(t *testing.T) {
	plan, _ := InvestigacionPlanificar("biochar en café", InvestigacionOpciones{})
	if huecos := InvestigacionHuecosDetectar(plan, nil); len(huecos) != 1 {
		t.Fatalf("sin evidencia debe declarar el hueco total: %v", huecos)
	}
	huecos := InvestigacionHuecosDetectar(plan, []InvestigacionEvidencia{
		{Texto: "un productor dice que le fue bien", Etiqueta: InvestigacionReporte, Fuente: "testimonio"},
		{Texto: "dosis óptima en ladera", Etiqueta: InvestigacionDesconocido},
	})
	union := strings.Join(huecos, " | ")
	for _, fragmento := range []string{"ningún hecho", "cobertura incompleta", "desconocido sin resolver", "contraejemplo"} {
		if !strings.Contains(union, fragmento) {
			t.Fatalf("huecos sin %q: %v", fragmento, huecos)
		}
	}
	consultas := InvestigacionSegundaBusqueda("biochar", []string{"dosis en ladera", " "})
	if len(consultas) != 3 || !strings.Contains(consultas[0], "dosis en ladera") {
		t.Fatalf("segunda búsqueda: %v", consultas)
	}
}

func TestInvestigacionPerspectivasYSeccionesSinInventar(t *testing.T) {
	perspectivas := InvestigacionPerspectivas("biochar en café")
	if len(perspectivas) != 6 {
		t.Fatalf("deben ser 6 perspectivas, hay %d", len(perspectivas))
	}
	roles := []string{"productor", "agronomo", "clima", "mercado", "suelo", "sanidad"}
	for i, rol := range roles {
		if perspectivas[i].Rol != rol {
			t.Fatalf("rol %d = %s, esperaba %s", i, perspectivas[i].Rol, rol)
		}
		if len(perspectivas[i].Preguntas) < 3 {
			t.Fatalf("rol %s con pocas preguntas", rol)
		}
		for _, q := range perspectivas[i].Preguntas {
			if !strings.Contains(q, "biochar") {
				t.Fatalf("pregunta sin tema (%s): %q", rol, q)
			}
		}
	}
	secciones := InvestigacionArmarSecciones(perspectivas, map[string][]InvestigacionEvidencia{
		"suelo": {
			{Texto: "subió la materia orgánica", Etiqueta: InvestigacionReporte, Fuente: "análisis de suelo 2025"},
			{Texto: "afirmación sin fuente", Etiqueta: InvestigacionHecho}, // debe bajar a desconocido
		},
	})
	informe := InvestigacionFormatearInforme("Biochar en café", secciones)
	if !strings.Contains(informe, "análisis de suelo 2025") {
		t.Fatal("el informe debe citar la fuente de la sección suelo")
	}
	if !strings.Contains(informe, "[desconocido] afirmación sin fuente") {
		t.Fatal("hecho sin fuente debe aparecer como desconocido, no como hecho")
	}
	if strings.Count(informe, "Sin fuentes verificadas todavía") != 5 {
		t.Fatalf("5 secciones sin fuente deben declararse hueco:\n%s", informe)
	}
	if !strings.Contains(informe, "Fuentes: ninguna todavía (hueco declarado)") {
		t.Fatal("sección sin fuentes debe declararlo")
	}
}

const invHTMLPrueba = `<!DOCTYPE html><html><head><title>Precios &amp; caf&eacute;</title>
<style>.x{color:red}</style><script>alert("secreto")</script></head>
<body><h1>Precios del caf&eacute;</h1><p>Hoy el kilo est&aacute; a 12.000 pesos.</p>
<a href="/comprar">Comprar ahora</a>
<a href="/ayuda" aria-label="Ir a la ayuda"></a>
<button type="button">Calcular <b>total</b></button>
<form><input type="hidden" name="token" value="xyz">
<input type="text" name="cantidad" placeholder="Cantidad en kilos">
<input type="submit" value="Enviar pedido"></form>
</body></html>`

func TestNavegadorParsearHTMLAccesible(t *testing.T) {
	pagina := NavegadorParsearHTML(invHTMLPrueba)
	if pagina.Titulo != "Precios & café" {
		t.Fatalf("título: %q", pagina.Titulo)
	}
	if !strings.Contains(pagina.TextoVisible, "Hoy el kilo está a 12.000 pesos.") {
		t.Fatalf("texto visible: %q", pagina.TextoVisible)
	}
	if strings.Contains(pagina.TextoVisible, "secreto") || strings.Contains(pagina.TextoVisible, "color:red") {
		t.Fatal("script/style no deben salir en el texto visible")
	}
	// 2 enlaces + 1 botón + 1 campo + 1 botón submit; el hidden no cuenta.
	if len(pagina.Elementos) != 5 {
		t.Fatalf("elementos: %+v", pagina.Elementos)
	}
	for i, e := range pagina.Elementos {
		if e.Numero != i+1 {
			t.Fatalf("numeración rota: %+v", pagina.Elementos)
		}
	}
	if pagina.Elementos[0].Tipo != "enlace" || pagina.Elementos[0].Destino != "/comprar" {
		t.Fatalf("primer elemento: %+v", pagina.Elementos[0])
	}
	if pagina.Elementos[1].Texto != "Ir a la ayuda" {
		t.Fatalf("aria-label debe ser el texto accesible: %+v", pagina.Elementos[1])
	}
	if pagina.Elementos[2].Tipo != "boton" || pagina.Elementos[2].Texto != "Calcular total" {
		t.Fatalf("botón: %+v", pagina.Elementos[2])
	}
	if pagina.Elementos[3].Tipo != "campo" || pagina.Elementos[3].Texto != "Cantidad en kilos" {
		t.Fatalf("campo: %+v", pagina.Elementos[3])
	}
	if pagina.Elementos[4].Tipo != "boton" || pagina.Elementos[4].Texto != "Enviar pedido" {
		t.Fatalf("submit: %+v", pagina.Elementos[4])
	}
	if pagina.Pausa.RequierePausa {
		t.Fatalf("esta página no debe pausar: %+v", pagina.Pausa)
	}
	listado := NavegadorListarAccesibilidad(pagina)
	for _, fragmento := range []string{"[1] enlace: Comprar ahora -> /comprar", "[4] campo (text): Cantidad en kilos"} {
		if !strings.Contains(listado, fragmento) {
			t.Fatalf("listado sin %q:\n%s", fragmento, listado)
		}
	}
	if e, ok := NavegadorElementoPorNumero(pagina, 3); !ok || e.Texto != "Calcular total" {
		t.Fatalf("elemento 3: %+v ok=%v", e, ok)
	}
	if _, ok := NavegadorElementoPorNumero(pagina, 99); ok {
		t.Fatal("número inexistente no debe encontrar elemento")
	}
}

func TestNavegadorPausaLoginYCaptcha(t *testing.T) {
	login := NavegadorParsearHTML(`<html><body><h1>Entra a tu cuenta</h1>
		<input type="email" name="correo"><input type="password" name="clave">
		<button>Ingresar</button></body></html>`)
	if !login.Pausa.RequierePausa || login.Pausa.Motivo != "login" {
		t.Fatalf("login debe pausar: %+v", login.Pausa)
	}
	captcha := NavegadorParsearHTML(`<html><body><p>Verifica que eres humano</p>
		<div class="g-recaptcha"></div><input type="password" name="clave"></body></html>`)
	if !captcha.Pausa.RequierePausa || captcha.Pausa.Motivo != "captcha" {
		t.Fatalf("captcha manda sobre login: %+v", captcha.Pausa)
	}
	if !strings.Contains(captcha.Pausa.Mensaje, "no lo resuelve ni lo evade") {
		t.Fatalf("mensaje captcha: %q", captcha.Pausa.Mensaje)
	}
	// Sin stealth: identificación honesta y política escrita.
	if ua := NavegadorUserAgent(""); !strings.Contains(ua, "Chase/") || !strings.Contains(ua, "sin stealth") {
		t.Fatalf("user agent: %q", ua)
	}
	if politica := NavegadorPoliticaSinStealth(); !strings.Contains(politica, "no finge") ||
		!strings.Contains(politica, "CAPTCHA") {
		t.Fatalf("política: %q", politica)
	}
	vacia := NavegadorParsearHTML("<html><body><p>Solo texto.</p></body></html>")
	if listado := NavegadorListarAccesibilidad(vacia); !strings.Contains(listado, "Sin enlaces") {
		t.Fatalf("página sin elementos: %q", listado)
	}
}

func TestClaseGuionRolesYFases(t *testing.T) {
	if _, err := ClaseCrearGuion(" ", ""); err == nil {
		t.Fatal("tema vacío debe dar error")
	}
	guion, err := ClaseCrearGuion("fertilización del café", "")
	if err != nil {
		t.Fatal(err)
	}
	if guion.Nivel != "principiante" || len(guion.Roles) != 3 {
		t.Fatalf("guion: %+v", guion)
	}
	roles := map[string]bool{}
	for _, r := range guion.Roles {
		roles[r.Nombre] = true
	}
	for _, rol := range []string{"docente", "estudiante", "evaluador"} {
		if !roles[rol] {
			t.Fatalf("falta rol %s", rol)
		}
	}
	fases := []string{}
	for _, b := range guion.Bloques {
		fases = append(fases, b.Fase)
	}
	esperadas := "explica,pregunta,explica,pregunta,evalua"
	if strings.Join(fases, ",") != esperadas {
		t.Fatalf("fases %v, esperaba %s", fases, esperadas)
	}
	texto := ClaseFormatearGuion(guion)
	for _, fragmento := range []string{"fertilización del café", "[evalua]", "docente"} {
		if !strings.Contains(texto, fragmento) {
			t.Fatalf("guion formateado sin %q", fragmento)
		}
	}
	if preguntas := ClasePreguntas("riego"); len(preguntas) != 3 {
		t.Fatalf("preguntas: %v", preguntas)
	}
}

func TestClaseEvaluar(t *testing.T) {
	resultado := ClaseEvaluar(
		[]string{
			"La fertilización aporta nutrientes que la planta necesita para producir",
			"no sé",
			"",
		},
		[]string{
			"aporta nutrientes a la planta",
			"se hace según análisis de suelo",
			"el primer paso es el análisis de suelo",
		},
	)
	if resultado.Total != 3 || resultado.Aciertos != 1 || resultado.NotaPorcentaje != 33 {
		t.Fatalf("resultado: %+v", resultado)
	}
	if !strings.Contains(resultado.Retroalimentacion[2], "sin respuesta") {
		t.Fatalf("retroalimentación: %v", resultado.Retroalimentacion)
	}
	perfecto := ClaseEvaluar([]string{"según el ANALISIS de suelo"}, []string{"análisis de suelo"})
	if perfecto.Aciertos != 1 || perfecto.NotaPorcentaje != 100 {
		t.Fatalf("tildes y mayúsculas no deben romper: %+v", perfecto)
	}
}

func TestAyudaOfflineYBusqueda(t *testing.T) {
	temas := AyudaTemas()
	if len(temas) < 6 {
		t.Fatalf("temas de ayuda: %v", temas)
	}
	texto := AyudaTextoOffline()
	for _, fragmento := range []string{"sin internet", "CAPTCHA", "hecho", "RAM"} {
		if !strings.Contains(texto, fragmento) {
			t.Fatalf("ayuda offline sin %q", fragmento)
		}
	}
	if seccion, ok := AyudaBuscar("captcha"); !ok || !strings.Contains(seccion, "Navegador") {
		t.Fatalf("buscar captcha: ok=%v %q", ok, seccion)
	}
	if seccion, ok := AyudaBuscar("modelo local"); !ok || !strings.Contains(seccion, "RAM") {
		t.Fatalf("buscar modelo: ok=%v %q", ok, seccion)
	}
	if _, ok := AyudaBuscar("xqzwkj"); ok {
		t.Fatal("consulta sin coincidencia debe devolver false, no inventar")
	}
	if _, ok := AyudaBuscar(""); ok {
		t.Fatal("consulta vacía debe devolver false")
	}
}

func TestAyudaChecklistHumanizador(t *testing.T) {
	robot := "En conclusión, es importante destacar que en el mundo actual " +
		"este tema juega un papel crucial. ¡Es increíble! ¡Es asombroso! ¡Es único! " +
		"TODO ESTO ES MUY IMPORTANTE PARA TODOS NOSOTROS SIEMPRE."
	revision := AyudaChecklistHumanizador(robot)
	if revision.Puntaje >= 100 {
		t.Fatalf("texto de plantilla no debe sacar 100: %+v", revision)
	}
	sugerencias := AyudaHumanizarSugerencias(robot)
	if len(sugerencias) == 0 {
		t.Fatal("debe haber sugerencias para el texto robot")
	}
	union := strings.Join(sugerencias, " | ")
	if !strings.Contains(union, "muletilla") {
		t.Fatalf("debe señalar las muletillas: %v", sugerencias)
	}
	natural := "El café respondió bien este año. Por ejemplo, en la finca de don Pedro " +
		"la cosecha subió de 90 a 110 arrobas con la misma fertilización. " +
		"La clave fue aplicar después de la lluvia, no antes."
	revisionNatural := AyudaChecklistHumanizador(natural)
	if revisionNatural.Puntaje != 100 {
		t.Fatalf("texto natural debe sacar 100, sacó %d: %+v", revisionNatural.Puntaje, revisionNatural.Items)
	}
	if s := AyudaHumanizarSugerencias(natural); len(s) != 0 {
		t.Fatalf("sin sugerencias para texto natural: %v", s)
	}
}

func TestAyudaModeloSegunRAM(t *testing.T) {
	if m := AyudaModeloSegunRAM(1); m.Clase != "ninguno local" {
		t.Fatalf("1 GB no cabe modelo local: %+v", m)
	}
	if m := AyudaModeloSegunRAM(4); m.Clase != "1-3B Q4" {
		t.Fatalf("4 GB: %+v", m)
	}
	if m := AyudaModeloSegunRAM(8); m.Clase != "3-8B Q4" {
		t.Fatalf("8 GB: %+v", m)
	}
	if m := AyudaModeloSegunRAM(16); m.Clase != "8-14B Q4/Q5" {
		t.Fatalf("16 GB: %+v", m)
	}
	if caben := AyudaModelosQueCaben(16); len(caben) != 4 {
		t.Fatalf("en 16 GB caben 4 clases, hay %d", len(caben))
	}
	// 8B en Q4: 8*4/8=4 GB de pesos, +20 % y 0.5 del programa = 5.3 GB.
	if ram := AyudaEstimarRAMModelo(8, 4); ram < 5.29 || ram > 5.31 {
		t.Fatalf("estimación 8B Q4: %f", ram)
	}
	if ram := AyudaEstimarRAMModelo(0, 4); ram != 0 {
		t.Fatalf("sin parámetros no hay estimación: %f", ram)
	}
	// La estimación debe ser coherente con la clase recomendada para 8 GB.
	if AyudaEstimarRAMModelo(8, 4) > 8 {
		t.Fatal("un 8B Q4 debe caber en 8 GB según la estimación")
	}
}

func TestAyudaFichaConector(t *testing.T) {
	buena := AyudaFichaConector{
		Nombre: "lector de PDF local", Licencia: "MIT", Costo: "gratis",
		Ubicacion: "local", Offline: true,
	}
	if !AyudaFichaConectorCompleta(buena) {
		t.Fatalf("ficha buena marcada incompleta: %v", AyudaValidarFichaConector(buena))
	}
	mala := AyudaFichaConector{Nombre: "servicio X", Ubicacion: "nube", Offline: true}
	problemas := AyudaValidarFichaConector(mala)
	union := strings.Join(problemas, " | ")
	for _, fragmento := range []string{"licencia desconocida", "costo sin declarar", "contradicción"} {
		if !strings.Contains(union, fragmento) {
			t.Fatalf("problemas sin %q: %v", fragmento, problemas)
		}
	}
	texto := AyudaFormatearFichaConector(mala)
	for _, fragmento := range []string{"servicio X", "(sin declarar)", "Problemas por resolver"} {
		if !strings.Contains(texto, fragmento) {
			t.Fatalf("ficha formateada sin %q:\n%s", fragmento, texto)
		}
	}
	if textoBuena := AyudaFormatearFichaConector(buena); !strings.Contains(textoBuena, "Funciona offline: sí") ||
		strings.Contains(textoBuena, "Problemas") {
		t.Fatalf("ficha buena formateada:\n%s", textoBuena)
	}
}
