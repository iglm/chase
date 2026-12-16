package tools

// Ampliación M-304: 60 herramientas locales nuevas para la versión
// libre completa de Chase. Todo es Go stdlib, determinista, sin red,
// sin shell y a 0 tokens. Despacho por nombre o alias explícito con
// «nombre: datos» para no secuestrar conversación normal; el catálogo
// general las anuncia para que el agente las ofrezca en lenguaje
// natural. Ninguna da consejo médico/legal ni inventa precios,
// factores o tasas: cuando un factor depende del contexto, lo pide.

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ExpansionToolSpec struct {
	Family      string
	Name        string
	Aliases     []string
	Description string
	Example     string
	Run         func(payload string) (string, error)
}

func Expansion60Catalog() []Tool {
	specs := Expansion60Specs()
	out := make([]Tool, 0, len(specs))
	for _, s := range specs {
		out = append(out, Tool{Name: s.Name, Aliases: append([]string{s.Name}, s.Aliases...),
			Description: s.Description + " (0 tokens, sin red)", Examples: []string{s.Example}})
	}
	return out
}

func TryExpansion60(input string) (string, bool) {
	trimmed := strings.TrimSpace(input)
	low := fold(trimmed)
	if low == "catalogo ampliado" || low == "herramientas nuevas" || low == "herramientas ampliadas" {
		var b strings.Builder
		b.WriteString("🧰 Ampliación: 60 herramientas locales nuevas (0 tokens). Uso: «nombre: datos».\n")
		last := ""
		for _, s := range Expansion60Specs() {
			if s.Family != last {
				fmt.Fprintf(&b, "\n%s:\n", s.Family)
				last = s.Family
			}
			fmt.Fprintf(&b, "• %s — %s\n", s.Name, s.Description)
		}
		return strings.TrimSpace(b.String()), true
	}
	type trigger struct {
		text  string
		spec  ExpansionToolSpec
		alias bool
	}
	var triggers []trigger
	for _, s := range Expansion60Specs() {
		triggers = append(triggers, trigger{s.Name, s, false})
		for _, a := range s.Aliases {
			triggers = append(triggers, trigger{fold(a), s, true})
		}
	}
	sort.Slice(triggers, func(i, j int) bool { return len([]rune(triggers[i].text)) > len([]rune(triggers[j].text)) })
	for _, tr := range triggers {
		seps := []string{":", " "}
		if tr.alias {
			// Alias en lenguaje natural solo con «:»: «lista de mercado
			// para la semana» es conversación, no una orden.
			seps = []string{":"}
		}
		for _, sep := range seps {
			prefix := tr.text + sep
			if strings.HasPrefix(low, prefix) {
				runes := []rune(trimmed)
				payload := strings.TrimSpace(string(runes[len([]rune(prefix)):]))
				if payload == "" {
					return "Faltan datos. Ejemplo: «" + tr.spec.Example + "»", true
				}
				out, err := tr.spec.Run(payload)
				if err != nil {
					return fmt.Sprintf("Error en `%s`: %s. Ejemplo: «%s»", tr.spec.Name, err.Error(), tr.spec.Example), true
				}
				return out, true
			}
		}
	}
	return "", false
}

