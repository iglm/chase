package agent

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/iglm/chase/internal/web"
)

// relojFalso es un reloj manual seguro para goroutines.
type relojFalso struct {
	mu    sync.Mutex
	ahora time.Time
}

func (r *relojFalso) Ahora() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.ahora
}

func (r *relojFalso) Avanzar(d time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ahora = r.ahora.Add(d)
}

func cacheDePrueba(reloj *relojFalso) *BusquedaCache {
	return NuevaBusquedaCache(OpcionesBusquedaCache{Ahora: reloj.Ahora})
}

func resultadosDePrueba() []web.Result {
	return []web.Result{{Title: "Precio café", URL: "https://ejemplo.co/cafe", Snippet: "dato"}}
}

func TestBusquedaCacheTTLPorClase(t *testing.T) {
	bogota, err := time.LoadLocation("America/Bogota")
	if err != nil {
		t.Fatal(err)
	}
	reloj := &relojFalso{ahora: time.Date(2026, 12, 18, 10, 0, 0, 0, bogota)}
	c := cacheDePrueba(reloj)

	casos := []struct {
		clase ClaseEvidencia
		ttl   time.Duration
	}{
		{EvidenciaPrecio, TTLPrecioBusqueda},
		{EvidenciaCatalogo, TTLCatalogoBusqueda},
		{EvidenciaGeneral, TTLGeneralBusqueda},
	}
	for _, caso := range casos {
		consulta := "consulta " + string(caso.clase)
		ev, ok := c.Guardar(consulta, caso.clase, "searxng", resultadosDePrueba())
		if !ok {
			t.Fatalf("%s: Guardar rechazó evidencia válida", caso.clase)
		}
		if !ev.ExpiraEn.Equal(ev.ObtenidaEn.Add(caso.ttl)) {
			t.Fatalf("%s: expira %v, esperado %v", caso.clase, ev.ExpiraEn, ev.ObtenidaEn.Add(caso.ttl))
		}
		if _, ok := c.Obtener(consulta, caso.clase); !ok {
			t.Fatalf("%s: no sirvió la evidencia vigente", caso.clase)
		}
	}
	if TTLPrecioBusqueda >= TTLGeneralBusqueda || TTLGeneralBusqueda >= TTLCatalogoBusqueda {
		t.Fatal("orden de TTL roto: precio corto < general < catálogo medio")
	}

	// El precio vence primero y no se sirve vencido; el catálogo sigue vivo.
	reloj.Avanzar(TTLPrecioBusqueda + time.Second)
	if _, ok := c.Obtener("consulta precio", EvidenciaPrecio); ok {
		t.Fatal("sirvió un precio vencido como actual")
	}
	if _, ok := c.Obtener("consulta catalogo", EvidenciaCatalogo); !ok {
		t.Fatal("el catálogo venció antes de su TTL medio")
	}
}

func TestBusquedaCacheTRMVenceAMedianocheBogota(t *testing.T) {
	bogota, err := time.LoadLocation("America/Bogota")
	if err != nil {
		t.Fatal(err)
	}
	// Guardada 23:30: a las 00:30 del día siguiente ya no es «la de hoy»,
	// aunque solo pasó 1 h (no es un TTL de 24 h desde la guarda).
	reloj := &relojFalso{ahora: time.Date(2026, 12, 18, 23, 30, 0, 0, bogota)}
	c := NuevaBusquedaCache(OpcionesBusquedaCache{Ahora: reloj.Ahora, Zona: bogota})
	ev, ok := c.Guardar("TRM hoy", EvidenciaTRM, "searxng", resultadosDePrueba())
	if !ok {
		t.Fatal("Guardar rechazó la TRM")
	}
	esperado := time.Date(2026, 12, 19, 0, 0, 0, 0, bogota)
	if !ev.ExpiraEn.Equal(esperado) {
		t.Fatalf("TRM expira %v, esperado medianoche %v", ev.ExpiraEn, esperado)
	}
	reloj.Avanzar(29 * time.Minute)
	if _, ok := c.Obtener("TRM hoy", EvidenciaTRM); !ok {
		t.Fatal("TRM venció antes de medianoche")
	}
	reloj.Avanzar(2 * time.Minute) // 00:01 del día siguiente
	if _, ok := c.Obtener("TRM hoy", EvidenciaTRM); ok {
		t.Fatal("sirvió la TRM de ayer como la de hoy")
	}
}

