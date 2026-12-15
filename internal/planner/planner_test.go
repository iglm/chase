package planner

import (
	"strings"
	"testing"
)

func TestClasificacionPorTipo(t *testing.T) {
	casos := []struct {
		pedido string
		tipo   Tipo
	}{
		{"calcula el promedio de la columna de kilos en el excel", TipoDatos},
		{"haz una tabla con los costos del abono", TipoDatos},
		{"redacta un informe sobre la roya del café", TipoDocumento},
		{"resume este documento pdf", TipoDocumento},
		{"busca en internet el precio actual del fertilizante", TipoWeb},
		{"¿cuáles son las noticias de hoy?", TipoWeb},
		{"corrige el código de la app que no compila", TipoCodigo},
		{"revisa el error en el programa de go", TipoCodigo},
		{"cuánto abono le echo al lote de café por hectárea", TipoFinca},
		{"revisa la broca en las matas de plátano", TipoFinca},
		{"recuérdame llamar a mi mamá", TipoGeneral},
		{"busca en mis notas la receta", TipoDocumento},
	}
	for _, c := range casos {
		p := Build(c.pedido)
		if p.Tipo != c.tipo {
			t.Errorf("Build(%q).Tipo = %q, quiero %q", c.pedido, p.Tipo, c.tipo)
		}
		if p.Objetivo != c.pedido {
			t.Errorf("Build(%q).Objetivo = %q", c.pedido, p.Objetivo)
		}
		if len(p.Pasos) < 3 || len(p.Herramientas) == 0 || len(p.Riesgos) == 0 || len(p.Verificacion) == 0 {
			t.Errorf("Build(%q) plan incompleto: %+v", c.pedido, p)
		}
		if p.PresupuestoTokens < 0 || p.PresupuestoTokens > MaxPresupuestoTokens {
			t.Errorf("Build(%q) presupuesto fuera de rango: %d", c.pedido, p.PresupuestoTokens)
		}
	}
}

func TestPresupuestoCeroSiHerramientaLocalBasta(t *testing.T) {
	locales := []string{
		"calcula el promedio de la tabla de cosecha",
		"suma la columna de kilos del excel",
		"corre las pruebas del código",
		"busca en internet el precio actual del dólar",
		"cuánto abono por hectárea para 2 hectáreas de café",
	}
	for _, pedido := range locales {
		if p := Build(pedido); p.PresupuestoTokens != 0 {
			t.Errorf("Build(%q) presupuesto = %d, quiero 0 (herramienta local basta)", pedido, p.PresupuestoTokens)
		}
	}
}

func TestPresupuestoConModeloAcotado(t *testing.T) {
	conModelo := []string{
		"redacta un informe sobre la roya",
		"explica por qué sube el precio del café",
		"corrige el código de la app",
		"recomienda un plan de fertilización para el lote",
	}
	for _, pedido := range conModelo {
		p := Build(pedido)
		if p.PresupuestoTokens == 0 || p.PresupuestoTokens > 2000 {
			t.Errorf("Build(%q) presupuesto = %d, quiero entre 1 y 2000", pedido, p.PresupuestoTokens)
		}
	}
	// Un pedido larguísimo nunca pasa el techo.
	largo := "redacta un informe " + strings.Repeat("con mucho detalle del cultivo ", 100)
	if p := Build(largo); p.PresupuestoTokens > MaxPresupuestoTokens {
		t.Errorf("pedido largo presupuesto = %d > %d", p.PresupuestoTokens, MaxPresupuestoTokens)
	}
}

func TestPedidoVacioPreguntaSinInventar(t *testing.T) {
	p := Build("   ")
	if p.Tipo != TipoGeneral || p.PresupuestoTokens != 0 || len(p.Preguntas) != 1 {
		t.Fatalf("plan vacío = %+v", p)
	}
}

func TestPreguntasPorAmbiguedadYDatosFaltantes(t *testing.T) {
	p := Build("haz eso grande y pronto")
	if len(p.Preguntas) < 2 {
		t.Errorf("ambigüedad sin preguntas: %+v", p.Preguntas)
	}
	p = Build("calcula el promedio")
	if len(p.Preguntas) == 0 || !strings.Contains(p.Preguntas[0], "datos") {
		t.Errorf("datos sin fuente debía preguntar: %+v", p.Preguntas)
	}
	// Con medida y fuente no hay nada que preguntar.
	p = Build("calcula el promedio de la columna de kilos del excel de 2026")
	if len(p.Preguntas) != 0 {
		t.Errorf("pedido completo con preguntas de más: %+v", p.Preguntas)
	}
}

func TestFormatTextoEnEspanol(t *testing.T) {
	texto := Build("calcula el promedio de la tabla").Format()
	for _, fragmento := range []string{"Objetivo:", "Tipo: datos", "0 tokens", "Pasos:", "1. ", "Riesgos:", "Verificación:"} {
		if !strings.Contains(texto, fragmento) {
			t.Errorf("Format no trae %q:\n%s", fragmento, texto)
		}
	}
	if Build("redacta un informe").String() != Build("redacta un informe").Format() {
		t.Error("String debe ser Format")
	}
}

func TestNormalize(t *testing.T) {
	if got := Normalize("  ¡Café, PLÁTANO! 2026 "); got != "cafe platano 2026" {
		t.Errorf("Normalize = %q", got)
	}
}
