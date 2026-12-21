package cienciageneral

import (
	"math"
	"strings"
	"testing"
)

func TestDisenoDBCAEstructura(t *testing.T) {
	d, err := DisenoDBCA([]string{"A", "B", "C", "D", "E"}, 4, 7, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Parcelas) != 20 {
		t.Fatalf("parcelas %d", len(d.Parcelas))
	}
	for b := 0; b < 4; b++ {
		vistos := map[string]int{}
		for _, c := range d.Croquis[b] {
			vistos[c]++
		}
		if len(vistos) != 5 {
			t.Errorf("bloque %d incompleto: %v", b, d.Croquis[b])
		}
	}
	// Numeración por serie de bloque.
	if d.Parcelas[0].Numero != 101 || d.Parcelas[5].Numero != 201 {
		t.Errorf("numeración serie: %d, %d", d.Parcelas[0].Numero, d.Parcelas[5].Numero)
	}
	csv := d.LibroCampoCSV()
	if !strings.HasPrefix(csv, "parcela,bloque,fila,columna,tratamiento\n") {
		t.Errorf("encabezado CSV: %q", csv[:50])
	}
	if strings.Count(csv, "\n") != 21 {
		t.Errorf("líneas CSV %d", strings.Count(csv, "\n"))
	}
	if !strings.Contains(d.CroquisTexto(), "Bloque 1") {
		t.Error("croquis texto sin bloques")
	}
	svg := d.CroquisSVG(0, 0)
	if !strings.HasPrefix(svg, "<svg") || !strings.Contains(svg, "</svg>") {
		t.Error("croquis SVG inválido")
	}
	// Determinismo por semilla.
	d2, _ := DisenoDBCA([]string{"A", "B", "C", "D", "E"}, 4, 7, true)
	for i := range d.Croquis {
		for j := range d.Croquis[i] {
			if d.Croquis[i][j] != d2.Croquis[i][j] {
				t.Fatal("misma semilla, croquis distinto")
			}
		}
	}
}

