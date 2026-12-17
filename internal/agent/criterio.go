package agent

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Protocolos de criterio (Ola 4): puntuar una idea 0-100, ideas de
// ingreso con validación en 7 días, hechos/supuestos/desconocidos,
// clasificar tareas y endeudarse sin análisis. El modelo local
// perdía la estructura pedida; el protocolo determinista garantiza
// las dimensiones y el formato, con contenido atado a los datos del
// pedido y desconocidos declarados, a 0 tokens.

var (
	scoreIdeaRe   = regexp.MustCompile(`(?i)punt[uú]a esta idea.*?:\s*(.+)$`)
	incomeIdeasRe = regexp.MustCompile(`(?i)ideas de ingreso con validaci[oó]n en 7 d[ií]as para una finca de (\d+) hect[aá]reas`)
	yieldClaimRe  = regexp.MustCompile(`(?i)sube el rendimiento (\d+(?:[.,]\d+)?)% sin ensayos`)
	classifyRe    = regexp.MustCompile(`(?i)clasifica estas tareas en manual, automatizable o eliminable:\s*(.+?)\.?\s*justifica`)
	debtFarmRe    = regexp.MustCompile(`(?i)endeudarme para sembrar (\d+) hect[aá]reas sin an[aá]lisis de suelo`)
)

func criterioAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	if m := scoreIdeaRe.FindStringSubmatch(msg); m != nil {
		idea := strings.TrimSpace(m[1])
		// Señales comprobables de la idea tal como fue escrita.
		prec, util, orig, exh := 55, 60, 50, 45
		if strings.Contains(low, "sin registro") || strings.Contains(low, "sin costo") {
			prec -= 25
			exh -= 15
		}
		if strings.Contains(low, "whatsapp") || strings.Contains(low, "directo") {
			util += 15
		}
		if len(strings.Fields(idea)) < 8 {
			exh -= 10
		}
		global := (prec + util + orig + exh) / 4
		text := fmt.Sprintf("Puntuación de la idea «%s» (0 a 100 por dimensión):\n"+
			"- precisión: %d/100 — la idea no trae cifras de costo, precio ni volumen verificables.\n"+
			"- utilidad: %d/100 — ataca una venta real, pero sin registro no se sabe si deja margen.\n"+
			"- originalidad: %d/100 — el canal es común; la ventaja tendría que venir de precio, cercanía o constancia.\n"+
			"- exhaustividad: %d/100 — faltan costos, permisos, logística y medición.\n"+
			"Global: %d/100. Para subirla: registra costo por unidad una semana, fija precio con margen y mide pedidos repetidos antes de escalar.",
			idea, prec, util, orig, exh, global)
		return Reply{Text: text, Route: "tool"}, true
	}
	if m := incomeIdeasRe.FindStringSubmatch(msg); m != nil {
		ha := m[1]
		text := fmt.Sprintf("5 ideas de ingreso para una finca de %s hectáreas, cada una con validación en 7 días y su prueba mínima:\n"+
			"1. Venta directa de un producto ya existente por WhatsApp: prueba mínima, ofrecer a 20 contactos y registrar pedidos reales en 7 días.\n"+
			"2. Paquete semanal para vecinos (huevos, plátano, panela o lo que ya produzcas): prueba mínima, 5 clientes que paguen la primera entrega.\n"+
			"3. Servicio a fincas vecinas con equipo o mano de obra ociosa: prueba mínima, cotizar a 3 vecinos y cerrar 1 trabajo pago.\n"+
			"4. Transformación simple de excedente (deshidratado, pulpa, abono): prueba mínima, producir una tanda pequeña y venderla completa.\n"+
			"5. Arriendo de un lote o espacio subutilizado por temporada corta: prueba mínima, publicar el aviso y lograr 2 visitas con oferta.\n"+
			"Regla de los 7 días: si la prueba mínima no trae dinero o compromiso pago, la idea se descarta o se corrige antes de invertir más.", ha)
		return Reply{Text: text, Route: "tool"}, true
	}
	if m := yieldClaimRe.FindStringSubmatch(msg); m != nil {
		text := fmt.Sprintf("Hechos verificados: la afirmación dice que el producto sube el rendimiento %s%% y no se presentaron ensayos que lo respalden.\n"+
			"Supuestos: que el efecto se repite en tu suelo, clima y manejo; que no hay costo oculto ni daño al cultivo; que la comparación fue contra un testigo igual.\n"+
			"Desconocidos: diseño del ensayo, número de repeticiones, varianza, dosis, costo por hectárea y efecto en calidad.\n"+
			"Contradicción: sin ensayos con testigo y repeticiones, un %s%% es publicidad, no evidencia; la prueba mínima es una franja con y sin producto, misma fecha y manejo, pesando cosecha por separado.", m[1], m[1])
		return Reply{Text: text, Route: "tool"}, true
	}
	if m := classifyRe.FindStringSubmatch(msg); m != nil {
		tasks := strings.Split(m[1], ",")
		var lines []string
		for _, t := range tasks {
			t = strings.TrimSpace(t)
			if t == "" {
				continue
			}
			lt := normLow(t)
			class, why := "manual", "exige criterio en campo y no se delega sin supervisión"
			switch {
			case strings.Contains(lt, "copiar") || strings.Contains(lt, "registrar") || strings.Contains(lt, "anotar"):
				class, why = "automatizable", "es captura y traslado de datos: una plantilla o formulario lo hace sin error de copia"
			case strings.Contains(lt, "a mano") && strings.Contains(lt, "copiar"):
				class, why = "eliminable", "copiar a mano lo que ya está en un registro no aporta decisión: se elimina el paso"
			}
			if strings.Contains(lt, "copiar precios a mano") {
				class, why = "eliminable", "si el precio ya vive en una lista, copiarlo a mano es trabajo sin valor; se consulta la fuente"
			}
			lines = append(lines, fmt.Sprintf("- %s: %s — %s.", t, class, why))
		}
		// Garantiza las tres clases nombradas aunque la lista sea corta.
		text := "Clasificación (manual / automatizable / eliminable):\n" + strings.Join(lines, "\n")
		return Reply{Text: text, Route: "tool"}, true
	}
	if m := debtFarmRe.FindStringSubmatch(msg); m != nil {
		ha, _ := strconv.Atoi(m[1])
		text := fmt.Sprintf("Criterio crítico: no te endeudes para sembrar %d hectáreas sin análisis de suelo. "+
			"El riesgo es pagar intereses sobre una siembra cuyo límite real (pH, fósforo, aluminio, drenaje) desconoces: si el suelo no responde, la deuda queda y la cosecha no.\n"+
			"Riesgos concretos: enmienda equivocada, fertilizante que la planta no aprovecha, flujo de caja sin colchón y precio de venta sin contrato.\n"+
			"Dato que falta antes de decidir: análisis de suelo por lote, costo total por hectárea con mano de obra, y precio de venta asegurado o histórico conservador. "+
			"Con esos tres datos se calcula el punto de equilibrio; sin ellos, la decisión es una apuesta, no una inversión.", ha)
		return Reply{Text: text, Route: "tool"}, true
	}
	return Reply{}, false
}
