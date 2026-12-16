package tools

import (
	"fmt"
	"math"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// --- tiempo ---
func xPomodoro(p string) (string, error) {
	kv := mKV(p)
	minutos, err := xNeed(kv, "minutos")
	if err != nil {
		return "", err
	}
	foco, _ := mKVNum(kv, "foco")
	if foco == 0 {
		foco = 25
	}
	descanso, _ := mKVNum(kv, "descanso")
	if descanso == 0 {
		descanso = 5
	}
	if minutos <= 0 || foco <= 0 || descanso < 0 {
		return "", fmt.Errorf("minutos y foco mayores que cero")
	}
	ciclos := int(minutos / (foco + descanso))
	resto := minutos - float64(ciclos)*(foco+descanso)
	return fmt.Sprintf("%d ciclo(s) completos de %s+%s min. Foco total: %s min. Resto: %s min.", ciclos, mF(foco), mF(descanso), mF(float64(ciclos)*foco), mF(resto)), nil
}
func xICE(p string) (string, error) {
	type item struct {
		name  string
		score float64
	}
	var items []item
	for _, it := range xItems(p) {
		ns := mNums(it[1])
		if len(ns) != 3 {
			return "", fmt.Errorf("formato nombre:impacto,confianza,facilidad")
		}
		items = append(items, item{it[0], ns[0] * ns[1] * ns[2]})
	}
	if len(items) == 0 {
		return "", fmt.Errorf("faltan tareas")
	}
	sort.Slice(items, func(i, j int) bool { return items[i].score > items[j].score })
	var b strings.Builder
	for i, it := range items {
		fmt.Fprintf(&b, "%d. %s — ICE %s\n", i+1, it.name, mF(it.score))
	}
	return strings.TrimSpace(b.String()), nil
}
func xPERT(p string) (string, error) {
	kv := mKV(p)
	o, err := xNeed(kv, "optimista")
	if err != nil {
		return "", err
	}
	m, err := xNeed(kv, "probable")
	if err != nil {
		return "", err
	}
	pes, err := xNeed(kv, "pesimista")
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Estimación PERT: %s. Desviación estándar: %s.", mF((o+4*m+pes)/6), mF((pes-o)/6)), nil
}
func xCapacidad(p string) (string, error) {
	kv := mKV(p)
	horas, err := xNeed(kv, "horas_dia")
	if err != nil {
		return "", err
	}
	dias, err := xNeed(kv, "dias")
	if err != nil {
		return "", err
	}
	reuniones, _ := mKVNum(kv, "reuniones")
	colchon, _ := mKVNum(kv, "colchon")
	colchon = xPct(colchon)
	if horas <= 0 || dias <= 0 || reuniones < 0 || colchon < 0 || colchon >= 1 {
		return "", fmt.Errorf("horas/días mayores que cero y colchón menor que 100%%")
	}
	bruta := horas * dias
	util := (bruta - reuniones) * (1 - colchon)
	return fmt.Sprintf("Capacidad bruta: %s h. Útil tras reuniones y colchón: %s h.", mF(bruta), mF(util)), nil
}

// --- finanzas ---
func x503020(p string) (string, error) {
	ingreso, err := xNeed(mKV(p), "ingreso")
	if err != nil {
		return "", err
	}
	if ingreso <= 0 {
		return "", fmt.Errorf("ingreso mayor que cero")
	}
	return fmt.Sprintf("Necesidades 50%%: %s. Gustos 30%%: %s. Ahorro/deuda 20%%: %s. Guía ajustable, no una obligación.", mF(ingreso*0.5), mF(ingreso*0.3), mF(ingreso*0.2)), nil
}
func xFondo(p string) (string, error) {
	kv := mKV(p)
	gasto, err := xNeed(kv, "gasto_mes")
	if err != nil {
		return "", err
	}
	meses, err := xNeed(kv, "meses")
	if err != nil {
		return "", err
	}
	actual, _ := mKVNum(kv, "actual")
	aporte, _ := mKVNum(kv, "aporte")
	if gasto <= 0 || meses <= 0 || actual < 0 || aporte < 0 {
		return "", fmt.Errorf("gasto y meses mayores que cero")
	}
	meta := gasto * meses
	falta := math.Max(0, meta-actual)
	out := fmt.Sprintf("Meta: %s. Ya tienes: %s. Faltan: %s.", mF(meta), mF(actual), mF(falta))
	if aporte > 0 && falta > 0 {
		out += fmt.Sprintf(" A %s por mes: %s meses.", mF(aporte), mF(math.Ceil(falta/aporte)))
	}
	return out, nil
}
func xSuscripciones(p string) (string, error) {
	total := 0.0
	var b strings.Builder
	for _, it := range xItems(p) {
		v, err := xNum(it[1])
		if err != nil {
			return "", err
		}
		total += v
		fmt.Fprintf(&b, "• %s: %s/mes\n", it[0], mF(v))
	}
	if total <= 0 {
		return "", fmt.Errorf("faltan nombre:valor_mensual")
	}
	fmt.Fprintf(&b, "Total: %s/mes, %s/año.", mF(total), mF(total*12))
	return b.String(), nil
}
func xPrecioHora(p string) (string, error) {
	kv := mKV(p)
	meta, err := xNeed(kv, "meta_mes")
	if err != nil {
		return "", err
	}
	horas, err := xNeed(kv, "horas_facturables")
	if err != nil {
		return "", err
	}
	costos, _ := mKVNum(kv, "costos_mes")
	impuesto, _ := mKVNum(kv, "impuesto")
	impuesto = xPct(impuesto)
	if impuesto >= 1 {
		return "", fmt.Errorf("impuesto debe ser menor que 100%%")
	}
	if meta <= 0 || horas <= 0 || costos < 0 {
		return "", fmt.Errorf("meta y horas_facturables mayores que cero")
	}
	precio := (meta + costos) / (1 - impuesto) / horas
	return fmt.Sprintf("Precio hora mínimo estimado: %s (meta %s + costos %s, impuesto %s%%, %s h facturables).", mF(precio), mF(meta), mF(costos), mF(impuesto*100), mF(horas)), nil
}
func xFlujo(p string) (string, error) {
	acum := 0.0
	var b strings.Builder
	for _, it := range xItems(p) {
		parts := strings.Split(it[1], "-")
		if len(parts) != 2 {
			return "", fmt.Errorf("formato periodo:ingresos-egresos")
		}
		ing, err1 := xNum(parts[0])
		egr, err2 := xNum(parts[1])
		if err1 != nil || err2 != nil {
			return "", fmt.Errorf("periodo no válido: %s", it[0])
		}
		acum += ing - egr
		fmt.Fprintf(&b, "• %s: neto %s, acumulado %s\n", it[0], mF(ing-egr), mF(acum))
	}
	if acum == 0 && len(xItems(p)) == 0 {
		return "", fmt.Errorf("faltan periodos")
	}
	return strings.TrimSpace(b.String()), nil
}

// --- educación ---
func xNotaNecesaria(p string) (string, error) {
	kv := mKV(p)
	meta, err := xNeed(kv, "meta")
	if err != nil {
		return "", err
	}
	acum, err := xNeed(kv, "acumulado")
	if err != nil {
		return "", err
	}
	peso, err := xNeed(kv, "peso_falta")
	if err != nil {
		return "", err
	}
	escala, _ := mKVNum(kv, "escala")
	if escala == 0 {
		escala = 5
	}
	peso = xPct(peso)
	if peso <= 0 || peso > 1 {
		return "", fmt.Errorf("peso_falta entre 1%% y 100%%")
	}
	necesaria := (meta - acum*(1-peso)) / peso
	veredicto := "alcanzable"
	if necesaria > escala {
		veredicto = "no alcanzable en esta escala"
	} else if necesaria <= 0 {
		veredicto = "ya asegurada"
	}
	return fmt.Sprintf("Nota necesaria en lo que falta: %s de %s (%s).", mF(necesaria), mF(escala), veredicto), nil
}
func xAsistencia(p string) (string, error) {
	kv := mKV(p)
	clases, err := xNeed(kv, "clases")
	if err != nil {
		return "", err
	}
	asistidas, err := xNeed(kv, "asistidas")
	if err != nil {
		return "", err
	}
	minimo, _ := mKVNum(kv, "minimo")
	if minimo == 0 {
		minimo = 80
	}
	minimo = xPct(minimo)
	if clases <= 0 || asistidas < 0 || asistidas > clases || minimo <= 0 || minimo > 1 {
		return "", fmt.Errorf("clases mayor que cero y asistidas entre 0 y clases")
	}
	permitidas := math.Floor(clases * (1 - minimo))
	faltas := clases - asistidas
	return fmt.Sprintf("Asistencia: %s%%. Faltas: %s. Máximo de faltas para %s%%: %s.", mF(asistidas/clases*100), mF(faltas), mF(minimo*100), mF(permitidas)), nil
}
func xRepaso(p string) (string, error) {
	kv := mKV(p)
	inicio := time.Now()
	if raw := kv["inicio"]; raw != "" {
		t, ok := mDate(raw)
		if !ok {
			return "", fmt.Errorf("inicio debe ser AAAA-MM-DD")
		}
		inicio = t
	}
	var fechas []string
	for _, d := range []int{1, 3, 7, 14, 30} {
		fechas = append(fechas, inicio.AddDate(0, 0, d).Format("2006-01-02"))
	}
	return "Repasos: " + strings.Join(fechas, ", ") + ".", nil
}
func xLecturaLibro(p string) (string, error) {
	kv := mKV(p)
	paginas, err := xNeed(kv, "paginas")
	if err != nil {
		return "", err
	}
	ritmo, err := xNeed(kv, "paginas_hora")
	if err != nil {
		return "", err
	}
	horasDia, _ := mKVNum(kv, "horas_dia")
	if horasDia == 0 {
		horasDia = 1
	}
	if paginas <= 0 || ritmo <= 0 || horasDia <= 0 {
		return "", fmt.Errorf("páginas, ritmo y horas_dia mayores que cero")
	}
	horas := paginas / ritmo
	return fmt.Sprintf("Tiempo total: %s horas. A %s h/día: %s días.", mF(horas), mF(horasDia), mF(math.Ceil(horas/horasDia))), nil
}
func xEscalaNotas(p string) (string, error) {
	kv := mKV(p)
	nota, err := xNeed(kv, "nota")
	if err != nil {
		return "", err
	}
	de, err := xNeed(kv, "de")
	if err != nil {
		return "", err
	}
	a, err := xNeed(kv, "a")
	if err != nil {
		return "", err
	}
	if de <= 0 || a <= 0 || nota < 0 || nota > de {
		return "", fmt.Errorf("nota entre 0 y la escala de origen")
	}
	return fmt.Sprintf("%s/%s = %s/%s (%s%%).", mF(nota), mF(de), mF(nota/de*a), mF(a), mF(nota/de*100)), nil
}

// --- viajes ---
func xDistanciaGPS(p string) (string, error) {
	parts := mParts(p)
	if len(parts) != 2 {
		return "", fmt.Errorf("formato lat,lon | lat,lon")
	}
	parse := func(s string) (float64, float64, error) {
		xy := strings.Split(s, ",")
		if len(xy) != 2 {
			return 0, 0, fmt.Errorf("coordenada no válida")
		}
		lat, err1 := xNum(xy[0])
		lon, err2 := xNum(xy[1])
		return lat, lon, firstErr(err1, err2)
	}
	lat1, lon1, err := parse(parts[0])
	if err != nil {
		return "", err
	}
	lat2, lon2, err := parse(parts[1])
	if err != nil {
		return "", err
	}
	rad := math.Pi / 180
	dLat, dLon := (lat2-lat1)*rad, (lon2-lon1)*rad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) + math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	km := 6371 * 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return fmt.Sprintf("Distancia en línea recta: %s km. La ruta real puede ser mayor.", mF(km)), nil
}
func firstErr(errs ...error) error {
	for _, e := range errs {
		if e != nil {
			return e
		}
	}
	return nil
}
func xRepartoCombustible(p string) (string, error) {
	kv := mKV(p)
	dist, err := xNeed(kv, "distancia_km")
	if err != nil {
		return "", err
	}
	consumo, err := xNeed(kv, "consumo_km_l")
	if err != nil {
		return "", err
	}
	precio, err := xNeed(kv, "precio_l")
	if err != nil {
		return "", err
	}
	personas, _ := mKVNum(kv, "personas")
	if personas == 0 {
		personas = 1
	}
	if dist < 0 || consumo <= 0 || precio < 0 || personas <= 0 {
		return "", fmt.Errorf("consumo y personas mayores que cero")
	}
	litros := dist / consumo
	total := litros * precio
	return fmt.Sprintf("Combustible: %s L, total %s, por persona (%s): %s.", mF(litros), mF(total), mF(personas), mF(total/personas)), nil
}
func xParqueadero(p string) (string, error) {
	kv := mKV(p)
	minutos, err := xNeed(kv, "minutos")
	if err != nil {
		return "", err
	}
	fraccion, err := xNeed(kv, "fraccion_min")
	if err != nil {
		return "", err
	}
	precio, err := xNeed(kv, "precio_fraccion")
	if err != nil {
		return "", err
	}
	if minutos < 0 || fraccion <= 0 || precio < 0 {
		return "", fmt.Errorf("fraccion_min mayor que cero")
	}
	total := math.Ceil(minutos/fraccion) * precio
	tope, _ := mKVNum(kv, "tope_dia")
	if tope > 0 {
		topeTotal := tope * math.Ceil(math.Max(minutos, 1)/1440)
		if total > topeTotal {
			total = topeTotal
		}
	}
	return fmt.Sprintf("Parqueadero estimado: %s (%s fracciones).", mF(total), mF(math.Ceil(minutos/fraccion))), nil
}
func xVelocidadTramos(p string) (string, error) {
	distTotal, tiempoTotal := 0.0, 0.0
	for _, part := range mParts(p) {
		xy := strings.Split(part, "@")
		if len(xy) != 2 {
			return "", fmt.Errorf("formato distancia@velocidad")
		}
		d, err1 := xNum(xy[0])
		v, err2 := xNum(xy[1])
		if err1 != nil || err2 != nil || v <= 0 {
			return "", fmt.Errorf("tramo no válido: %s", part)
		}
		distTotal += d
		tiempoTotal += d / v
	}
	if distTotal <= 0 {
		return "", fmt.Errorf("faltan tramos")
	}
	return fmt.Sprintf("Distancia: %s km. Tiempo: %s h. Velocidad media real: %s km/h.", mF(distTotal), mF(tiempoTotal), mF(distTotal/tiempoTotal)), nil
}
func xPeajes(p string) (string, error) {
	kv, body := xKV(p)
	total := 0.0
	for _, it := range xItems(body) {
		v, err := xNum(it[1])
		if err != nil {
			return "", err
		}
		total += v
	}
	if total <= 0 {
		return "", fmt.Errorf("faltan peaje:valor")
	}
	if fold(kv["ida_vuelta"]) == "si" {
		return fmt.Sprintf("Peajes ida: %s. Ida y vuelta: %s.", mF(total), mF(total*2)), nil
	}
	return fmt.Sprintf("Peajes: %s.", mF(total)), nil
}