func Expansion60Specs() []ExpansionToolSpec {
	return []ExpansionToolSpec{
		// Hogar, cocina y compras
		{"Hogar, cocina y compras", "escalar-receta", []string{"escala receta", "ajustar receta"}, "Escala ingredientes de una receta entre porciones", "escalar-receta: de=4, a=6 | arroz:400 | pollo:600", xEscalarReceta},
		{"Hogar, cocina y compras", "comparador-precio-unitario", []string{"precio por unidad", "comparar precios"}, "Compara ofertas por precio por unidad y declara la más barata", "comparador-precio-unitario: A:10000/500 | B:18000/1000", xPrecioUnitario},
		{"Hogar, cocina y compras", "inventario-vencimientos", []string{"vencimientos despensa"}, "Ordena productos por vencimiento y marca vencidos o próximos (umbral_dias, 7 por defecto)", "inventario-vencimientos: hoy=2026-12-16, umbral_dias=7 | leche:2026-12-18 | arroz:2027-06-01", func(p string) (string, error) { return xVencimientosMode(p, true) }},
		{"Hogar, cocina y compras", "costo-porcion", []string{"costo por porción"}, "Costo total y por porción desde ingredientes con costo", "costo-porcion: porciones=4 | arroz:4000 | pollo:12000 | verduras:4000", xCostoPorcion},
		{"Hogar, cocina y compras", "lista-mercado-agrupada", []string{"lista de mercado"}, "Agrupa y suma una lista de mercado por producto", "lista-mercado-agrupada: arroz:2 | leche:1 | arroz:1 | huevos:12", xListaMercado},
		// Campo y agua
		{"Campo, agua y terreno", "caudal-riego", []string{"caudal de riego"}, "Volumen y lámina de riego desde caudal, tiempo y área", "caudal-riego: caudal_lps=2, horas=3, area_ha=0.5", xCaudalRiego},
		{"Campo, agua y terreno", "lluvia-captacion-techo", []string{"captación de lluvia"}, "Litros captables de un techo según lluvia, área y eficiencia", "lluvia-captacion-techo: lluvia_mm=20, techo_m2=80, eficiencia=0.85", xLluviaTecho},
		{"Campo, agua y terreno", "mezcla-aspersora", []string{"mezcla en aspersora"}, "Producto por tanque y número de tanques según dosis y volumen", "mezcla-aspersora: dosis_ml_l=2, tanque_l=20, volumen_total_l=200", xMezclaAspersora},
		{"Campo, agua y terreno", "area-poligono-coordenadas", []string{"área de polígono"}, "Área aproximada en hectáreas de un polígono lat/lon", "area-poligono-coordenadas: 4.27,-75.90 | 4.27,-75.89 | 4.28,-75.89 | 4.28,-75.90", xAreaPoligono},
		{"Campo, agua y terreno", "pendiente-terreno", []string{"pendiente del terreno"}, "Pendiente % y grados desde desnivel y distancia horizontal", "pendiente-terreno: desnivel_m=12, distancia_m=80", xPendiente},
		// Negocio
		{"Negocio y ventas", "precio-venta-margen", []string{"precio con margen"}, "Precio de venta para un margen bruto objetivo, con impuesto opcional", "precio-venta-margen: costo=7000, margen=30%, impuesto=19%", xPrecioMargen},
		{"Negocio y ventas", "punto-reorden", []string{"punto de reorden"}, "Punto de reorden con demanda diaria, plazo y colchón", "punto-reorden: demanda_dia=12, plazo_dias=5, colchon=20", xPuntoReorden},
		{"Negocio y ventas", "abc-inventario", []string{"clasificación abc"}, "Clasifica productos A/B/C por valor acumulado", "abc-inventario: A:500 | B:300 | C:120 | D:50 | E:30", xABC},
		{"Negocio y ventas", "cotizacion-items", []string{"cotización por ítems"}, "Total de cotización por cantidad, precio, descuento e impuesto", "cotizacion-items: descuento=10%, impuesto=19% | café:2x50000 | envío:1x15000", xCotizacion},
		{"Negocio y ventas", "conversion-ventas", []string{"conversión de ventas"}, "Tasa de conversión, ticket y ventas necesarias para una meta", "conversion-ventas: visitas=1000, ventas=35, ingresos=1750000, meta_ventas=50", xConversion},
		// Datos y oficina
		{"Datos y oficina", "csv-a-json", []string{"convertir csv a json"}, "Convierte CSV/TSV con encabezados a JSON", "csv-a-json: nombre,valor\ncafé,10\nroya,3", xCSVJSON},
		{"Datos y oficina", "json-a-csv", []string{"convertir json a csv"}, "Convierte arreglo JSON de objetos a CSV", `json-a-csv: [{"nombre":"café","valor":10},{"nombre":"roya","valor":3}]`, xJSONCSV},
		{"Datos y oficina", "ordenar-csv-columna", []string{"ordenar csv"}, "Ordena filas CSV por una columna numérica o de texto", "ordenar-csv-columna: columna=valor, orden=desc | nombre,valor\ncafé,10\nroya,30", xOrdenarCSV},
		{"Datos y oficina", "filtrar-csv-igual", []string{"filtrar csv"}, "Filtra filas CSV donde una columna iguala un valor", "filtrar-csv-igual: columna=zona, valor=norte | finca,zona\nA,norte\nB,sur", xFiltrarCSV},
		{"Datos y oficina", "perfil-csv-vacios", []string{"celdas vacías csv"}, "Cuenta filas, columnas, vacíos y únicos por columna CSV", "perfil-csv-vacios: nombre,valor\ncafé,10\nroya,\n,3", xPerfilCSV},
		// Texto
		{"Texto y documentos", "ordenar-lineas-texto", []string{"ordenar líneas"}, "Ordena líneas alfabéticamente, con opción de quitar duplicadas", "ordenar-lineas-texto: unicas=si | roya\ncafé\nroya\nsuelo", xOrdenarLineas},
		{"Texto y documentos", "numerar-lineas", []string{"numerar líneas"}, "Numera líneas de un texto", "numerar-lineas: primera\nsegunda\ntercera", xNumerarLineas},
		{"Texto y documentos", "reemplazar-texto", []string{"buscar y reemplazar"}, "Reemplazo literal contando ocurrencias", "reemplazar-texto: buscar=café, reemplazar=Café | el café y otro café", xReemplazar},
		{"Texto y documentos", "iniciales-nombre", []string{"iniciales del nombre"}, "Iniciales y forma corta de un nombre", "iniciales-nombre: Lucas Mateo Tabares Franco", xIniciales},
		{"Texto y documentos", "envolver-texto", []string{"ajustar ancho texto"}, "Envuelve texto a un ancho máximo sin partir palabras", "envolver-texto: ancho=24 | Chase trabaja sin internet y sin gastar tokens en lo frecuente", xEnvolver},
		// Código y web
		{"Código y web", "color-hex-rgb-hsl", []string{"convertir color"}, "Convierte color HEX a RGB y HSL", "color-hex-rgb-hsl: #7ac74f", xColor},
		{"Código y web", "contraste-wcag", []string{"contraste de color"}, "Razón de contraste WCAG entre dos colores HEX", "contraste-wcag: texto=#111111, fondo=#ffffff", xContraste},
		{"Código y web", "subred-cidr", []string{"calculadora cidr"}, "Red, broadcast, máscara y hosts útiles de un CIDR IPv4", "subred-cidr: 192.168.1.10/24", xCIDR},
		{"Código y web", "semver-comparar", []string{"comparar versiones"}, "Compara versiones semánticas y declara la mayor", "semver-comparar: 0.21.16 | 0.22.0", xSemver},
		{"Código y web", "query-string-parse", []string{"parámetros de url"}, "Desarma parámetros de una URL o query string", "query-string-parse: https://example.com/buscar?q=café&pagina=2", xQuery},
		// Tiempo y productividad
		{"Tiempo y productividad", "pomodoro-plan", []string{"plan pomodoro"}, "Bloques de foco y descanso para una jornada", "pomodoro-plan: minutos=180, foco=25, descanso=5", xPomodoro},
		{"Tiempo y productividad", "priorizar-ice", []string{"priorizar tareas ice"}, "Prioriza tareas por impacto, confianza y facilidad", "priorizar-ice: A:9,8,6 | B:7,9,9 | C:10,5,4", xICE},
		{"Tiempo y productividad", "estimacion-pert", []string{"estimación pert"}, "Estimación PERT optimista/probable/pesimista con desviación", "estimacion-pert: optimista=2, probable=5, pesimista=11", xPERT},
		{"Tiempo y productividad", "capacidad-semana", []string{"capacidad semanal"}, "Capacidad real semanal descontando reuniones y colchón", "capacidad-semana: horas_dia=8, dias=5, reuniones=6, colchon=20%", xCapacidad},
		{"Tiempo y productividad", "vencimientos-ordenados", []string{"ordenar vencimientos"}, "Ordena compromisos por fecha y días restantes", "vencimientos-ordenados: hoy=2026-12-16 | pago:2026-12-20 | informe:2026-12-18", func(p string) (string, error) { return xVencimientosMode(p, false) }},
		// Finanzas personales
		{"Finanzas personales", "presupuesto-503020", []string{"presupuesto 50 30 20"}, "Reparte ingreso en necesidades, gustos y ahorro 50/30/20", "presupuesto-503020: ingreso=3000000", x503020},
		{"Finanzas personales", "fondo-emergencia", []string{"fondo de emergencia"}, "Meta y meses para un fondo de emergencia", "fondo-emergencia: gasto_mes=1500000, meses=6, actual=2000000, aporte=500000", xFondo},
		{"Finanzas personales", "suscripciones-anual", []string{"costo suscripciones"}, "Costo mensual y anual de suscripciones", "suscripciones-anual: música:15000 | nube:30000 | video:25000", xSuscripciones},
		{"Finanzas personales", "precio-hora-servicio", []string{"precio por hora"}, "Precio hora desde ingreso meta, horas facturables y costos", "precio-hora-servicio: meta_mes=4000000, horas_facturables=80, costos_mes=600000, impuesto=10%", xPrecioHora},
		{"Finanzas personales", "flujo-caja-simple", []string{"flujo de caja"}, "Flujo neto y acumulado desde ingresos y egresos por periodo", "flujo-caja-simple: ene:3000000-2200000 | feb:3200000-2400000 | mar:2800000-2600000", xFlujo},
		// Educación
		{"Educación y estudio", "nota-necesaria", []string{"nota que necesito"}, "Nota necesaria en lo que falta para alcanzar una meta", "nota-necesaria: meta=4.0, acumulado=3.6, peso_falta=40%, escala=5", xNotaNecesaria},
		{"Educación y estudio", "asistencia-porcentaje", []string{"porcentaje asistencia"}, "Asistencia actual y faltas permitidas para un mínimo", "asistencia-porcentaje: clases=40, asistidas=34, minimo=80%", xAsistencia},
		{"Educación y estudio", "plan-repaso-espaciado", []string{"repaso espaciado"}, "Fechas de repaso espaciado 1/3/7/14/30 días", "plan-repaso-espaciado: inicio=2026-12-16", xRepaso},
		{"Educación y estudio", "tiempo-lectura-libro", []string{"tiempo de lectura"}, "Horas y días para leer un libro según ritmo diario", "tiempo-lectura-libro: paginas=320, paginas_hora=25, horas_dia=1", xLecturaLibro},
		{"Educación y estudio", "escala-notas", []string{"convertir nota"}, "Convierte una nota entre escalas y a porcentaje", "escala-notas: nota=4.2, de=5, a=100", xEscalaNotas},
		// Viajes y movilidad
		{"Viajes y movilidad", "distancia-coordenadas", []string{"distancia gps"}, "Distancia haversine entre dos coordenadas", "distancia-coordenadas: 4.2699,-75.9000 | 4.6097,-74.0817", xDistanciaGPS},
		{"Viajes y movilidad", "reparto-combustible", []string{"repartir gasolina"}, "Costo de combustible repartido entre pasajeros", "reparto-combustible: distancia_km=300, consumo_km_l=12, precio_l=16000, personas=4", xRepartoCombustible},
		{"Viajes y movilidad", "costo-parqueadero", []string{"costo parqueadero"}, "Costo de parqueadero por fracción y tope diario opcional", "costo-parqueadero: minutos=190, fraccion_min=30, precio_fraccion=2500, tope_dia=20000", xParqueadero},
		{"Viajes y movilidad", "velocidad-tramos", []string{"velocidad media tramos"}, "Velocidad media real por tramos distancia/velocidad", "velocidad-tramos: 60@60 | 40@40", xVelocidadTramos},
		{"Viajes y movilidad", "presupuesto-peajes", []string{"presupuesto peajes"}, "Total de peajes ida y vuelta por vehículo", "presupuesto-peajes: ida_vuelta=si | peaje1:12000 | peaje2:15000", xPeajes},
		// Seguridad y privacidad
		{"Seguridad y privacidad", "entropia-clave", []string{"entropía contraseña"}, "Entropía aproximada de una clave sin guardarla ni repetirla", "entropia-clave: longitud=16, minusculas=si, mayusculas=si, numeros=si, simbolos=si", xEntropia},
		{"Seguridad y privacidad", "enmascarar-pii", []string{"enmascarar datos"}, "Enmascara correos, teléfonos largos y tarjetas en un texto", "enmascarar-pii: Escribe a ana@example.com o al 3001234567", xEnmascararPII},
		{"Seguridad y privacidad", "detectar-pii", []string{"detectar datos personales"}, "Cuenta posibles correos, teléfonos, tarjetas y URLs con credenciales", "detectar-pii: ana@example.com 3001234567 https://user:pass@example.com", xDetectarPII},
		{"Seguridad y privacidad", "permisos-unix", []string{"permisos chmod"}, "Traduce permisos Unix entre octal y simbólico", "permisos-unix: 754", xPermisosUnix},
		{"Seguridad y privacidad", "riesgo-url", []string{"riesgo de enlace"}, "Señales locales de riesgo en una URL, sin abrirla", "riesgo-url: http://192.168.0.1/login?password=x", xRiesgoURL},
		// Energía y ambiente
		{"Energía y ambiente", "consumo-electrico", []string{"consumo eléctrico"}, "kWh y costo de un aparato según potencia y uso", "consumo-electrico: vatios=1200, horas_dia=3, dias=30, precio_kwh=800", xConsumoElectrico},
		{"Energía y ambiente", "bateria-respaldo", []string{"batería de respaldo"}, "Horas de respaldo de una batería con eficiencia e inversor", "bateria-respaldo: wh=2000, carga_w=250, eficiencia=0.85", xBateria},
		{"Energía y ambiente", "panel-solar-estimado", []string{"estimar panel solar"}, "Energía diaria estimada con horas sol y pérdidas declaradas", "panel-solar-estimado: kwp=2, horas_sol=4.5, perdidas=20%", xPanelSolar},
		{"Energía y ambiente", "agua-tanque-dias", []string{"días de agua tanque"}, "Días de autonomía de un tanque según consumo diario", "agua-tanque-dias: tanque_l=1000, personas=4, litros_persona_dia=80", xAguaTanque},
		{"Energía y ambiente", "huella-km-factor", []string{"huella por km"}, "Emisiones estimadas usando un factor que el usuario declara", "huella-km-factor: km=300, factor_kg_km=0.18", xHuellaKM},
	}
}