func TestBusquedaCacheNegativaPorHash(t *testing.T) {
	reloj := &relojFalso{ahora: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)}
	c := cacheDePrueba(reloj)

	// Normalización: mayúsculas y espacios no crean otra entrada.
	h1 := HashConsultaBusqueda("  Precio   del CAFÉ ", EvidenciaPrecio)
	h2 := HashConsultaBusqueda("precio del café", EvidenciaPrecio)
	if h1 != h2 {
		t.Fatal("la normalización no unificó la misma consulta")
	}
	if h1 == HashConsultaBusqueda("precio del café", EvidenciaCatalogo) {
		t.Fatal("la clase no separa el hash")
	}
	if strings.Contains(h1, "café") || len(h1) != 64 {
		t.Fatalf("el hash filtra la consulta o no es SHA-256 hex: %q", h1)
	}

	fallo := c.RegistrarFallo("Precio del café", EvidenciaPrecio, "brave", errors.New("brave: sin resultados"), 1)
	if fallo.Clase != FalloAmbiguo || fallo.Hash != h1 {
		t.Fatalf("fallo inesperado: %+v", fallo)
	}
	neg, ok := c.ObtenerNegativa("precio  del café", EvidenciaPrecio)
	if !ok || !neg.DesdeCache || neg.Clase != FalloAmbiguo {
		t.Fatalf("la negativa no se sirvió por hash: %+v ok=%v", neg, ok)
	}
	// Vencida la negativa ambigua, se puede volver a buscar.
	reloj.Avanzar(TTLNegativaAmbiguo + time.Second)
	if _, ok := c.ObtenerNegativa("precio del café", EvidenciaPrecio); ok {
		t.Fatal("la negativa ambigua no venció")
	}

	// Guardar evidencia limpia la negativa; registrar fallo borra la positiva.
	c.RegistrarFallo("precio del café", EvidenciaPrecio, "brave", errors.New("HTTP 404"), 1)
	if _, ok := c.Guardar("precio del café", EvidenciaPrecio, "brave", resultadosDePrueba()); !ok {
		t.Fatal("Guardar falló tras la negativa")
	}
	if _, ok := c.ObtenerNegativa("precio del café", EvidenciaPrecio); ok {
		t.Fatal("la negativa sobrevivió a una evidencia guardada")
	}
	c.RegistrarFallo("precio del café", EvidenciaPrecio, "brave", errors.New("HTTP 503"), 1)
	if _, ok := c.Obtener("precio del café", EvidenciaPrecio); ok {
		t.Fatal("quedó evidencia positiva servible tras una revalidación fallida")
	}
}

func TestBusquedaCacheGuardarSinResultadosNoGuarda(t *testing.T) {
	reloj := &relojFalso{ahora: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)}
	c := cacheDePrueba(reloj)
	if _, ok := c.Guardar("algo", EvidenciaGeneral, "searxng", nil); ok {
		t.Fatal("guardó evidencia vacía como positiva")
	}
	if _, ok := c.Guardar("  ", EvidenciaGeneral, "searxng", resultadosDePrueba()); ok {
		t.Fatal("guardó evidencia de consulta vacía")
	}
	// Copia defensiva: mutar lo devuelto o lo entregado no toca la caché.
	original := resultadosDePrueba()
	c.Guardar("algo", EvidenciaGeneral, "searxng", original)
	original[0].Title = "mutado fuera"
	ev, ok := c.Obtener("algo", EvidenciaGeneral)
	if !ok || ev.Resultados[0].Title == "mutado fuera" {
		t.Fatalf("la caché comparte memoria con el llamador: %+v", ev)
	}
	ev.Resultados[0].Title = "mutado al leer"
	ev2, _ := c.Obtener("algo", EvidenciaGeneral)
	if ev2.Resultados[0].Title == "mutado al leer" {
		t.Fatal("mutar lo leído mutó la caché")
	}
	if !ev2.DesdeCache {
		t.Fatal("Obtener no marcó DesdeCache")
	}
}