// --- seguridad ---
func xEntropia(p string) (string, error) {
	kv := mKV(p)
	longitud, err := xNeed(kv, "longitud")
	if err != nil {
		return "", err
	}
	pool := 0.0
	if fold(kv["minusculas"]) == "si" {
		pool += 26
	}
	if fold(kv["mayusculas"]) == "si" {
		pool += 26
	}
	if fold(kv["numeros"]) == "si" {
		pool += 10
	}
	if fold(kv["simbolos"]) == "si" {
		pool += 32
	}
	if pool == 0 {
		return "", fmt.Errorf("marca al menos una clase con =si")
	}
	if longitud <= 0 {
		return "", fmt.Errorf("longitud mayor que cero")
	}
	bits := longitud * math.Log2(pool)
	nivel := "débil"
	if bits >= 80 {
		nivel = "fuerte"
	} else if bits >= 60 {
		nivel = "aceptable"
	} else if bits >= 40 {
		nivel = "regular"
	}
	return fmt.Sprintf("Entropía aproximada: %s bits (%s), si la clave es aleatoria de verdad. Una frase predecible vale menos.", mF(bits), nivel), nil
}

var (
	xEmailRe = regexp.MustCompile(`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
	xCardRe  = regexp.MustCompile(`\b(?:\d[ .-]?){13,19}\b`)
	xPhoneRe = regexp.MustCompile(`\b(?:\+?\d{1,3}[ -]?)?(?:\d{3}[ -]?){2}\d{4}\b`)
)

func xEnmascararPII(p string) (string, error) {
	out := xEmailRe.ReplaceAllStringFunc(p, func(s string) string {
		parts := strings.SplitN(s, "@", 2)
		name := parts[0]
		name = name[:1] + "***"
		return name + "@" + parts[1]
	})
	out = xCardRe.ReplaceAllString(out, "**** **** **** ****")
	out = xPhoneRe.ReplaceAllStringFunc(out, func(s string) string {
		digits := regexp.MustCompile(`\D`).ReplaceAllString(s, "")
		if len(digits) < 7 {
			return s
		}
		return "***" + digits[len(digits)-2:]
	})
	return out, nil
}
func xDetectarPII(p string) (string, error) {
	cred := len(regexp.MustCompile(`https?://[^/\s:@]+:[^/\s@]+@`).FindAllString(p, -1))
	return fmt.Sprintf("Posibles correos: %d. Teléfonos largos: %d. Tarjetas/números largos: %d. URLs con credenciales: %d. Revisa antes de compartir; es heurística local, no veredicto.", len(xEmailRe.FindAllString(p, -1)), len(xPhoneRe.FindAllString(p, -1)), len(xCardRe.FindAllString(p, -1)), cred), nil
}
func xPermisosUnix(p string) (string, error) {
	s := strings.TrimSpace(p)
	if len(s) == 4 {
		special, err := strconv.Atoi(string(s[0]))
		if err != nil || special > 7 {
			return "", fmt.Errorf("octal no válido")
		}
		rest, err := xPermisosUnix(s[1:])
		if err != nil {
			return "", err
		}
		nota := " ninguno"
		if special&4 != 0 {
			nota = " setuid"
		}
		if special&2 != 0 {
			nota += " setgid"
		}
		if special&1 != 0 {
			nota += " sticky"
		}
		return rest + " Especiales:" + nota + ".", nil
	}
	if len(s) == 3 {
		var b strings.Builder
		names := []string{"dueño", "grupo", "otros"}
		for i, c := range s {
			n, err := strconv.Atoi(string(c))
			if err != nil || n > 7 {
				return "", fmt.Errorf("octal no válido")
			}
			perm := ""
			if n&4 != 0 {
				perm += "r"
			} else {
				perm += "-"
			}
			if n&2 != 0 {
				perm += "w"
			} else {
				perm += "-"
			}
			if n&1 != 0 {
				perm += "x"
			} else {
				perm += "-"
			}
			fmt.Fprintf(&b, "%s: %s (%d). ", names[i], perm, n)
		}
		return strings.TrimSpace(b.String()), nil
	}
	if len(s) == 10 {
		s = s[1:]
	}
	if len(s) == 9 {
		var digits []string
		for i := 0; i < 9; i += 3 {
			n := 0
			if s[i] == 'r' {
				n += 4
			} else if s[i] != '-' {
				return "", fmt.Errorf("simbólico no válido")
			}
			if s[i+1] == 'w' {
				n += 2
			} else if s[i+1] != '-' {
				return "", fmt.Errorf("simbólico no válido")
			}
			switch s[i+2] {
			case 'x', 's', 't':
				n++
			case 'S', 'T', '-':
			default:
				return "", fmt.Errorf("simbólico no válido")
			}
			digits = append(digits, strconv.Itoa(n))
		}
		return "Octal: " + strings.Join(digits, "") + ".", nil
	}
	return "", fmt.Errorf("usa octal de 3-4 dígitos o simbólico de 9-10")
}
func xRiesgoURL(p string) (string, error) {
	raw := strings.TrimSpace(p)
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("URL no válida")
	}
	var signals []string
	if u.Scheme == "http" {
		signals = append(signals, "sin HTTPS")
	} else if u.Scheme != "https" {
		signals = append(signals, "esquema no HTTPS: "+u.Scheme)
	}
	for _, r := range u.Host {
		if r > 127 {
			signals = append(signals, "dominio con caracteres Unicode (posible homógrafo)")
			break
		}
	}
	if u.User != nil {
		signals = append(signals, "credenciales en la URL")
	}
	host := u.Hostname()
	if regexp.MustCompile(`^\d+\.\d+\.\d+\.\d+$`).MatchString(host) {
		signals = append(signals, "host es una IP")
	}
	if strings.Contains(host, "xn--") {
		signals = append(signals, "dominio punycode")
	}
	if len(strings.Split(host, ".")) > 4 {
		signals = append(signals, "muchos subdominios")
	}
	low := fold(raw)
	for _, w := range []string{"password", "login", "verifica", "premio", "gratis"} {
		if strings.Contains(low, w) {
			signals = append(signals, "palabra sensible: "+w)
		}
	}
	if len(signals) == 0 {
		return "Sin señales locales obvias. Eso no garantiza que el enlace sea seguro; no lo abrí.", nil
	}
	return fmt.Sprintf("%d señal(es): %s. No abrí el enlace.", len(signals), strings.Join(signals, "; ")), nil
}