// --- helpers ---
func xKV(payload string) (map[string]string, string) {
	head, body := payload, ""
	if i := strings.Index(payload, "|"); i >= 0 {
		head, body = payload[:i], payload[i+1:]
	}
	return mKV(head), strings.TrimSpace(body)
}
func xNeed(kv map[string]string, keys ...string) (float64, error) { return mNeed(kv, keys...) }
func xPos(v float64, name string) error {
	if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%s debe ser mayor que cero", name)
	}
	return nil
}
func xItems(body string) [][2]string {
	var out [][2]string
	for _, p := range mParts(body) {
		if i := strings.LastIndex(p, ":"); i > 0 {
			out = append(out, [2]string{strings.TrimSpace(p[:i]), strings.TrimSpace(p[i+1:])})
		}
	}
	return out
}
func xNum(s string) (float64, error) {
	if v, ok := mParseNum(strings.TrimSpace(s)); ok {
		return v, nil
	}
	return 0, fmt.Errorf("número no válido: %q", s)
}
func xPct(v float64) float64 {
	if v > 1 {
		return v / 100
	}
	return v
}

// --- hogar ---
func xEscalarReceta(p string) (string, error) {
	kv, body := xKV(p)
	de, err := xNeed(kv, "de")
	if err != nil {
		return "", err
	}
	a, err := xNeed(kv, "a")
	if err != nil {
		return "", err
	}
	if err := xPos(de, "de"); err != nil {
		return "", err
	}
	if err := xPos(a, "a"); err != nil {
		return "", err
	}
	items := xItems(body)
	if len(items) == 0 {
		return "", fmt.Errorf("faltan ingredientes nombre:cantidad")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Receta de %s a %s porciones (factor %s):\n", mF(de), mF(a), mF(a/de))
	for _, it := range items {
		v, err := xNum(it[1])
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "• %s: %s → %s\n", it[0], mF(v), mF(v*a/de))
	}
	return strings.TrimSpace(b.String()), nil
}
func xPrecioUnitario(p string) (string, error) {
	type offer struct {
		name       string
		price, qty float64
	}
	var offers []offer
	for _, it := range xItems(p) {
		parts := strings.Split(it[1], "/")
		if len(parts) != 2 {
			return "", fmt.Errorf("formato nombre:precio/cantidad")
		}
		price, err1 := xNum(parts[0])
		qty, err2 := xNum(parts[1])
		if err1 != nil || err2 != nil || qty <= 0 {
			return "", fmt.Errorf("oferta no válida: %s", it[0])
		}
		offers = append(offers, offer{it[0], price, qty})
	}
	if len(offers) < 2 {
		return "", fmt.Errorf("se necesitan al menos dos ofertas")
	}
	sort.Slice(offers, func(i, j int) bool { return offers[i].price/offers[i].qty < offers[j].price/offers[j].qty })
	var b strings.Builder
	for _, o := range offers {
		fmt.Fprintf(&b, "• %s: %s por unidad\n", o.name, mF(o.price/o.qty))
	}
	fmt.Fprintf(&b, "Más barata por unidad: %s.", offers[0].name)
	return b.String(), nil
}
func xVencimientosMode(p string, marcar bool) (string, error) {
	kv, body := xKV(p)
	hoy := time.Now()
	hoy = time.Date(hoy.Year(), hoy.Month(), hoy.Day(), 0, 0, 0, 0, time.UTC)
	umbral := 7.0
	if v, ok := mKVNum(kv, "umbral_dias"); ok {
		umbral = v
	}
	if raw := kv["hoy"]; raw != "" {
		t, ok := mDate(raw)
		if !ok {
			return "", fmt.Errorf("hoy debe ser AAAA-MM-DD")
		}
		hoy = t
	}
	type item struct {
		name string
		date time.Time
	}
	var items []item
	for _, it := range xItems(body) {
		t, ok := mDate(it[1])
		if !ok {
			return "", fmt.Errorf("fecha no válida para %s", it[0])
		}
		items = append(items, item{it[0], t})
	}
	if len(items) == 0 {
		return "", fmt.Errorf("faltan nombre:AAAA-MM-DD")
	}
	sort.Slice(items, func(i, j int) bool { return items[i].date.Before(items[j].date) })
	var b strings.Builder
	for _, it := range items {
		fecha := time.Date(it.date.Year(), it.date.Month(), it.date.Day(), 0, 0, 0, 0, time.UTC)
		days := int(fecha.Sub(hoy).Hours() / 24)
		estado := fmt.Sprintf("en %d días", days)
		if days < 0 {
			estado = fmt.Sprintf("vencido hace %d días", -days)
		} else if days == 0 {
			estado = "vence hoy"
		}
		if marcar && days >= 0 && float64(days) <= umbral {
			estado += " ⚠ próximo"
		}
		if marcar && days < 0 {
			estado += " ⚠ vencido"
		}
		fmt.Fprintf(&b, "• %s: %s (%s)\n", it.name, it.date.Format("2006-01-02"), estado)
	}
	return strings.TrimSpace(b.String()), nil
}
func xCostoPorcion(p string) (string, error) {
	kv, body := xKV(p)
	porciones, err := xNeed(kv, "porciones")
	if err != nil {
		return "", err
	}
	if err := xPos(porciones, "porciones"); err != nil {
		return "", err
	}
	total := 0.0
	for _, it := range xItems(body) {
		v, err := xNum(it[1])
		if err != nil {
			return "", err
		}
		total += v
	}
	if total <= 0 {
		return "", fmt.Errorf("faltan costos nombre:valor")
	}
	return fmt.Sprintf("Costo total: %s. Por porción (%s): %s.", mF(total), mF(porciones), mF(total/porciones)), nil
}
func xListaMercado(p string) (string, error) {
	sums := map[string]float64{}
	display := map[string]string{}
	var keys []string
	for _, it := range xItems(p) {
		v, err := xNum(it[1])
		if err != nil {
			return "", err
		}
		if v < 0 {
			return "", fmt.Errorf("cantidad negativa: %s", it[0])
		}
		key := fold(it[0])
		if _, ok := sums[key]; !ok {
			keys = append(keys, key)
			display[key] = it[0]
		}
		sums[key] += v
	}
	names := keys
	if len(names) == 0 {
		return "", fmt.Errorf("faltan producto:cantidad")
	}
	sort.Strings(names)
	var b strings.Builder
	for _, n := range names {
		fmt.Fprintf(&b, "• %s: %s\n", display[n], mF(sums[n]))
	}
	return strings.TrimSpace(b.String()), nil
}

