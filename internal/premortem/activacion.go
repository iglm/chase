package premortem

import "strings"

// Activacion automatica (orden de Lucas 2026-12-25): el pre-mortem
// se activa solo antes de misiones largas o irreversibles y tambien
// con comando explicito /premortem. Deteccion determinista a 0
// tokens sobre el pedido; no secuestra conversacion corta ni
// reversible. El modelo escribe las historias; este paquete valida,
// ordena y exige senal temprana, prevencion, contingencia, dueno,
// supuesto oculto, prueba barata y criterios de parada.

var senalesIrreversibles = []string{
	"irreversible", "borra", "borrar", "elimina", "eliminar",
	"publica", "publicar", "envia", "enviar", "radica", "radicar",
	"firma", "firmar", "compra", "comprar", "paga", "pagar",
	"gasta", "gastar", "migra", "migrar", "despliega", "desplegar",
	"produccion", "lanza", "lanzar", "vende", "vender",
}

var senalesLargas = []string{
	"proyecto", "planeacion", "planificacion", "estrategia",
	"libro", "curso", "app", "aplicacion", "negocio", "mision larga",
	"varios meses", "seis meses", "6 meses", "un ano", "inversion",
	"arquitectura", "kernel", "sistema operativo",
}

func normaliza(s string) string {
	s = strings.ToLower(s)
	r := strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ñ", "n")
	return r.Replace(s)
}

// NecesitaPremortem dice si el pedido dispara la activacion
// automatica: irreversible, o largo/estrategico, o pedido muy
// extenso que describe una mision completa.
func NecesitaPremortem(pedido string) bool {
	t := normaliza(pedido)
	for _, s := range senalesIrreversibles {
		if strings.Contains(t, s) {
			return true
		}
	}
	for _, s := range senalesLargas {
		if strings.Contains(t, s) {
			return true
		}
	}
	return len([]rune(pedido)) > 1200
}

// InstruccionAutomatica es el bloque corto que entra al prompt del
// modelo solo cuando NecesitaPremortem dispara, para no quemar
// tokens en turnos cortos.
func InstruccionAutomatica() string {
	return "\nPre-mortem automatico activo (orden del dueno): antes de ejecutar este plan largo o irreversible, imagina que pasaron 6 meses y fracaso; nombra 5 a 7 historias de fallo de angulos distintos puntuadas probabilidad x impacto, el supuesto oculto, una prueba barata de maximo 7 dias, senales tempranas observables, prevencion, contingencia, dueno por riesgo y 2 a 4 criterios de parada medibles con numero y fecha. Cierra con veredicto: seguir, seguir con cambios o matar el plan. No uses esto para frenar por frenar: si el riesgo es bajo, dilo y sigue.\n"
}

// Plantilla es la respuesta determinista del comando /premortem.
func Plantilla(plan string) string {
	plan = strings.TrimSpace(plan)
	if plan == "" {
		plan = "(escribe el plan despues del comando: /premortem <plan>)"
	}
	return "Pre-mortem de Chase\n\nPlan: " + plan + "\n\n" +
		"Imagina que pasaron 6 meses y este plan fracaso. No debatimos si fracasa; explicamos como murio.\n\n" +
		"1. Exito medible: para quien es y que numero lo prueba.\n" +
		"2. Cinco a siete historias de fallo de angulos distintos (demanda, distribucion, dinero, ejecucion, tecnica, personas, competencia, autoengano), puntuadas probabilidad 1-5 x impacto 1-5.\n" +
		"3. Por cada riesgo grande: senal temprana observable, prevencion ahora, contingencia si aparece y dueno.\n" +
		"4. Supuesto oculto que nunca se probo.\n" +
		"5. Prueba barata de maximo 7 dias antes de gastar en serio.\n" +
		"6. Dos a cuatro criterios de parada medibles, con numero y fecha.\n" +
		"7. Veredicto: seguir, seguir con cambios o matar el plan.\n\n" +
		"Tambien se activa solo, sin comando, antes de misiones largas o irreversibles."
}