func TestDisenoDCAFactorialYDivididas(t *testing.T) {
	dca, err := DisenoDCA([]string{"A", "B", "C"}, 4, 4, 3)
	if err != nil {
		t.Fatal(err)
	}
	conteo := map[string]int{}
	for _, p := range dca.Parcelas {
		conteo[p.Tratamiento]++
	}
	for _, tr := range []string{"A", "B", "C"} {
		if conteo[tr] != 4 {
			t.Errorf("DCA %s con %d repeticiones", tr, conteo[tr])
		}
	}
	factores := []Factor{
		{Nombre: "N", Niveles: []string{"N0", "N100", "N200"}},
		{Nombre: "P", Niveles: []string{"P0", "P50"}},
	}
	combos, err := CombinacionesFactorial(factores, "·")
	if err != nil {
		t.Fatal(err)
	}
	if len(combos) != 6 || combos[0] != "N0·P0" || combos[5] != "N200·P50" {
		t.Errorf("combinaciones: %v", combos)
	}
	fact, err := DisenoFactorialDBCA(factores, 3, 11)
	if err != nil {
		t.Fatal(err)
	}
	if len(fact.Parcelas) != 18 || fact.Tipo != "factorial-DBCA" {
		t.Errorf("factorial: %d parcelas tipo %s", len(fact.Parcelas), fact.Tipo)
	}
	div, err := DisenoParcelasDivididas(
		Factor{Nombre: "Riego", Niveles: []string{"Secano", "Riego"}},
		Factor{Nombre: "Variedad", Niveles: []string{"V1", "V2", "V3"}},
		4, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(div.Parcelas) != 24 {
		t.Fatalf("divididas: %d parcelas", len(div.Parcelas))
	}
	// Dentro de cada bloque, las subparcelas de una principal son contiguas
	// y contienen las 3 variedades; cada principal aparece una vez.
	for b := 1; b <= 4; b++ {
		var bloque []Parcela
		for _, p := range div.Parcelas {
			if p.Bloque == b {
				bloque = append(bloque, p)
			}
		}
		if len(bloque) != 6 {
			t.Fatalf("bloque %d con %d parcelas", b, len(bloque))
		}
		for mitad := 0; mitad < 2; mitad++ {
			principal := bloque[mitad*3].ParcelaPrincipal
			variedades := map[string]bool{}
			for k := 0; k < 3; k++ {
				p := bloque[mitad*3+k]
				if p.ParcelaPrincipal != principal {
					t.Errorf("bloque %d: subparcelas no contiguas", b)
				}
				variedades[p.Subparcela] = true
			}
			if len(variedades) != 3 {
				t.Errorf("bloque %d principal %s sin las 3 variedades", b, principal)
			}
		}
	}
	if !strings.Contains(div.LibroCampoCSV(), "parcela_principal") {
		t.Error("libro de campo dividido sin columnas de parcela principal")
	}
}

func TestRangoEstudiantizadoContraTabla(t *testing.T) {
	// Valores clásicos de tabla q(0.95, k, gl).
	casos := []struct {
		k  int
		gl float64
		q  float64
	}{
		{2, 20, 2.950},
		{3, 10, 3.877},
		{4, 20, 3.958},
		{5, 12, 4.508},
		{4, 1000000, 3.633},
	}
	for _, c := range casos {
		q := RangoEstudiantizadoCuantil(0.95, c.k, c.gl)
		if math.Abs(q-c.q) > 0.01 {
			t.Errorf("q(0.95,%d,%v)=%.4f, tabla %.3f", c.k, c.gl, q, c.q)
		}
	}
}

func TestComparacionesLetras(t *testing.T) {
	nombres := []string{"A", "B", "C", "D"}
	medias := []float64{10, 9.6, 8.0, 5.0}
	// mse=0.5, r=4 -> seMedia=0.354; Tukey crit ~1.40: A=B, C aparte de A/B? 9.6-8=1.6>1.4 sí; D aparte.
	res, err := CompararMedias(nombres, medias, 0.5, 20, 4, 0.05, MetodoTukey)
	if err != nil {
		t.Fatal(err)
	}
	esperadas := []string{"a", "a", "b", "c"}
	for i, o := range res.Ordenadas {
		if o.Letras != esperadas[i] {
			t.Errorf("Tukey %s letras %q, esperaba %q", o.Tratamiento, o.Letras, esperadas[i])
		}
	}
	// LSD es menos conservador: crit = t(0.975,20)*sqrt(2*0.5/4)=2.086*0.5=1.043.
	lsd, err := CompararMedias(nombres, medias, 0.5, 20, 4, 0.05, MetodoLSD)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "LSD crítico", lsd.Critico, 1.043, 0.005)
	if !(lsd.Critico < res.Critico) {
		t.Error("LSD debería ser menor que Tukey")
	}
	// Duncan: crítico crece con la amplitud.
	duncan, err := CompararMedias(nombres, medias, 0.5, 20, 4, 0.05, MetodoDuncan)
	if err != nil {
		t.Fatal(err)
	}
	var critAmplitud2, critAmplitud4 float64
	for _, par := range duncan.Pares {
		if par.A == "A" && par.B == "B" {
			critAmplitud2 = par.Critico
		}
		if par.A == "A" && par.B == "D" {
			critAmplitud4 = par.Critico
		}
	}
	if !(critAmplitud4 > critAmplitud2) {
		t.Errorf("Duncan: crítico amplitud 4 (%.3f) debe superar amplitud 2 (%.3f)", critAmplitud4, critAmplitud2)
	}
	// Letras solapadas: medias en escalera con diferencias adyacentes no
	// significativas pero extremos sí -> a, ab, b.
	escalera, err := CompararMedias([]string{"A", "B", "C"}, []float64{10, 9.2, 8.4}, 0.5, 20, 4, 0.05, MetodoTukey)
	if err != nil {
		t.Fatal(err)
	}
	esperadasEsc := []string{"a", "ab", "b"}
	for i, o := range escalera.Ordenadas {
		if o.Letras != esperadasEsc[i] {
			t.Errorf("escalera %s letras %q, esperaba %q", o.Tratamiento, o.Letras, esperadasEsc[i])
		}
	}
	// Propiedad CLD: compartir letra <=> no significativo.
	for _, par := range escalera.Pares {
		var la, lb string
		for _, o := range escalera.Ordenadas {
			if o.Tratamiento == par.A {
				la = o.Letras
			}
			if o.Tratamiento == par.B {
				lb = o.Letras
			}
		}
		comparten := strings.ContainsAny(la, lb)
		if comparten == par.Significativa {
			t.Errorf("CLD inconsistente en %s-%s: letras %s/%s sig=%v", par.A, par.B, la, lb, par.Significativa)
		}
	}
}