// --- campo ---
func xCaudalRiego(p string) (string, error) {
	kv := mKV(p)
	caudal, err := xNeed(kv, "caudal_lps")
	if err != nil {
		return "", err
	}
	horas, err := xNeed(kv, "horas")
	if err != nil {
		return "", err
	}
	area, err := xNeed(kv, "area_ha")
	if err != nil {
		return "", err
	}
	if caudal < 0 || horas < 0 || area <= 0 {
		return "", fmt.Errorf("caudal/horas no negativos y area_ha mayor que cero")
	}
	litros := caudal * horas * 3600
	mm := litros / (area * 10000)
	return fmt.Sprintf("Volumen: %s litros (%s m³). Lámina sobre %s ha: %s mm.", mF(litros), mF(litros/1000), mF(area), mF(mm)), nil
}
func xLluviaTecho(p string) (string, error) {
	kv := mKV(p)
	lluvia, err := xNeed(kv, "lluvia_mm")
	if err != nil {
		return "", err
	}
	techo, err := xNeed(kv, "techo_m2")
	if err != nil {
		return "", err
	}
	ef, _ := mKVNum(kv, "eficiencia")
	if ef == 0 {
		ef = 0.85
	}
	ef = xPct(ef)
	if lluvia < 0 || techo <= 0 || ef < 0 || ef > 1 {
		return "", fmt.Errorf("lluvia no negativa, techo mayor que cero y eficiencia entre 0 y 1 (o %%)")
	}
	return fmt.Sprintf("Captación estimada: %s litros (eficiencia %s).", mF(lluvia*techo*ef), mF(ef)), nil
}
func xMezclaAspersora(p string) (string, error) {
	kv := mKV(p)
	dosis, err := xNeed(kv, "dosis_ml_l")
	if err != nil {
		return "", err
	}
	tanque, err := xNeed(kv, "tanque_l")
	if err != nil {
		return "", err
	}
	total, err := xNeed(kv, "volumen_total_l")
	if err != nil {
		return "", err
	}
	if dosis < 0 || tanque <= 0 || total <= 0 {
		return "", fmt.Errorf("dosis no negativa y volúmenes mayores que cero")
	}
	return fmt.Sprintf("Por tanque de %s L: %s ml. Tanques: %s. Producto total: %s ml. Sigue siempre la etiqueta del producto.", mF(tanque), mF(dosis*tanque), mF(math.Ceil(total/tanque)), mF(dosis*total)), nil
}
func xAreaPoligono(p string) (string, error) {
	parts := mParts(p)
	if len(parts) < 3 {
		return "", fmt.Errorf("se necesitan al menos 3 coordenadas lat,lon")
	}
	type pt struct{ lat, lon float64 }
	var pts []pt
	for _, part := range parts {
		xy := strings.Split(part, ",")
		if len(xy) != 2 {
			return "", fmt.Errorf("coordenada no válida: %s", part)
		}
		lat, err1 := xNum(xy[0])
		lon, err2 := xNum(xy[1])
		if err1 != nil || err2 != nil {
			return "", fmt.Errorf("coordenada no válida: %s", part)
		}
		pts = append(pts, pt{lat, lon})
	}
	lat0 := pts[0].lat * math.Pi / 180
	area := 0.0
	for i := range pts {
		j := (i + 1) % len(pts)
		x1 := pts[i].lon * 111320 * math.Cos(lat0)
		y1 := pts[i].lat * 110540
		x2 := pts[j].lon * 111320 * math.Cos(lat0)
		y2 := pts[j].lat * 110540
		area += x1*y2 - x2*y1
	}
	area = math.Abs(area) / 2
	return fmt.Sprintf("Área aproximada: %s m² = %s ha. Aproximación plana local; para linderos legales manda medición topográfica.", mF(area), mF(area/10000)), nil
}
func xPendiente(p string) (string, error) {
	kv := mKV(p)
	desnivel, err := xNeed(kv, "desnivel_m")
	if err != nil {
		return "", err
	}
	dist, err := xNeed(kv, "distancia_m")
	if err != nil {
		return "", err
	}
	if err := xPos(dist, "distancia_m"); err != nil {
		return "", err
	}
	return fmt.Sprintf("Pendiente: %s%% (%s°).", mF(desnivel/dist*100), mF(math.Atan(desnivel/dist)*180/math.Pi)), nil
}

