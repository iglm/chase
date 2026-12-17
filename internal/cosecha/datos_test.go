package cosecha

import (
	"math"
	"strings"
	"testing"
	"time"
)

func etiquetasPrueba() SerieEtiquetas {
	return SerieEtiquetas{Lote: "Lote 3", Sensor: "pluviometro-01",
		Variable: "lluvia", Unidad: "mm", Fuente: "sensor"}
}

func dia(d int) time.Time {
	return time.Date(2026, 12, d, 6, 0, 0, 0, time.UTC)
}

func seriePrueba(t *testing.T) SerieCampo {
	t.Helper()
	// Día 2 es hueco; día 4 es un cero real. Promedio correcto: (10+20+0)/3=10.
	s, err := SerieNueva(etiquetasPrueba(), []SeriePunto{
		{Tiempo: dia(3), Valor: 20, Presente: true},
		{Tiempo: dia(1), Valor: 10, Presente: true},
		{Tiempo: dia(2), Valor: 999, Presente: false},
		{Tiempo: dia(4), Valor: 0, Presente: true},
	})
	if err != nil {
		t.Fatalf("SerieNueva: %v", err)
	}
	return s
}

func TestSerieNuevaOrdenaYValida(t *testing.T) {
	s := seriePrueba(t)
	if !s.Puntos[0].Tiempo.Equal(dia(1)) || !s.Puntos[3].Tiempo.Equal(dia(4)) {
		t.Fatalf("no quedó ordenada: %+v", s.Puntos)
	}
	if s.Puntos[1].Presente || s.Puntos[1].Valor != 0 {
		t.Fatalf("hueco no normalizado: %+v", s.Puntos[1])
	}
	if _, err := SerieNueva(SerieEtiquetas{Lote: "x"}, nil); err == nil {
		t.Fatal("etiquetas incompletas debían fallar")
	}
	if _, err := SerieNueva(etiquetasPrueba(), []SeriePunto{
		{Tiempo: dia(1), Valor: 1, Presente: true},
		{Tiempo: dia(1), Valor: 2, Presente: true},
	}); err == nil {
		t.Fatal("tiempo duplicado debía fallar")
	}
	if _, err := SerieNueva(etiquetasPrueba(), []SeriePunto{
		{Tiempo: dia(1), Valor: math.NaN(), Presente: true},
	}); err == nil {
		t.Fatal("NaN presente debía fallar")
	}
}

func TestSerieHuecoNoEsCero(t *testing.T) {
	s := seriePrueba(t)
	buenas, total, fraccion := SerieCobertura(s)
	if buenas != 3 || total != 4 || fraccion != 0.75 {
		t.Fatalf("cobertura = %d/%d %v", buenas, total, fraccion)
	}
	if huecos := SerieHuecos(s); len(huecos) != 1 || !huecos[0].Equal(dia(2)) {
		t.Fatalf("huecos = %v", huecos)
	}
	if _, ok := SerieValorEn(s, dia(2)); ok {
		t.Fatal("hueco devolvió valor")
	}
	if v, ok := SerieValorEn(s, dia(4)); !ok || v != 0 {
		t.Fatalf("cero real = %v,%v", v, ok)
	}
	if prom, ok := SeriePromedio(s); !ok || prom != 10 {
		t.Fatalf("promedio = %v,%v; el hueco se contó como cero o como 999", prom, ok)
	}
	if med, _ := SerieMediana(s); med != 10 {
		t.Fatalf("mediana = %v", med)
	}
	if mn, _ := SerieMinimo(s); mn != 0 {
		t.Fatalf("minimo = %v", mn)
	}
	if mx, _ := SerieMaximo(s); mx != 20 {
		t.Fatalf("maximo = %v", mx)
	}
}

