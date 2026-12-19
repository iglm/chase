package agent

// Enrutamiento web (fallo real Lucas, 2026-12-19 01:45): «todo lo
// que le pongo en el chat a Chase lo manda por SearXNG, ¿la
// estrategia de ahorro de tokens es simplemente que el agente es
// un buscador? Esa no era la intención».
//
// Causa raíz medida: naturalWebIntent mandaba a investigación
// web toda pregunta factual (qué/quién/cuándo/dónde/cuál/
// cuánto/por qué) antes del modelo, saltando el clasificador de
// intención. Con la batería de abajo, antes caían en web 16 de
// 26 frases cuando solo 6 debían; la mitad de las que no pedían
// búsqueda terminaban buscando.
//
// Doctrina: web solo si la persona pide buscar o el dato es
// externo y actual. Conversación, capacidad propia, tarea
// local, diagnóstico, recordatorio e hilo nunca van al
// buscador. El ahorro de tokens es resolver local y
// determinista lo que se pueda y modelo para conversar y
// razonar, nunca un buscador por defecto.

import "testing"

func TestEnrutamientoWebSoloCuandoToca(t *testing.T) {
	frases := []struct {
		msg string
		web bool
	}{
		// Conversación y conocimiento general: modelo/memoria.
		{"hola chase, como amaneciste", false},
		{"que opinas de mi idea de sembrar platano", false},
		{"por que el cafe se pone amarillo", false},
		{"que es la roya del cafe", false},
		{"¿Qué es la roya del café?", false},
		{"como hago para mejorar mi finca", false},
		{"cuando debo fertilizar el cafe", false},
		{"donde queda Sevilla Valle", false},
		{"quien fue Simon Bolivar", false},
		{"cual es la capital de Francia", false},
		{"que significa goroutine", false},
		{"por que no le damos goroutines a chase", false},
		{"quien es Lucas Mateo Tabares Franco", false},
		// Capacidad propia, tarea programada, diagnóstico, local.
		{"que puedes hacer tu", false},
		{"puedes hacer cronjobs", false},
		{"consulta pueedes hacer cronjobs", false},
		{"diagnostica mi celular", false},
		{"mi celular esta lento", false},
		{"recuerdame manana a las 7 revisar el lote", false},
		{"que tienes programado", false},
		{"cuanto es 45 por 3", false},
		{"cuantas plantas caben en una hectarea", false},
		{"que dia es hoy", false},
		{"eso mismo, siguele con lo anterior", false},
		// Búsqueda explícita o dato externo actual: web.
		{"busca en internet el precio del cafe hoy", true},
		{"buscame quien es el presidente actual de Colombia", true},
		{"busca quien es Lucas Mateo Tabares Franco", true},
		{"investiga sobre la roya del cafe", true},
		{"lucas mateo tabares buscalo en la web", true},
		{"cuanto esta el dolar hoy", true},
		{"precio de la urea hoy en Colombia", true},
		{"ultimas noticias de Colombia", true},
		{"clima hoy en Sevilla Valle", true},
	}
	caen, debieran := 0, 0
	for _, f := range frases {
		_, _, okWeb := naturalWebIntent(f.msg)
		actual, _ := intencionActual(f.msg)
		vaWeb := okWeb || actual
		if vaWeb {
			caen++
		}
		if f.web {
			debieran++
		}
		if vaWeb != f.web {
			t.Errorf("%q: web=%v, esperado %v (natural=%v actual=%v)", f.msg, vaWeb, f.web, okWeb, actual)
		}
	}
	if caen != debieran {
		t.Errorf("caen en web %d de %d; deberían %d", caen, len(frases), debieran)
	}
	t.Logf("caen en web %d de %d; deberían %d", caen, len(frases), debieran)
}