// --- negocio ---
func xPrecioMargen(p string) (string, error) {
	kv := mKV(p)
	costo, err := xNeed(kv, "costo")
	if err != nil {
		return "", err
	}
	margen, err := xNeed(kv, "margen")
	if err != nil {
		return "", err
	}
	margen = xPct(margen)
	if margen >= 1 {
		return "", fmt.Errorf("margen debe ser menor que 100%%")
	}
	if costo <= 0 || margen < 0 {
		return "", fmt.Errorf("costo mayor que cero y margen no negativo")
	}
	precio := costo / (1 - margen)
	impuesto, _ := mKVNum(kv, "impuesto")
	impuesto = xPct(impuesto)
	return fmt.Sprintf("Precio sin impuesto: %s. Con impuesto %s: %s. Ganancia bruta: %s.", mF(precio), mF(impuesto*100)+"%", mF(precio*(1+impuesto)), mF(precio-costo)), nil
}
func xPuntoReorden(p string) (string, error) {
	kv := mKV(p)
	demanda, err := xNeed(kv, "demanda_dia")
	if err != nil {
		return "", err
	}
	plazo, err := xNeed(kv, "plazo_dias")
	if err != nil {
		return "", err
	}
	colchon, _ := mKVNum(kv, "colchon")
	return fmt.Sprintf("Punto de reorden: %s unidades (demanda en plazo %s + colchón %s).", mF(math.Ceil(demanda*plazo+colchon)), mF(demanda*plazo), mF(colchon)), nil
}
func xABC(p string) (string, error) {
	type item struct {
		name  string
		value float64
	}
	var items []item
	total := 0.0
	for _, it := range xItems(p) {
		v, err := xNum(it[1])
		if err != nil {
			return "", err
		}
		items = append(items, item{it[0], v})
		total += v
	}
	if total <= 0 {
		return "", fmt.Errorf("faltan producto:valor")
	}
	sort.Slice(items, func(i, j int) bool { return items[i].value > items[j].value })
	acc := 0.0
	var b strings.Builder
	for _, it := range items {
		if it.value <= 0 {
			return "", fmt.Errorf("valor no positivo: %s", it.name)
		}
		prev := acc / total * 100
		acc += it.value
		pct := acc / total * 100
		clase := "C"
		if prev < 80 {
			clase = "A"
		} else if prev < 95 {
			clase = "B"
		}
		fmt.Fprintf(&b, "• %s: %s (%s%% acumulado) → %s\n", it.name, mF(it.value), mF(pct), clase)
	}
	return strings.TrimSpace(b.String()), nil
}
func xCotizacion(p string) (string, error) {
	kv, body := xKV(p)
	descuento, _ := mKVNum(kv, "descuento")
	impuesto, _ := mKVNum(kv, "impuesto")
	subtotal := 0.0
	var b strings.Builder
	for _, it := range xItems(body) {
		parts := strings.Split(strings.ToLower(it[1]), "x")
		if len(parts) != 2 {
			return "", fmt.Errorf("formato nombre:cantidadxprecio")
		}
		qty, err1 := xNum(parts[0])
		price, err2 := xNum(parts[1])
		if err1 != nil || err2 != nil {
			return "", fmt.Errorf("ítem no válido: %s", it[0])
		}
		subtotal += qty * price
		fmt.Fprintf(&b, "• %s: %s × %s = %s\n", it[0], mF(qty), mF(price), mF(qty*price))
	}
	if subtotal <= 0 {
		return "", fmt.Errorf("faltan ítems")
	}
	descuento, impuesto = xPct(descuento), xPct(impuesto)
	base := subtotal * (1 - descuento)
	fmt.Fprintf(&b, "Subtotal: %s. Descuento: %s. Impuesto: %s. Total: %s.", mF(subtotal), mF(subtotal*descuento), mF(base*impuesto), mF(base*(1+impuesto)))
	return b.String(), nil
}
func xConversion(p string) (string, error) {
	kv := mKV(p)
	visitas, err := xNeed(kv, "visitas")
	if err != nil {
		return "", err
	}
	ventas, err := xNeed(kv, "ventas")
	if err != nil {
		return "", err
	}
	ingresos, _ := mKVNum(kv, "ingresos")
	meta, _ := mKVNum(kv, "meta_ventas")
	if visitas <= 0 || ventas < 0 || ventas > visitas {
		return "", fmt.Errorf("visitas mayor que cero y ventas entre 0 y visitas")
	}
	out := fmt.Sprintf("Conversión: %s%%.", mF(ventas/visitas*100))
	if ventas > 0 && ingresos > 0 {
		out += fmt.Sprintf(" Ticket promedio: %s.", mF(ingresos/ventas))
	}
	if meta > 0 && ventas > 0 {
		out += fmt.Sprintf(" Visitas estimadas para %s ventas al ritmo actual: %s.", mF(meta), mF(math.Ceil(meta/(ventas/visitas))))
	}
	return out, nil
}