func TestSerieEstadisticasMinimo(t *testing.T) {
	s := seriePrueba(t)
	e := SerieEstadisticas(s, 4) // solo hay 3 buenas
	if e.Suficiente || e.Buenas != 3 || e.Total != 4 || !math.IsNaN(e.Promedio) {
		t.Fatalf("debía ser insuficiente con NaN: %+v", e)
	}
	e = SerieEstadisticas(s, 3)
	if !e.Suficiente || e.Promedio != 10 || e.Mediana != 10 {
		t.Fatalf("estadisticas = %+v", e)
	}
	vacia, _ := SerieNueva(etiquetasPrueba(), nil)
	if _, ok := SeriePromedio(vacia); ok {
		t.Fatal("serie vacía dio promedio")
	}
}

func TestSerieMovilIgnoraHuecos(t *testing.T) {
	s := seriePrueba(t)
	movil := SerieMovil(s, 2, 1)
	if len(movil) != 4 {
		t.Fatalf("ventanas = %d", len(movil))
	}
	// Ventana día2: [10, hueco] -> promedio 10, buenas 1/2.
	if movil[1].Estadistica.Promedio != 10 || movil[1].Estadistica.Buenas != 1 ||
		movil[1].Estadistica.Total != 2 {
		t.Fatalf("ventana dia2 = %+v", movil[1].Estadistica)
	}
	// Ventana día4: [20, 0] -> promedio 10, mediana 10, min 0, max 20.
	e := movil[3].Estadistica
	if e.Promedio != 10 || e.Mediana != 10 || e.Minimo != 0 || e.Maximo != 20 {
		t.Fatalf("ventana dia4 = %+v", e)
	}
	// Con mínimo 2, la ventana del día2 no alcanza.
	if SerieMovil(s, 2, 2)[1].Estadistica.Suficiente {
		t.Fatal("ventana con 1 buena y mínimo 2 salió suficiente")
	}
	if SerieMovil(s, 0, 1) != nil {
		t.Fatal("ventana 0 debía dar nil")
	}
}

