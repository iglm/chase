package agent

import (
	"fmt"
	"strings"

	"github.com/iglm/chase/internal/campogeo"
	"github.com/iglm/chase/internal/cosecha"
)

// cosechaAnswer cablea en lenguaje natural la cosecha completa
// ATAK/Meshtastic + 40 forks (M-335 a M-340), determinista y
// 0 tokens. Las piezas viven en internal/campogeo e
// internal/cosecha con pruebas; aquí solo se reclaman intenciones
// claras para no secuestrar preguntas abiertas.
func (a *Agent) cosechaAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	reply := func(text string) (Reply, bool) {
		return Reply{Text: text, Route: "deterministic"}, true
	}
	switch {
	case strings.Contains(low, "cosecha") && (strings.Contains(low, "chase") || strings.Contains(low, "mejora") || strings.Contains(low, "fork") || strings.Contains(low, "atak")):
		return reply("Cosecha aplicada en Chase 🐶 (0 tokens): campo GPX/KML, cola offline, simulador LoRa, SRTM, MBTiles/GeoPackage y catálogo de mapas; licencias, escáner ECC, verificación tras actuar y foto/deshacer; relevo, correcciones con tu aprobación, cerebro por proyecto, hechos editables y perfiles; serie etiquetada con huecos, notas Markdown, tabla dinámica y gráfico; investigación profunda con costo primero y navegador por accesibilidad sin stealth. No entraron evasiones, cookies/proxies, autoaprobación ni código GPL copiado.")
	case low == "licencias" || strings.Contains(low, "chase licencias") || strings.Contains(low, "que licencias") || strings.Contains(low, "qué licencias"):
		ejemplos := []string{"MIT", "Apache-2.0", "GPL-3.0", "CC BY-NC-SA", "sin licencia"}
		var b strings.Builder
		b.WriteString("Puerta de licencias de Chase 🐶 (0 tokens), pensando en monetizar sin violar:\n")
		for _, e := range ejemplos {
			v := cosecha.LicenciaClasificar(e)
			fmt.Fprintf(&b, "- %s: %+v\n", e, v)
		}
		b.WriteString("Dime una licencia concreta y te la clasifico; en un repo reviso go.mod y genero avisos de terceros.")
		return reply(b.String())
	case strings.HasPrefix(low, "licencia "):
		nombre := strings.TrimSpace(msg[len("licencia "):])
		return reply(fmt.Sprintf("Licencia %s 🐶: %+v (0 tokens).", nombre, cosecha.LicenciaClasificar(nombre)))
	case strings.Contains(low, "mapas offline") || strings.Contains(low, "fuentes de mapa") || strings.Contains(low, "mbtiles") || strings.Contains(low, "geopackage"):
		var b strings.Builder
		b.WriteString("Mapas offline de Chase 🐶 (0 tokens): solo fuentes con permiso offline, licencia y atribución claras.\n")
		for _, f := range cosecha.MapaFuentesPermitidas() {
			fmt.Fprintf(&b, "- %+v\n", f)
		}
		b.WriteString("Puedo inspeccionar un .mbtiles o .gpkg local y decirte formato, tamaño y metadatos visibles sin inventar el mapa de fondo.")
		return reply(b.String())
	case strings.Contains(low, "cola offline") || strings.Contains(low, "sin senal") && strings.Contains(low, "cola") || strings.Contains(low, "sin señal") && strings.Contains(low, "cola"):
		return reply("Cola offline de campo 🐶: cada registro nace guardado, pasa a enviado y confirmado, o a fallo con reintento y espera. Dedup por id para no duplicar al volver la señal. Nada se finge enviado si no hubo confirmación.")
	case strings.Contains(low, "lora") || strings.Contains(low, "meshtastic"):
		return reply("LoRa en Chase 🐶: simulador con formato propio ya en el binario — paquete mínimo id/secuencia/posición/batería/precisión, anti-repetición, límite de saltos y envío solo si te moviste o pasó el tiempo. Radio real no se enciende hasta verificar banda/potencia permitidas en Colombia y tu consentimiento; no copié código Meshtastic GPL.")
	case strings.Contains(low, "gpx") || strings.Contains(low, "kml") || strings.Contains(low, "puntos de campo"):
		p := campogeo.Point{Name: "ejemplo lote", Lat: 4.5, Lon: -75.8, Kind: "lote"}
		gpx, _ := campogeo.ExportGPX([]campogeo.Point{p})
		return reply("Puntos de campo GPX/KML 🐶 (0 tokens): importo GPX, exporto GPX y KML para celular/GPS/ATAK/QGIS, y una posición vieja se dice vieja, nunca actual. Ejemplo GPX:\n" + gpx)
	case strings.Contains(low, "srtm") || strings.Contains(low, "altitud") && strings.Contains(low, "offline") || strings.Contains(low, "pendiente") && strings.Contains(low, "offline"):
		return reply("Elevación SRTM offline 🐶: con el .hgt de tu zona en el equipo calculo altitud y pendiente aproximadas del lote o la ruta, diciendo siempre aproximado. Sin archivo local no invento alturas.")
	case strings.Contains(low, "escaner") || strings.Contains(low, "escáner") || strings.Contains(low, "revisa esta skill") || strings.Contains(low, "revisa este mcp"):
		return reply("Escáner ECC local 🐶 (0 tokens): antes de instalar una skill o MCP reviso secretos, shell peligroso, permisos, red y autoaprobación, con semáforo verde/amarillo/rojo en español. Pásame el texto o la ruta y lo escaneo sin ejecutarlo.")
	case strings.Contains(low, "relevo") && (strings.Contains(low, "agente") || strings.Contains(low, "maquina") || strings.Contains(low, "máquina") || strings.Contains(low, "chase")):
		r := cosecha.Relevo{Objetivo: "continuar sin perder el hilo"}
		return reply("Relevo entre agentes/máquinas 🐶 (0 tokens): objetivo, decisiones, archivos, pruebas y abierto, en Markdown legible:\n" + cosecha.RelevoRenderMarkdown(r))
	case strings.Contains(low, "investiga a fondo") || strings.Contains(low, "investigacion profunda") || strings.Contains(low, "investigación profunda"):
		tema := strings.TrimSpace(strings.TrimPrefix(msg, "investiga a fondo"))
		if tema == "" || tema == msg {
			tema = "tu tema"
		}
		plan, err := cosecha.InvestigacionPlanificar(tema, cosecha.InvestigacionOpciones{})
		if err != nil {
			return reply("Investigación profunda 🐶: " + err.Error())
		}
		return reply(fmt.Sprintf("Investigación profunda 🐶: plan con subpreguntas, huecos, segunda búsqueda y costo antes de gastar. Primero local/offline y evidencia etiquetada hecho/reporte/inferencia/desconocido.\n%+v", plan))
	case strings.Contains(low, "modo clase") || strings.Contains(low, "ensename") || strings.Contains(low, "enséñame"):
		guion, err := cosecha.ClaseCrearGuion("este tema", "principiante")
		if err != nil {
			return reply("Modo clase 🐶: " + err.Error())
		}
		return reply(cosecha.ClaseFormatearGuion(guion))
	case strings.Contains(low, "ayuda offline") || low == "ayuda chase":
		return reply(cosecha.AyudaTextoOffline())
	case strings.Contains(low, "que modelo cabe") || strings.Contains(low, "qué modelo cabe"):
		return reply(fmt.Sprintf("Modelo según RAM 🐶 (0 tokens): con 2 GB, %+v; con 4 GB, %+v; con 8 GB o más, %+v. Sin RAM suficiente: API o determinista, sin fingir modelo local.", cosecha.AyudaModeloSegunRAM(2), cosecha.AyudaModeloSegunRAM(4), cosecha.AyudaModeloSegunRAM(8)))
	}
	return Reply{}, false
}