// --- energía ---
func xConsumoElectrico(p string) (string, error) {
	kv := mKV(p)
	vatios, err := xNeed(kv, "vatios")
	if err != nil {
		return "", err
	}
	horas, err := xNeed(kv, "horas_dia")
	if err != nil {
		return "", err
	}
	dias, _ := mKVNum(kv, "dias")
	if dias == 0 {
		dias = 30
	}
	precio, _ := mKVNum(kv, "precio_kwh")
	if vatios < 0 || horas < 0 || dias <= 0 || precio < 0 {
		return "", fmt.Errorf("valores no negativos y días mayor que cero")
	}
	kwh := vatios / 1000 * horas * dias
	out := fmt.Sprintf("Consumo: %s kWh en %s días.", mF(kwh), mF(dias))
	if precio > 0 {
		out += fmt.Sprintf(" Costo estimado: %s.", mF(kwh*precio))
	}
	return out, nil
}
func xBateria(p string) (string, error) {
	kv := mKV(p)
	wh, err := xNeed(kv, "wh")
	if err != nil {
		return "", err
	}
	carga, err := xNeed(kv, "carga_w")
	if err != nil {
		return "", err
	}
	ef, _ := mKVNum(kv, "eficiencia")
	if ef == 0 {
		ef = 0.85
	}
	ef = xPct(ef)
	if wh <= 0 || carga <= 0 || ef <= 0 || ef > 1 {
		return "", fmt.Errorf("wh, carga_w mayores que cero y eficiencia entre 0 y 1")
	}
	return fmt.Sprintf("Respaldo estimado: %s horas (%s Wh útiles tras eficiencia).", mF(wh*ef/carga), mF(wh*ef)), nil
}
func xPanelSolar(p string) (string, error) {
	kv := mKV(p)
	kwp, err := xNeed(kv, "kwp")
	if err != nil {
		return "", err
	}
	horas, err := xNeed(kv, "horas_sol")
	if err != nil {
		return "", err
	}
	perdidas, _ := mKVNum(kv, "perdidas")
	perdidas = xPct(perdidas)
	if kwp <= 0 || horas < 0 || perdidas < 0 || perdidas >= 1 {
		return "", fmt.Errorf("kwp mayor que cero y pérdidas menores que 100%%")
	}
	dia := kwp * horas * (1 - perdidas)
	return fmt.Sprintf("Generación estimada: %s kWh/día, %s kWh/mes. Depende del sitio, orientación y clima real.", mF(dia), mF(dia*30)), nil
}
func xAguaTanque(p string) (string, error) {
	kv := mKV(p)
	tanque, err := xNeed(kv, "tanque_l")
	if err != nil {
		return "", err
	}
	personas, err := xNeed(kv, "personas")
	if err != nil {
		return "", err
	}
	litros, err := xNeed(kv, "litros_persona_dia")
	if err != nil {
		return "", err
	}
	if tanque <= 0 || personas <= 0 || litros <= 0 {
		return "", fmt.Errorf("tanque, personas y litros mayores que cero")
	}
	return fmt.Sprintf("Autonomía estimada: %s días (%s L/día).", mF(tanque/(personas*litros)), mF(personas*litros)), nil
}
func xHuellaKM(p string) (string, error) {
	kv := mKV(p)
	km, err := xNeed(kv, "km")
	if err != nil {
		return "", err
	}
	factor, err := xNeed(kv, "factor_kg_km")
	if err != nil {
		return "", err
	}
	if km < 0 || factor < 0 {
		return "", fmt.Errorf("km y factor no negativos")
	}
	return fmt.Sprintf("Emisiones estimadas: %s kg CO₂e, usando tu factor declarado de %s kg/km. Chase no inventa el factor.", mF(km*factor), mF(factor)), nil
}