func TestClasificarFalloBusqueda(t *testing.T) {
	casos := []struct {
		nombre     string
		err        error
		resultados int
		esperado   ClaseFallo
	}{
		{"éxito", nil, 3, ""},
		{"sin resultados", nil, 0, FalloAmbiguo},
		{"timeout contexto", context.DeadlineExceeded, 0, FalloTransitorio},
		{"cancelado", context.Canceled, 0, FalloAmbiguo},
		{"http 503", errors.New("searxng: HTTP 503"), 0, FalloTransitorio},
		{"http 429", errors.New("brave: HTTP 429"), 0, FalloTransitorio},
		{"http 500", errors.New("HTTP 500"), 0, FalloTransitorio},
		{"http 401", errors.New("tavily: HTTP 401"), 0, FalloPermanente},
		{"http 404", errors.New("HTTP 404"), 0, FalloPermanente},
		{"http 403 muro", errors.New("duckduckgo: HTTP 403"), 0, FalloAmbiguo},
		{"apagada por el dueño", errors.New("búsqueda apagada por el dueño (CHASE_WEB_DEFAULT_SEARCH=off) / search disabled by owner"), 0, FalloPermanente},
		{"consulta vacía", errors.New("consulta vacía / empty query"), 0, FalloPermanente},
		{"sin resultados proveedor", errors.New("duckduckgo: sin resultados"), 0, FalloAmbiguo},
		{"respuesta inesperada", errors.New("wikipedia: respuesta inesperada"), 0, FalloAmbiguo},
		{"red caída", errors.New("dial tcp: connection refused"), 0, FalloTransitorio},
		{"ssrf", errors.New("ssrf: ip privada rechazada"), 0, FalloInseguro},
		{"certificado", errors.New("x509: certificate signed by unknown authority"), 0, FalloInseguro},
		{"desconocido", errors.New("algo raro pasó"), 0, FalloAmbiguo},
		// Agregados del buscador real: manda el tramo accionable.
		{"agregado transitorio+ambiguo", errors.New("búsqueda falló (searxng: HTTP 503; duckduckgo: sin resultados)"), 0, FalloTransitorio},
		{"agregado permanente+ambiguo", errors.New("búsqueda falló (brave: HTTP 401; duckduckgo: sin resultados)"), 0, FalloAmbiguo},
		{"agregado todo permanente", errors.New("búsqueda falló (brave: HTTP 401; tavily: HTTP 404)"), 0, FalloPermanente},
		{"agregado inseguro manda", errors.New("búsqueda falló (searxng: HTTP 503; lector: ssrf ip privada)"), 0, FalloInseguro},
	}
	for _, caso := range casos {
		if got := ClasificarFalloBusqueda(caso.err, caso.resultados); got != caso.esperado {
			t.Errorf("%s: clase %q, esperada %q", caso.nombre, got, caso.esperado)
		}
	}
}

func TestBackoffBusqueda1_4_15(t *testing.T) {
	esperados := map[int]time.Duration{
		0: 0, 1: time.Second, 2: 4 * time.Second, 3: 15 * time.Second, 4: 15 * time.Second,
	}
	for reintento, esperado := range esperados {
		if got := BackoffBusqueda(reintento); got != esperado {
			t.Errorf("backoff(%d)=%v, esperado %v", reintento, got, esperado)
		}
	}

	reloj := &relojFalso{ahora: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)}
	c := cacheDePrueba(reloj)
	for intento := 1; intento <= MaxReintentosBusqueda; intento++ {
		fallo := c.RegistrarFallo(fmt.Sprintf("consulta %d", intento), EvidenciaGeneral, "searxng", errors.New("HTTP 503"), intento)
		if !fallo.Reintentable || fallo.Backoff != BackoffBusqueda(intento) {
			t.Fatalf("intento %d: fallo %+v", intento, fallo)
		}
		if !fallo.ReintentarEn.Equal(fallo.RegistradoEn.Add(fallo.Backoff)) {
			t.Fatalf("intento %d: la negativa no impone el backoff", intento)
		}
		c.RegistrarExito("searxng") // que el circuito no tape el backoff de esta prueba
	}
	agotado := c.RegistrarFallo("consulta agotada", EvidenciaGeneral, "searxng", errors.New("HTTP 503"), MaxReintentosBusqueda+1)
	if agotado.Reintentable {
		t.Fatal("reintenta más allá del máximo")
	}
	// Solo el transitorio reintenta.
	for _, err := range []error{errors.New("HTTP 404"), errors.New("sin resultados"), errors.New("ssrf: loopback")} {
		fallo := c.RegistrarFallo("otra "+err.Error(), EvidenciaGeneral, "searxng", err, 1)
		if fallo.Reintentable || fallo.Backoff != 0 {
			t.Fatalf("%v no debe reintentar: %+v", err, fallo)
		}
	}
}

