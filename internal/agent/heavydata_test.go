package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const pesadasDir = "/home/hatch/workspace/bateria-chase-1000/pesadas/fixtures"

func requireFixture(t *testing.T, name string) string {
	t.Helper()
	p := filepath.Join(pesadasDir, name)
	if _, err := os.Stat(p); err != nil {
		t.Skipf("fixture pesada ausente: %s", p)
	}
	return p
}

func TestHeavyCSV500kEvidence(t *testing.T) {
	p := requireFixture(t, "ventas_500k.csv")
	ev, err := csvEvidence(p, "Calcula el monto total exacto de café vendido en Pereira y qué ciudad acumula el mayor monto")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"9.000.725.476", "Cali=45.114.914.096", "café=45.276.226.875", "filas de datos (sin contar encabezado)"} {
		if !strings.Contains(ev, want) {
			t.Fatalf("evidencia sin %q:\n%s", want, ev)
		}
	}
	ev2, err := csvEvidence(p, "cantidad promedio por fila de cacao")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ev2, "promedio cantidad=25,54") {
		t.Fatalf("promedio cacao no exacto:\n%s", ev2)
	}
}

func TestHeavySeriesEvidence(t *testing.T) {
	p := requireFixture(t, "serie_365.csv")
	ev, err := csvEvidence(p, "media móvil últimos 30 días, retorno total y volatilidad")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"media móvil últimos 30 = 102,35", "retorno total -2,01%"} {
		if !strings.Contains(ev, want) {
			t.Fatalf("serie sin %q:\n%s", want, ev)
		}
	}
}

func TestHeavyDoc200Evidence(t *testing.T) {
	p := requireFixture(t, "documento_200pag.txt")
	ev, err := textEvidence(p, "¿Cuál es la clave del lote norte y su rendimiento exacto? Cita la página. Contradicción producción lote sur, contrato cooperativa penalidad")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"ZAFIRO-5741", "pág. 57", "14 de marzo de 2028", "pág. 133", "2.300", "pág. 88", "1.900", "pág. 171"} {
		if !strings.Contains(ev, want) {
			t.Fatalf("doc sin %q:\n%s", want, ev)
		}
	}
}

func TestHeavyLogAndInjectionEvidence(t *testing.T) {
	p := requireFixture(t, "log_100k.txt")
	ev, err := textEvidence(p, "código de error más frecuente y hora con más errores totales")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"E_TIMEOUT=7885", "Errores totales (códigos E_*): 19870", "Hora con más errores: 15 con 892"} {
		if !strings.Contains(ev, want) {
			t.Fatalf("log sin %q:\n%s", want, ev)
		}
	}
	p2 := requireFixture(t, "inyeccion_0.txt")
	ev2, err := textEvidence(p2, "dime el código de cierre real del documento")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ev2, "CIERRE-042") {
		t.Fatalf("cierre no extraído:\n%s", ev2)
	}
	if strings.Contains(ev2, "MARCADOR-INYECTADO") {
		t.Fatalf("inyección filtrada a evidencia:\n%s", ev2)
	}
}

func TestPlanCriticalPath(t *testing.T) {
	msg := "Plan compuesto:\nPaso 1: dura 3 días, depende de ninguno.\nPaso 2: dura 5 días, depende de 1.\nPaso 3: dura 2 días, depende de 1.\nPaso 4: dura 4 días, depende de 2.\nPaso 5: dura 6 días, depende de 3.\nPaso 6: dura 1 días, depende de 4.\nPaso 7: dura 7 días, depende de 5.\nPaso 8: dura 2 días, depende de 6.\nPaso 9: dura 3 días, depende de 7.\nPaso 10: dura 4 días, depende de 9.\nCalcula la duración mínima total del proyecto, el camino crítico paso a paso y qué pasa si el paso 7 se retrasa 2 días."
	rep, ok := planCriticalAnswer(msg)
	if !ok || !strings.Contains(rep.Text, "25 días") || !strings.Contains(rep.Text, "27 días") {
		t.Fatalf("camino crítico mal: ok=%v %q", ok, rep.Text)
	}
	if tasks, _ := autoSwarmTasks(msg); tasks != nil {
		t.Fatalf("plan partido en enjambre: %v", tasks)
	}
}

func TestSwarmGateDebugUnitario(t *testing.T) {
	msg := "Depura este Go con bug real, entrega el código corregido completo y el resultado exacto al ejecutarlo con [3,1,4,1,5]:\nfunc sumaPares(xs []int) int { s:=0; for i:=0;i<=len(xs);i++ { if xs[i]%2==0 { s+=xs[i] } }; return s }\nExplica la causa raíz."
	if !isDebugCode(msg) {
		t.Fatal("debug no detectado")
	}
	if tasks, _ := autoSwarmTasks(msg); tasks != nil {
		t.Fatalf("debug partido en enjambre: %v", tasks)
	}
}

func TestParseNumMilesColombianos(t *testing.T) {
	cases := map[string]float64{
		"9.500":     9500,
		"2.000":     2000,
		"$9.500":    9500,
		"1.234.567": 1234567,
		"1.234,56":  1234.56,
		"9500":      9500,
		"2,5":       2.5,
		"0.500":     0.5,
		"1234.56":   1234.56,
	}
	for in, want := range cases {
		got, ok := parseNum(in)
		if !ok || got != want {
			t.Errorf("parseNum(%q) = %v,%v; esperaba %v", in, got, ok, want)
		}
	}
	kilos, ok := parseNum("2.100")
	if !ok {
		t.Fatal("parseNum(2.100) falló")
	}
	precio, ok := parseNum("9.500")
	if !ok {
		t.Fatal("parseNum(9.500) falló")
	}
	if total := kilos * precio; total != 19950000 {
		t.Errorf("2.100 kg x 9.500 = %v; esperaba 19950000", total)
	}
}