func TestSerieAlinearExactaYTolerancia(t *testing.T) {
	a := seriePrueba(t)
	b, err := SerieNueva(etiquetasPrueba(), []SeriePunto{
		{Tiempo: dia(2), Valor: 5, Presente: true},
		{Tiempo: dia(3), Valor: 0, Presente: false},
		{Tiempo: dia(5), Valor: 7, Presente: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	pares := SerieAlinear(a, b, 0)
	if len(pares) != 5 {
		t.Fatalf("pares exactos = %d: %+v", len(pares), pares)
	}
	// Día2: A hueco, B=5. Día3: A=20, B hueco. Día5: solo B.
	if pares[1].APresente || !pares[1].BPresente || pares[1].B != 5 {
		t.Fatalf("par dia2 = %+v", pares[1])
	}
	if !pares[2].APresente || pares[2].A != 20 || pares[2].BPresente {
		t.Fatalf("par dia3 = %+v", pares[2])
	}
	if pares[4].APresente || !pares[4].BPresente || pares[4].B != 7 {
		t.Fatalf("par dia5 = %+v", pares[4])
	}

	// Tolerancia: B corre 30 min; con 1h se empareja, con 10min no.
	c, _ := SerieNueva(etiquetasPrueba(), []SeriePunto{
		{Tiempo: dia(1).Add(30 * time.Minute), Valor: 11, Presente: true},
	})
	conTol := SerieAlinear(a, c, time.Hour)
	if len(conTol) != 4 || !conTol[0].BPresente || conTol[0].B != 11 {
		t.Fatalf("con tolerancia = %+v", conTol)
	}
	sinTol := SerieAlinear(a, c, 10*time.Minute)
	if len(sinTol) != 5 {
		t.Fatalf("sin tolerancia suficiente = %+v", sinTol)
	}
}

func TestSerieDispersaSoloExistentes(t *testing.T) {
	s := seriePrueba(t)
	d := SerieDispersaDesdeSerie(s)
	if len(d.Valores) != 3 {
		t.Fatalf("dispersa guardó %d valores, debía guardar solo los 3 existentes", len(d.Valores))
	}
	if _, ok := SerieDispersaObtener(d, dia(2)); ok {
		t.Fatal("el hueco apareció en la dispersa")
	}
	if v, ok := SerieDispersaObtener(d, dia(4)); !ok || v != 0 {
		t.Fatalf("cero real en dispersa = %v,%v", v, ok)
	}
	// Misma hora en otra zona = misma clave.
	bogota := time.FixedZone("COT", -5*3600)
	if v, ok := SerieDispersaObtener(d, dia(1).In(bogota)); !ok || v != 10 {
		t.Fatalf("clave por zona = %v,%v", v, ok)
	}
	if err := SerieDispersaPoner(&d, dia(2), 3); err != nil {
		t.Fatal(err)
	}
	if !SerieDispersaBorrar(&d, dia(2)) || SerieDispersaBorrar(&d, dia(2)) {
		t.Fatal("borrar dispersa falló")
	}
	deVuelta := SerieDispersaASerie(d)
	if len(deVuelta.Puntos) != 3 || deVuelta.Puntos[0].Valor != 10 {
		t.Fatalf("dispersa->serie = %+v", deVuelta.Puntos)
	}
	if compacta := SerieCompactar(s); len(compacta.Puntos) != 3 {
		t.Fatalf("compacta = %d puntos", len(compacta.Puntos))
	}
}

func TestSerieAgregar(t *testing.T) {
	s, _ := SerieNueva(etiquetasPrueba(), nil)
	if err := SerieAgregar(&s, SeriePunto{Tiempo: dia(2), Valor: 1, Presente: true}); err != nil {
		t.Fatal(err)
	}
	if err := SerieAgregar(&s, SeriePunto{Tiempo: dia(1), Valor: 2, Presente: true}); err != nil {
		t.Fatal(err)
	}
	if err := SerieAgregar(&s, SeriePunto{Tiempo: dia(1), Valor: 3, Presente: true}); err == nil {
		t.Fatal("agregar duplicado debía fallar")
	}
	if len(s.Puntos) != 2 || s.Puntos[0].Valor != 2 {
		t.Fatalf("serie tras agregar = %+v", s.Puntos)
	}
}

func TestNotaPlantillaVisitaYParseo(t *testing.T) {
	md := NotaPlantillaVisita(NotaVisita{
		ID: "visita-2026-12-17-lote3", Lote: "Lote 3", Finca: "La Esperanza",
		Productor: "Don Pedro", Fecha: dia(17), Etiquetas: []string{"#Café", "roya"},
	})
	for _, esperado := range []string{"## Observaciones", "## Acuerdos",
		"## Seguimiento", "La Esperanza", "2026-12-17"} {
		if !strings.Contains(md, esperado) {
			t.Fatalf("plantilla sin %q:\n%s", esperado, md)
		}
	}
	n := NotaParsear(md)
	if n.ID != "visita-2026-12-17-lote3" || n.Fecha.Day() != 17 {
		t.Fatalf("parseo plantilla = %+v", n)
	}
	// "café" con tilde en etiqueta se normaliza a minúscula pero conserva
	// la tilde en la etiqueta; visita y roya deben estar.
	etiquetas := strings.Join(n.Etiquetas, ",")
	if !strings.Contains(etiquetas, "visita") || !strings.Contains(etiquetas, "roya") {
		t.Fatalf("etiquetas plantilla = %v", n.Etiquetas)
	}
	if !strings.HasPrefix(n.Titulo, "Visita a La Esperanza") {
		t.Fatalf("titulo = %q", n.Titulo)
	}
}

func TestNotaEtiquetasYEnlaces(t *testing.T) {
	texto := "# Título no es etiqueta\nVer #cafe y #lote-3/renovacion, " +
		"[[nota-anterior]], [[otra|alias]], [guía](guia-roya.md), " +
		"[web](https://ejemplo.com) y [[nota-anterior]] otra vez."
	etiquetas := NotaEtiquetas(texto)
	if len(etiquetas) != 2 || etiquetas[0] != "cafe" {
		t.Fatalf("etiquetas = %v", etiquetas)
	}
	enlaces := NotaEnlaces(texto)
	esperados := []string{"guia-roya", "nota-anterior", "otra"}
	if len(enlaces) != len(esperados) {
		t.Fatalf("enlaces = %v", enlaces)
	}
	for i := range esperados {
		if enlaces[i] != esperados[i] {
			t.Fatalf("enlaces = %v, esperaba %v", enlaces, esperados)
		}
	}
}

func TestNotaParsearFrontmatterYRender(t *testing.T) {
	md := "---\nid: nota-1\nfecha: 2026-12-01\netiquetas:\n  - cafe\n  - roya\n---\n\n" +
		"# Roya en el lote\n\nSe vio roya. Ver [[nota-0]]. #campo\n"
	n := NotaParsear(md)
	if n.ID != "nota-1" || n.Titulo != "Roya en el lote" || n.Fecha.Day() != 1 {
		t.Fatalf("nota = %+v", n)
	}
	if len(n.Etiquetas) != 3 || len(n.Enlaces) != 1 || n.Enlaces[0] != "nota-0" {
		t.Fatalf("etiquetas/enlaces = %v %v", n.Etiquetas, n.Enlaces)
	}
	deVuelta := NotaParsear(NotaRenderizar(n))
	if deVuelta.ID != n.ID || deVuelta.Titulo != n.Titulo ||
		len(deVuelta.Etiquetas) != len(n.Etiquetas) || len(deVuelta.Enlaces) != 1 {
		t.Fatalf("roundtrip = %+v", deVuelta)
	}
	// Sin id en frontmatter, manda el nombre de archivo.
	if got := NotaParsearRuta("notas/visita-9.md", "# Hola\n").ID; got != "visita-9" {
		t.Fatalf("id por ruta = %q", got)
	}
}

func notasPrueba() []Nota {
	return []Nota{
		NotaParsearRuta("a.md", "---\nid: a\netiquetas: [cafe, roya]\n---\n# Café con roya\nLa roya avanzó en el café. Ver [[b]].\n"),
		NotaParsearRuta("b.md", "---\nid: b\netiquetas: [platano]\n---\n# Plátano sano\nSin roya en el plátano.\n"),
		NotaParsearRuta("c.md", "---\nid: c\netiquetas: [cafe]\n---\n# Café renovado\nRenovación del café, enlaza [[b]].\n"),
	}
}

func TestNotaIndiceReconstruibleYBusqueda(t *testing.T) {
	idx := NotaIndiceReconstruir(notasPrueba())
	if NotaIndiceTotal(idx) != 3 {
		t.Fatalf("total = %d", NotaIndiceTotal(idx))
	}
	// Sin tildes: "cafe" encuentra "café"; AND con "roya" deja solo a.
	res := NotaIndiceBuscar(idx, "cafe roya")
	if len(res) != 1 || res[0].ID != "a" {
		t.Fatalf("buscar cafe roya = %+v", res)
	}
	// Filtro por etiqueta.
	res = NotaIndiceBuscar(idx, "#cafe")
	if len(res) != 2 {
		t.Fatalf("buscar #cafe = %+v", res)
	}
	if ids := NotaIndicePorEtiqueta(idx, "#Cafe"); len(ids) != 2 {
		t.Fatalf("por etiqueta = %v", ids)
	}
	// Backlinks: a y c enlazan a b.
	entrantes := NotaIndiceEnlacesEntrantes(idx, "b")
	if len(entrantes) != 2 || entrantes[0] != "a" || entrantes[1] != "c" {
		t.Fatalf("entrantes b = %v", entrantes)
	}
	// Reconstruir desde textos crudos da lo mismo (índice desechable).
	idx2 := NotaIndiceReconstruirDesdeTextos(map[string]string{
		"x.md": "# Café\nroya en café #cafe\n",
		"y.md": "# Plátano\nsano\n",
	})
	if res := NotaIndiceBuscar(idx2, "cafe"); len(res) != 1 || res[0].ID != "x" {
		t.Fatalf("reconstruido desde textos = %+v", res)
	}
	// Reemplazar una nota borra sus términos viejos.
	NotaIndiceAgregar(idx, Nota{ID: "a", Titulo: "Otra cosa", Cuerpo: "nada que ver"})
	if res := NotaIndiceBuscar(idx, "roya"); len(res) != 1 || res[0].ID != "b" {
		t.Fatalf("tras reemplazo, roya = %+v", res)
	}
	if !NotaIndiceQuitar(idx, "b") || NotaIndiceTotal(idx) != 2 {
		t.Fatal("quitar del índice falló")
	}
	if res := NotaIndiceBuscar(idx, ""); len(res) != 2 {
		t.Fatalf("consulta vacía = %+v", res)
	}
}

func TestExcelNumeroColombiano(t *testing.T) {
	casos := []struct {
		texto string
		valor float64
		ok    bool
	}{
		{"1.234.567,89", 1234567.89, true},
		{"1234,5", 1234.5, true},
		{"1234.5", 1234.5, true},
		{"1.234", 1234, true}, // miles con punto
		{"0.5", 0.5, true},
		{"$ 1.200", 1200, true},
		{"(1.200)", -1200, true},
		{"-3,25", -3.25, true},
		{"12%", 0.12, true},
		{"", 0, false},
		{"sin dato", 0, false},
		{"12a", 0, false},
	}
	for _, c := range casos {
		v, ok := ExcelNumero(c.texto)
		if ok != c.ok || (ok && math.Abs(v-c.valor) > 1e-9) {
			t.Errorf("ExcelNumero(%q) = %v,%v; esperaba %v,%v", c.texto, v, ok, c.valor, c.ok)
		}
	}
}

func filasPrueba() [][]string {
	return [][]string{
		{"Lote", "Kilos"},
		{"Lote 1", "10"},
		{"Lote 1", "20,5"},
		{"Lote 1", ""}, // sin dato: no es cero, no entra al promedio
		{"Lote 2", "5"},
		{"Lote 2", "no pesó"}, // inválida
		{"", "3"},             // sin grupo
		{"", ""},              // fila totalmente vacía: se ignora
	}
}

func TestExcelPivotDesdeFilas(t *testing.T) {
	grupos, err := ExcelPivotDesdeFilas(filasPrueba(), []int{0}, 1, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(grupos) != 3 {
		t.Fatalf("grupos = %+v", grupos)
	}
	// Orden alfabético: "(sin grupo)", "Lote 1", "Lote 2".
	sinGrupo, lote1, lote2 := grupos[0], grupos[1], grupos[2]
	if sinGrupo.Grupo != "(sin grupo)" || sinGrupo.Suma != 3 || sinGrupo.Conteo != 1 ||
		sinGrupo.Invalidas != 0 {
		t.Fatalf("sin grupo = %+v", sinGrupo)
	}
	if lote1.Suma != 30.5 || lote1.Conteo != 2 || lote1.Promedio != 15.25 ||
		lote1.Invalidas != 1 {
		t.Fatalf("lote1 = %+v (el vacío no debió contar como cero)", lote1)
	}
	if lote2.Suma != 5 || lote2.Conteo != 1 || lote2.Invalidas != 1 {
		t.Fatalf("lote2 = %+v", lote2)
	}
	if _, err := ExcelPivotDesdeFilas(filasPrueba(), nil, 1, true); err == nil {
		t.Fatal("pivot sin grupo debía fallar")
	}
	if _, err := ExcelPivotNuevo([]int{1}, 1); err == nil {
		t.Fatal("grupo = valor debía fallar")
	}
}

func TestExcelPivotStreamingEquivale(t *testing.T) {
	p, err := ExcelPivotNuevo([]int{0}, 1)
	if err != nil {
		t.Fatal(err)
	}
	// De a una fila, como llegaría de un lector streaming; se salta el
	// encabezado a mano y las filas totalmente vacías se ignoran.
	for _, fila := range filasPrueba()[1:] {
		ExcelPivotAgregar(p, fila)
	}
	ExcelPivotAgregar(p, []string{"", ""})
	ExcelPivotAgregar(p, nil)
	if ExcelPivotFilas(p) != 6 {
		t.Fatalf("filas procesadas = %d", ExcelPivotFilas(p))
	}
	desdeFilas, _ := ExcelPivotDesdeFilas(filasPrueba(), []int{0}, 1, true)
	streaming := ExcelPivotResultado(p)
	if len(streaming) != len(desdeFilas) {
		t.Fatalf("streaming %+v vs filas %+v", streaming, desdeFilas)
	}
	for i := range streaming {
		if streaming[i] != desdeFilas[i] {
			t.Fatalf("grupo %d: streaming %+v vs filas %+v", i, streaming[i], desdeFilas[i])
		}
	}
	// Grupo compuesto por dos columnas.
	p2, _ := ExcelPivotNuevo([]int{0, 1}, 2)
	ExcelPivotAgregarFilas(p2, [][]string{
		{"Lote 1", "cafe", "10"}, {"Lote 1", "platano", "4"}, {"Lote 1", "cafe", "6"},
	})
	compuesto := ExcelPivotResultado(p2)
	if len(compuesto) != 2 || compuesto[0].Grupo != "Lote 1 | cafe" ||
		compuesto[0].Suma != 16 || compuesto[0].Conteo != 2 {
		t.Fatalf("compuesto = %+v", compuesto)
	}
}

func TestExcelBarrasYSVG(t *testing.T) {
	grupos, _ := ExcelPivotDesdeFilas(filasPrueba(), []int{0}, 1, true)
	barras, err := ExcelBarrasDesdePivot(grupos, "suma")
	if err != nil || len(barras) != 3 || barras[1].Valor != 30.5 {
		t.Fatalf("barras suma = %+v, %v", barras, err)
	}
	if _, err := ExcelBarrasDesdePivot(grupos, "mediana"); err == nil {
		t.Fatal("métrica desconocida debía fallar")
	}
	// Grupo sin datos válidos: fuera del promedio, no barra en cero.
	sinDatos := []ExcelGrupo{{Grupo: "X", Promedio: math.NaN()}}
	if barras, _ := ExcelBarrasDesdePivot(sinDatos, "promedio"); len(barras) != 0 {
		t.Fatalf("promedio NaN dio barra: %+v", barras)
	}

	svg := ExcelGraficoBarrasSVG([]ExcelBarra{
		{Etiqueta: "Lote <1> & café", Valor: 30.5},
		{Etiqueta: "Lote 2", Valor: -5},
	}, 640, 360, "Kilos por lote")
	for _, esperado := range []string{"<svg", "</svg>", "Kilos por lote",
		"Lote &lt;1&gt; &amp; café", "30.5", "-5"} {
		if !strings.Contains(svg, esperado) {
			t.Fatalf("svg sin %q:\n%s", esperado, svg)
		}
	}
	if strings.Count(svg, "<rect") < 3 { // fondo + 2 barras
		t.Fatalf("svg sin barras:\n%s", svg)
	}
	vacio := ExcelGraficoBarrasSVG(nil, 0, 0, "")
	if !strings.Contains(vacio, "Sin datos") || !strings.Contains(vacio, `width="640"`) {
		t.Fatalf("svg vacío = %s", vacio)
	}
}