func TestPotenciaYTamanoMuestra(t *testing.T) {
	// Referencia clásica: delta=0.5 sigma, alfa 0.05, potencia 0.8 -> n=64/grupo.
	n, p, err := TamanoMuestraDosMedias(0.5, 1, 0.05, 0.8)
	if err != nil {
		t.Fatal(err)
	}
	if n < 62 || n > 66 {
		t.Errorf("n por grupo %d (esperado ~64), potencia %.3f", n, p)
	}
	if p < 0.8 {
		t.Errorf("potencia alcanzada %.3f < 0.8", p)
	}
	pAntes, _ := PotenciaDosMedias(n-1, 0.5, 1, 0.05)
	if pAntes >= 0.8 {
		t.Errorf("n-1 ya alcanzaba la potencia: %.3f", pAntes)
	}
	// ANOVA: k=4, f=0.25, potencia 0.8 -> n~45/grupo (tablas de Cohen).
	nA, pA, err := TamanoMuestraANOVA(4, 0.25, 0.05, 0.8)
	if err != nil {
		t.Fatal(err)
	}
	if nA < 42 || nA > 48 || pA < 0.8 {
		t.Errorf("ANOVA n=%d potencia=%.3f (esperado ~45)", nA, pA)
	}
	// Monotonía de la potencia.
	p1, _ := PotenciaDosMedias(10, 0.5, 1, 0.05)
	p2, _ := PotenciaDosMedias(30, 0.5, 1, 0.05)
	if !(p2 > p1) {
		t.Error("potencia no crece con n")
	}
	// DBCA: media 100, CV 10%, delta 15 -> sigma 10, d=1.5 -> pocas repeticiones.
	rep, _, err := RepeticionesDBCA(100, 0.10, 15, 0.05, 0.8)
	if err != nil {
		t.Fatal(err)
	}
	if rep < 5 || rep > 12 {
		t.Errorf("repeticiones DBCA %d fuera de rango esperado", rep)
	}
	nProp, _, err := TamanoMuestraProporciones(0.3, 0.45, 0.05, 0.8)
	if err != nil {
		t.Fatal(err)
	}
	if nProp < 150 || nProp > 175 {
		t.Errorf("n proporciones %d (esperado ~162)", nProp)
	}
	nCorr, _, err := TamanoMuestraCorrelacion(0.4, 0.05, 0.8)
	if err != nil {
		t.Fatal(err)
	}
	if nCorr < 44 || nCorr > 52 {
		t.Errorf("n correlación %d (esperado ~47)", nCorr)
	}
}

func TestAMMIGGE(t *testing.T) {
	// Tabla con interacción de rango 1 construida: media + gen + amb + u_i v_j.
	u := []float64{-1.5, -0.5, 0.5, 1.5}
	v := []float64{0.8, -0.4, -0.4, 0.0}
	gen := []float64{8, 9, 10, 11}
	amb := []float64{1, 0, -1, 2}
	tabla := make([][]float64, 4)
	for i := range tabla {
		tabla[i] = make([]float64, 4)
		for j := range tabla[i] {
			tabla[i][j] = gen[i] + amb[j] + u[i]*v[j]
		}
	}
	ammi, err := AMMI(tabla)
	if err != nil {
		t.Fatal(err)
	}
	if ammi.PorcentajeVarianza[0] < 99.9 {
		t.Errorf("AMMI eje1 explica %.2f%%, esperaba ~100", ammi.PorcentajeVarianza[0])
	}
	for i := range tabla {
		for j := range tabla[i] {
			cerca(t, "AMMI reconstruida", ammi.Reconstruida[i][j], tabla[i][j], 1e-8)
		}
	}
	// ASV: genotipos extremos (|u| grande) menos estables que centrales.
	if !(ammi.ASV[0] > ammi.ASV[1] && ammi.ASV[3] > ammi.ASV[2]) {
		t.Errorf("ASV no ordena estabilidad: %v", ammi.ASV)
	}
	gge, err := GGE(tabla)
	if err != nil {
		t.Fatal(err)
	}
	for i := range tabla {
		for j := range tabla[i] {
			cerca(t, "GGE reconstruida", gge.Reconstruida[i][j], tabla[i][j], 1e-8)
		}
	}
	sumaPct := 0.0
	for _, pct := range gge.PorcentajeVarianza {
		sumaPct += pct
	}
	cerca(t, "GGE % total", sumaPct, 100, 1e-6)
}

func TestEpidemiologiaAjuste(t *testing.T) {
	// Curva logística sintética conocida.
	var tiempos, sev []float64
	for dia := 0; dia <= 56; dia += 7 {
		tiempos = append(tiempos, float64(dia))
		sev = append(sev, 0.9/(1+math.Exp(-0.12*(float64(dia)-28))))
	}
	ajuste, err := AjustarLogisticaEpidemia(tiempos, sev)
	if err != nil {
		t.Fatal(err)
	}
	cerca(t, "K logística", ajuste.K, 0.9, 0.02)
	cerca(t, "r logística", ajuste.R, 0.12, 0.01)
	cerca(t, "t0 logística", ajuste.T0, 28, 1)
	r, _, r2, err := TasaAparenteInfeccion(tiempos, sev)
	if err != nil {
		t.Fatal(err)
	}
	if r <= 0 || r2 < 0.9 {
		t.Errorf("tasa aparente r=%.3f r2=%.3f", r, r2)
	}
}