func TestCircuitoBusquedaAbreSondeaYCierra(t *testing.T) {
	reloj := &relojFalso{ahora: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)}
	c := NuevaBusquedaCache(OpcionesBusquedaCache{
		Ahora: reloj.Ahora, UmbralCircuito: 3, Enfriamiento: time.Minute, SondaTTL: 30 * time.Second,
	})

	if ok, estado := c.Permitir("searxng"); !ok || estado != CircuitoCerrado {
		t.Fatalf("circuito nuevo no cerrado: ok=%v estado=%v", ok, estado)
	}
	for i := 1; i <= 3; i++ {
		c.RegistrarFallo(fmt.Sprintf("q%d", i), EvidenciaGeneral, "searxng", errors.New("HTTP 503"), 1)
	}
	if ok, estado := c.Permitir("searxng"); ok || estado != CircuitoAbierto {
		t.Fatalf("tras 3 transitorios seguidos no abrió: ok=%v estado=%v", ok, estado)
	}
	// Otro proveedor no paga la caída de este.
	if ok, _ := c.Permitir("brave"); !ok {
		t.Fatal("el circuito de searxng bloqueó a brave")
	}
	// El fallo que abrió empuja ReintentarEn hasta el fin del enfriamiento.
	neg, ok := c.ObtenerNegativa("q3", EvidenciaGeneral)
	if !ok || neg.ReintentarEn.Before(reloj.Ahora().Add(59*time.Second)) {
		t.Fatalf("la negativa no respetó el enfriamiento: %+v", neg)
	}

	reloj.Avanzar(61 * time.Second)
	okSonda, estado := c.Permitir("searxng")
	if !okSonda || estado != CircuitoSemiabierto {
		t.Fatalf("no dejó sondear tras el enfriamiento: ok=%v estado=%v", okSonda, estado)
	}
	if ok, _ := c.Permitir("searxng"); ok {
		t.Fatal("dejó dos sondas a la vez en semiabierto")
	}
	// Sonda que vuelve a fallar transitorio: reabre.
	c.RegistrarFallo("sonda", EvidenciaGeneral, "searxng", errors.New("HTTP 502"), 1)
	if ok, estado := c.Permitir("searxng"); ok || estado != CircuitoAbierto {
		t.Fatalf("la sonda fallida no reabrió: ok=%v estado=%v", ok, estado)
	}
	reloj.Avanzar(61 * time.Second)
	if ok, _ := c.Permitir("searxng"); !ok {
		t.Fatal("no dejó la segunda sonda")
	}
	c.RegistrarExito("searxng")
	if ok, estado := c.Permitir("searxng"); !ok || estado != CircuitoCerrado {
		t.Fatalf("el éxito de la sonda no cerró: ok=%v estado=%v", ok, estado)
	}

	// Fallos no transitorios no abren el circuito.
	for i := 0; i < 5; i++ {
		c.RegistrarFallo(fmt.Sprintf("p%d", i), EvidenciaGeneral, "tavily", errors.New("HTTP 401"), 1)
		c.RegistrarFallo(fmt.Sprintf("a%d", i), EvidenciaGeneral, "tavily", errors.New("sin resultados"), 1)
		c.RegistrarFallo(fmt.Sprintf("i%d", i), EvidenciaGeneral, "tavily", errors.New("ssrf: ip privada"), 1)
	}
	if ok, estado := c.Permitir("tavily"); !ok || estado != CircuitoCerrado {
		t.Fatalf("fallos no transitorios abrieron el circuito: ok=%v estado=%v", ok, estado)
	}
	if stats := c.Estadisticas(); stats.AperturasCircuito != 2 || stats.RechazosCircuito == 0 {
		t.Fatalf("auditoría del circuito inesperada: %+v", stats)
	}
}

