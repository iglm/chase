package fenologia

import (
	"testing"
	"time"
)

func TestTablas(t *testing.T) {
	cafe, err := Etapas("cafe")
	if err != nil || len(cafe) != 18 {
		t.Errorf("café %d %v", len(cafe), err)
	}
	cacao, err := Etapas("cacao")
	if err != nil || len(cacao) != 15 {
		t.Errorf("cacao %d %v", len(cacao), err)
	}
	if _, err := Etapas("platano"); err == nil {
		t.Error("cultivo sin tabla debió fallar")
	}
	e, err := EtapaPorCodigo("cafe", 65)
	if err != nil || e.Nombre != "plena floración" {
		t.Errorf("BBCH 65 %+v", e)
	}
	if _, err := EtapaPorCodigo("cafe", 66); err == nil {
		t.Error("código fuera de tabla ligera debió fallar en búsqueda exacta")
	}
	cercana, _ := EtapaMasCercana("cafe", 66)
	if cercana.Codigo != 65 {
		t.Errorf("cercana %d", cercana.Codigo)
	}
	sig, ok, _ := SiguienteEtapa("cafe", 65)
	if !ok || sig.Codigo != 69 {
		t.Errorf("siguiente %+v %v", sig, ok)
	}
	_, ok, _ = SiguienteEtapa("cafe", 97)
	if ok {
		t.Error("97 es la última")
	}
}

func TestVentanaCosecha(t *testing.T) {
	floracion := time.Date(2026, 3, 15, 0, 0, 0, 0, time.UTC)
	inicio, fin, err := VentanaCosecha("cafe", floracion)
	if err != nil {
		t.Fatal(err)
	}
	if inicio.Format("2006-01-02") != "2026-10-11" || fin.Format("2006-01-02") != "2026-11-10" {
		t.Errorf("ventana café %s a %s", inicio, fin)
	}
	inicio, fin, _ = VentanaCosecha("cacao", floracion)
	if DiasEntreEtapas(floracion, inicio) != 150 || DiasEntreEtapas(floracion, fin) != 180 {
		t.Errorf("ventana cacao %s a %s", inicio, fin)
	}
}

func TestRegistros(t *testing.T) {
	base := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	regs := []Registro{
		{base.AddDate(0, 0, 20), 69, "lote1"},
		{base, 65, "lote1"},
		{base.AddDate(0, 0, 35), 71, "lote1"},
	}
	d, ok := DuracionEtapa(regs, 65)
	if !ok || d != 20 {
		t.Errorf("duración %d %v", d, ok)
	}
	if _, ok := DuracionEtapa(regs, 71); ok {
		t.Error("última etapa sin siguiente debió dar ok=false")
	}
	p, _ := ProgresoTermico(600, 1200)
	if p != 0.5 {
		t.Errorf("progreso %v", p)
	}
}