// --- datos ---
func xReadCSV(p string) ([][]string, error) {
	p = strings.TrimSpace(p)
	if p == "" {
		return nil, fmt.Errorf("falta la tabla")
	}
	first := strings.SplitN(p, "\n", 2)[0]
	comma := ','
	if strings.Count(first, "\t") > strings.Count(first, ",") {
		comma = '\t'
	} else if strings.Count(first, ";") > strings.Count(first, ",") {
		comma = ';'
	}
	r := csv.NewReader(strings.NewReader(p))
	r.Comma = comma
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("se necesitan encabezados y al menos una fila")
	}
	return rows, nil
}
func xWriteCSV(rows [][]string) string {
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.WriteAll(rows)
	w.Flush()
	return strings.TrimSpace(b.String())
}
func xCSVJSON(p string) (string, error) {
	rows, err := xReadCSV(p)
	if err != nil {
		return "", err
	}
	seen := map[string]bool{}
	for _, h := range rows[0] {
		if seen[fold(h)] {
			return "", fmt.Errorf("encabezado duplicado: %s", h)
		}
		seen[fold(h)] = true
	}
	var objs []map[string]interface{}
	for _, row := range rows[1:] {
		obj := map[string]interface{}{}
		for i, h := range rows[0] {
			val := ""
			if i < len(row) {
				val = row[i]
			}
			if n, ok := mParseNum(val); ok && !(len(val) > 1 && val[0] == '0' && val[1] >= '0' && val[1] <= '9') {
				obj[h] = n
			} else {
				obj[h] = val
			}
		}
		objs = append(objs, obj)
	}
	raw, err := json.MarshalIndent(objs, "", "  ")
	return string(raw), err
}
func xJSONCSV(p string) (string, error) {
	var objs []map[string]interface{}
	if err := json.Unmarshal([]byte(p), &objs); err != nil {
		return "", fmt.Errorf("JSON no válido: %v", err)
	}
	if len(objs) == 0 {
		return "", fmt.Errorf("arreglo vacío")
	}
	keySet := map[string]bool{}
	for _, o := range objs {
		for k := range o {
			keySet[k] = true
		}
	}
	var keys []string
	for k := range keySet {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	rows := [][]string{keys}
	for _, o := range objs {
		row := make([]string, len(keys))
		for i, k := range keys {
			if v, ok := o[k]; ok && v != nil {
				switch v.(type) {
				case map[string]interface{}, []interface{}:
					raw, _ := json.Marshal(v)
					row[i] = string(raw)
				default:
					row[i] = fmt.Sprint(v)
				}
			}
		}
		rows = append(rows, row)
	}
	return xWriteCSV(rows), nil
}
func xColIndex(header []string, name string) (int, error) {
	for i, h := range header {
		if fold(strings.TrimSpace(h)) == fold(name) {
			return i, nil
		}
	}
	return 0, fmt.Errorf("columna no encontrada: %s", name)
}
func xOrdenarCSV(p string) (string, error) {
	kv, body := xKV(p)
	rows, err := xReadCSV(body)
	if err != nil {
		return "", err
	}
	idx, err := xColIndex(rows[0], kv["columna"])
	if err != nil {
		return "", err
	}
	desc := fold(kv["orden"]) == "desc"
	cell := func(row []string) string {
		if idx < len(row) {
			return row[idx]
		}
		return ""
	}
	sort.SliceStable(rows[1:], func(i, j int) bool {
		a, b := cell(rows[1+i]), cell(rows[1+j])
		na, oka := mParseNum(a)
		nb, okb := mParseNum(b)
		cmp := strings.Compare(a, b)
		if oka && okb {
			switch {
			case na < nb:
				cmp = -1
			case na > nb:
				cmp = 1
			default:
				cmp = 0
			}
		}
		if desc {
			return cmp > 0
		}
		return cmp < 0
	})
	return xWriteCSV(rows), nil
}
func xFiltrarCSV(p string) (string, error) {
	kv, body := xKV(p)
	rows, err := xReadCSV(body)
	if err != nil {
		return "", err
	}
	idx, err := xColIndex(rows[0], kv["columna"])
	if err != nil {
		return "", err
	}
	out := [][]string{rows[0]}
	for _, row := range rows[1:] {
		if idx < len(row) && fold(row[idx]) == fold(kv["valor"]) {
			out = append(out, row)
		}
	}
	return fmt.Sprintf("%d fila(s) coinciden.\n%s", len(out)-1, xWriteCSV(out)), nil
}
func xPerfilCSV(p string) (string, error) {
	rows, err := xReadCSV(p)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Filas de datos: %d. Columnas: %d.\n", len(rows)-1, len(rows[0]))
	for i, h := range rows[0] {
		vacios := 0
		unicos := map[string]bool{}
		for _, row := range rows[1:] {
			val := ""
			if i < len(row) {
				val = strings.TrimSpace(row[i])
			}
			if val == "" {
				vacios++
			} else {
				unicos[fold(val)] = true
			}
		}
		fmt.Fprintf(&b, "• %s: %d vacío(s), %d único(s)\n", h, vacios, len(unicos))
	}
	return strings.TrimSpace(b.String()), nil
}

// --- texto ---
func xOrdenarLineas(p string) (string, error) {
	kv, body := xKV(p)
	if body == "" {
		body = p
		kv = map[string]string{}
	}
	lines := mLines(body)
	sort.Strings(lines)
	if fold(kv["unicas"]) == "si" {
		var out []string
		for i, l := range lines {
			if i == 0 || l != lines[i-1] {
				out = append(out, l)
			}
		}
		lines = out
	}
	return strings.Join(lines, "\n"), nil
}
func xNumerarLineas(p string) (string, error) {
	lines := mLines(p)
	var b strings.Builder
	for i, l := range lines {
		fmt.Fprintf(&b, "%d. %s\n", i+1, l)
	}
	return strings.TrimSpace(b.String()), nil
}
func xReemplazar(p string) (string, error) {
	kv, body := xKV(p)
	if kv["buscar"] == "" {
		return "", fmt.Errorf("falta buscar=")
	}
	n := strings.Count(body, kv["buscar"])
	return fmt.Sprintf("%d reemplazo(s):\n%s", n, strings.ReplaceAll(body, kv["buscar"], kv["reemplazar"])), nil
}
func xIniciales(p string) (string, error) {
	words := strings.Fields(p)
	if len(words) == 0 {
		return "", fmt.Errorf("falta el nombre")
	}
	var ini []string
	for _, w := range words {
		r := []rune(w)
		ini = append(ini, strings.ToUpper(string(r[0]))+".")
	}
	if len(words) == 1 {
		return fmt.Sprintf("Iniciales: %s.", strings.Join(ini, " ")), nil
	}
	return fmt.Sprintf("Iniciales: %s. Forma corta: %s %s.", strings.Join(ini, " "), words[0], ini[len(ini)-1]), nil
}
func xEnvolver(p string) (string, error) {
	kv, body := xKV(p)
	anchoF, err := xNeed(kv, "ancho")
	if err != nil {
		return "", err
	}
	ancho := int(anchoF)
	if ancho < 10 {
		return "", fmt.Errorf("ancho mínimo 10")
	}
	var lines []string
	line := ""
	for _, w := range strings.Fields(body) {
		if line == "" {
			line = w
		} else if len([]rune(line))+1+len([]rune(w)) <= ancho {
			line += " " + w
		} else {
			lines = append(lines, line)
			line = w
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n"), nil
}

// --- código/web ---
func xParseHexColor(s string) (int, int, int, error) {
	s = strings.TrimSpace(strings.TrimPrefix(s, "#"))
	if len(s) == 3 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return 0, 0, 0, fmt.Errorf("color HEX no válido")
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("color HEX no válido")
	}
	return int(v >> 16 & 255), int(v >> 8 & 255), int(v & 255), nil
}
func xColor(p string) (string, error) {
	r, g, b, err := xParseHexColor(p)
	if err != nil {
		return "", err
	}
	rf, gf, bf := float64(r)/255, float64(g)/255, float64(b)/255
	max, min := math.Max(rf, math.Max(gf, bf)), math.Min(rf, math.Min(gf, bf))
	l := (max + min) / 2
	h, s := 0.0, 0.0
	if max != min {
		d := max - min
		if l > 0.5 {
			s = d / (2 - max - min)
		} else {
			s = d / (max + min)
		}
		switch max {
		case rf:
			h = (gf - bf) / d
			if gf < bf {
				h += 6
			}
		case gf:
			h = (bf-rf)/d + 2
		default:
			h = (rf-gf)/d + 4
		}
		h *= 60
	}
	return fmt.Sprintf("RGB(%d, %d, %d). HSL(%s°, %s%%, %s%%).", r, g, b, mF(h), mF(s*100), mF(l*100)), nil
}
func xLuminance(r, g, b int) float64 {
	f := func(v int) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*f(r) + 0.7152*f(g) + 0.0722*f(b)
}
func xContraste(p string) (string, error) {
	kv := mKV(p)
	r1, g1, b1, err := xParseHexColor(kv["texto"])
	if err != nil {
		return "", err
	}
	r2, g2, b2, err := xParseHexColor(kv["fondo"])
	if err != nil {
		return "", err
	}
	l1, l2 := xLuminance(r1, g1, b1), xLuminance(r2, g2, b2)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	ratio := (l1 + 0.05) / (l2 + 0.05)
	veredicto := "no pasa AA para texto normal"
	if ratio >= 7 {
		veredicto = "pasa AAA"
	} else if ratio >= 4.5 {
		veredicto = "pasa AA para texto normal"
	} else if ratio >= 3 {
		veredicto = "pasa AA solo para texto grande"
	}
	return fmt.Sprintf("Contraste: %s:1 — %s.", mF(ratio), veredicto), nil
}
func xCIDR(p string) (string, error) {
	ip, network, err := net.ParseCIDR(strings.TrimSpace(p))
	if err != nil || ip.To4() == nil {
		return "", fmt.Errorf("CIDR IPv4 no válido")
	}
	ones, bits := network.Mask.Size()
	var hosts int64
	if bits-ones > 1 {
		hosts = (int64(1) << (bits - ones)) - 2
	}
	broadcast := make(net.IP, 4)
	for i := 0; i < 4; i++ {
		broadcast[i] = network.IP[i] | ^network.Mask[i]
	}
	return fmt.Sprintf("Red: %s. Broadcast: %s. Máscara: %s. Hosts útiles: %d.", network.IP.String(), broadcast.String(), net.IP(network.Mask).String(), hosts), nil
}
func xSemver(p string) (string, error) {
	parts := mParts(p)
	if len(parts) != 2 {
		return "", fmt.Errorf("formato versión | versión")
	}
	parse := func(s string) ([3]int, error) {
		s = strings.TrimPrefix(strings.TrimSpace(s), "v")
		s = strings.SplitN(s, "+", 2)[0]
		s = strings.SplitN(s, "-", 2)[0]
		f := strings.Split(s, ".")
		if len(f) > 3 {
			return [3]int{}, fmt.Errorf("versión no válida")
		}
		var out [3]int
		for i, x := range f {
			n, err := strconv.Atoi(x)
			if err != nil {
				return out, fmt.Errorf("versión no válida")
			}
			out[i] = n
		}
		return out, nil
	}
	a, err1 := parse(parts[0])
	b, err2 := parse(parts[1])
	if err1 != nil || err2 != nil {
		return "", fmt.Errorf("versión no válida")
	}
	for i := 0; i < 3; i++ {
		if a[i] != b[i] {
			mayor := parts[0]
			if b[i] > a[i] {
				mayor = parts[1]
			}
			return fmt.Sprintf("Mayor: %s.", mayor), nil
		}
	}
	preA := strings.Contains(strings.SplitN(parts[0], "+", 2)[0], "-")
	preB := strings.Contains(strings.SplitN(parts[1], "+", 2)[0], "-")
	if preA != preB {
		mayor := parts[0]
		if preA {
			mayor = parts[1]
		}
		return fmt.Sprintf("Mayor: %s (una versión final supera a su prerelease).", mayor), nil
	}
	return "Son la misma versión base.", nil
}
func xQuery(p string) (string, error) {
	raw := strings.TrimSpace(p)
	if i := strings.Index(raw, "?"); i >= 0 {
		raw = raw[i+1:]
	}
	vals, err := url.ParseQuery(raw)
	if err != nil {
		return "", err
	}
	if len(vals) == 0 {
		return "Sin parámetros.", nil
	}
	var keys []string
	for k := range vals {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		val := strings.Join(vals[k], ", ")
		lowK := fold(k)
		if strings.Contains(lowK, "token") || strings.Contains(lowK, "password") || strings.Contains(lowK, "clave") || strings.Contains(lowK, "secret") {
			val = "***"
		}
		fmt.Fprintf(&b, "• %s = %s\n", k, val)
	}
	return strings.TrimSpace(b.String()), nil
}