func TestBusquedaCacheDesalojaLaMasVieja(t *testing.T) {
	reloj := &relojFalso{ahora: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)}
	c := NuevaBusquedaCache(OpcionesBusquedaCache{Ahora: reloj.Ahora, MaxEntradas: 2})
	c.Guardar("uno", EvidenciaCatalogo, "searxng", resultadosDePrueba())
	reloj.Avanzar(time.Second)
	c.Guardar("dos", EvidenciaCatalogo, "searxng", resultadosDePrueba())
	reloj.Avanzar(time.Second)
	c.RegistrarFallo("tres", EvidenciaCatalogo, "searxng", errors.New("sin resultados"), 1)
	if _, ok := c.Obtener("uno", EvidenciaCatalogo); ok {
		t.Fatal("no desalojó la entrada más vieja al llenarse")
	}
	if _, ok := c.Obtener("dos", EvidenciaCatalogo); !ok {
		t.Fatal("desalojó una entrada que no era la más vieja")
	}
	if stats := c.Estadisticas(); stats.Entradas != 2 {
		t.Fatalf("entradas=%d, esperado el tope 2", stats.Entradas)
	}
	c.Invalidar("dos", EvidenciaCatalogo)
	if _, ok := c.Obtener("dos", EvidenciaCatalogo); ok {
		t.Fatal("Invalidar no borró la positiva")
	}
}

func TestAuditarTokensNoSeEsCero(t *testing.T) {
	for _, clase := range []ClaseFallo{FalloTransitorio, FalloPermanente, FalloAmbiguo, FalloInseguro} {
		r := RespuestaNoSeBusqueda("precio del dólar", FalloBusqueda{Clase: clase})
		if r.Input != 0 || r.Output != 0 {
			t.Fatalf("%s: «no sé» con tokens %d/%d", clase, r.Input, r.Output)
		}
		if !EsRespuestaNoSe(r) {
			t.Fatalf("%s: no se reconoció como «no sé»: %q ruta %q", clase, r.Text, r.Route)
		}
		if err := AuditarTokensNoSe(r); err != nil {
			t.Fatalf("%s: la auditoría rechazó un «no sé» a 0 tokens: %v", clase, err)
		}
		if !strings.Contains(r.Text, "no te invento") {
			t.Fatalf("%s: el «no sé» no declara que no inventa: %q", clase, r.Text)
		}
	}
	// Un «no sé» que quemó modelo es exactamente lo que la auditoría caza.
	quemado := Reply{Text: "No sé 🐶: no lo tengo.", Route: "memory", Input: 120, Output: 30}
	if err := AuditarTokensNoSe(quemado); err == nil {
		t.Fatal("la auditoría dejó pasar un «no sé» con tokens")
	}
	// Una respuesta con evidencia sí puede costar tokens.
	conEvidencia := Reply{Text: "Según la fuente, la TRM es X.", Route: "web", Input: 200, Output: 50}
	if err := AuditarTokensNoSe(conEvidencia); err != nil {
		t.Fatalf("la auditoría frenó una respuesta con evidencia: %v", err)
	}
}

func TestBusquedaCacheConcurrente(t *testing.T) {
	reloj := &relojFalso{ahora: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)}
	c := NuevaBusquedaCache(OpcionesBusquedaCache{Ahora: reloj.Ahora, MaxEntradas: 64})
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				consulta := fmt.Sprintf("consulta %d", (g+i)%16)
				clase := []ClaseEvidencia{EvidenciaPrecio, EvidenciaTRM, EvidenciaCatalogo, EvidenciaGeneral}[(g+i)%4]
				proveedor := []string{"searxng", "brave", "tavily"}[(g+i)%3]
				c.Permitir(proveedor)
				if i%3 == 0 {
					c.RegistrarFallo(consulta, clase, proveedor, errors.New("HTTP 503"), 1)
				} else {
					c.Guardar(consulta, clase, proveedor, resultadosDePrueba())
				}
				c.Obtener(consulta, clase)
				c.ObtenerNegativa(consulta, clase)
				if i%17 == 0 {
					c.Invalidar(consulta, clase)
					reloj.Avanzar(time.Second)
				}
				_ = c.Estadisticas()
			}
		}(g)
	}
	wg.Wait()
	if stats := c.Estadisticas(); stats.Entradas > 64 {
		t.Fatalf("la caché se pasó del tope bajo concurrencia: %+v", stats)
	}
}
