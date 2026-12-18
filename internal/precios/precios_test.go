package precios

import (
	"errors"
	"sync"
	"testing"
	"time"
)

var fecha = time.Date(2026, 12, 18, 6, 30, 0, 0, time.FixedZone("COT", -5*60*60))

func entrada(texto string) Entrada {
	return Entrada{
		Texto:  texto,
		Fuente: FuenteTienda,
		Fecha:  fecha,
		URL:    "https://tienda.example/producto",
	}
}

func TestParseCOPesCO(t *testing.T) {
	casos := map[string]int64{
		"9.500":         950000, // punto de miles: 9500 pesos
		"$9.500":        950000,
		"$ 9.500":       950000,
		"COP 9.500":     950000,
		"9.500 COP":     950000,
		"9.500 pesos":   950000,
		"9500":          950000,
		"1.234.567":     123456700,
		"9.500,50":      950050, // coma decimal es-CO
		"9.500,5":       950050,
		"9.500,00":      950000,
		"0":             0,
		"$0":            0,
		"  $12.000  ":   1200000,
		"$1.000.000,99": 100000099,
	}
	for in, quiero := range casos {
		got, err := ParseCOP(in)
		if err != nil || got != quiero {
			t.Errorf("ParseCOP(%q) = %d, %v; quiero %d", in, got, err, quiero)
		}
	}
}

func TestParseCOPAmbiguoRechaza(t *testing.T) {
	for _, in := range []string{"9.5", "$9.5", "9.50", "95.0", "9,500", "$9,500"} {
		if _, err := ParseCOP(in); !errors.Is(err, ErrAmbiguo) {
			t.Errorf("ParseCOP(%q) err = %v; quiero ErrAmbiguo", in, err)
		}
	}
	for _, in := range []string{"", "-9.500", "9.50.0", "9..500", "abc", "9.500.00", "$", "9,5000"} {
		if _, err := ParseCOP(in); err == nil {
			t.Errorf("ParseCOP(%q) sin error; quiero rechazo", in)
		}
	}
}

func TestFormatoCOPRoundTrip(t *testing.T) {
	casos := map[int64]string{950000: "$9.500", 950050: "$9.500,50", 0: "$0", 123456700: "$1.234.567"}
	for centavos, quiero := range casos {
		if got := FormatoCOP(centavos); got != quiero {
			t.Errorf("FormatoCOP(%d) = %q; quiero %q", centavos, got, quiero)
		}
		vuelta, err := ParseCOP(quiero)
		if err != nil || vuelta != centavos {
			t.Errorf("ParseCOP(%q) = %d, %v; quiero %d", quiero, vuelta, err, centavos)
		}
	}
}

func TestExtraerUnaBasica(t *testing.T) {
	o, err := ExtraerUna(entrada("Café 500 g $9.500 disponible, envío gratis"))
	if err != nil {
		t.Fatal(err)
	}
	if o.PrecioCentavos != 950000 || o.EnvioEstado != EnvioGratis || o.EnvioCentavos != 0 {
		t.Fatalf("oferta = %+v", o)
	}
	if total, ok := o.Total(); !ok || total != 950000 {
		t.Fatalf("Total() = %d, %v", total, ok)
	}
	if !o.Fecha.Equal(fecha) || o.URL == "" || o.Disponibilidad != Disponible || o.Fuente != FuenteTienda {
		t.Fatalf("metadatos incompletos: %+v", o)
	}
}

func TestAmbiguoEnTextoFallaCerrada(t *testing.T) {
	// "$9.5" no se extrae como $9 ni como 9500: falla.
	if _, err := ExtraerUna(entrada("Precio $9.5 disponible")); !errors.Is(err, ErrAmbiguo) {
		t.Fatalf("err = %v; quiero ErrAmbiguo", err)
	}
}

func TestTachadoExcluido(t *testing.T) {
	textos := []string{
		"Antes $12.000 ahora $9.500 disponible",
		"Precio anterior: $12.000. Precio: $9.500 disponible",
		"Precio de lista $12.000, oferta $9.500 disponible",
		"<s>$12.000</s> $9.500 disponible",
		"<del>$12.000</del> <span>$9.500</span> disponible",
		`<span style="text-decoration: line-through">$12.000</span> $9.500 disponible`,
		`<span class="precio-anterior">$12.000</span> $9.500 disponible`,
		"~~$12.000~~ $9.500 disponible",
		"Ahorra $2.500: hoy $9.500 disponible",
	}
	for _, texto := range textos {
		o, err := ExtraerUna(entrada(texto))
		if err != nil || o.PrecioCentavos != 950000 {
			t.Errorf("ExtraerUna(%q) = %d, %v; quiero 950000", texto, o.PrecioCentavos, err)
		}
	}
	// Solo tachado, sin precio vigente: no hay cifra que reportar.
	if _, err := ExtraerUna(entrada("<s>$12.000</s> disponible")); !errors.Is(err, ErrSinPrecio) {
		t.Fatalf("solo tachado err = %v; quiero ErrSinPrecio", err)
	}
}

func TestCuotasExcluidas(t *testing.T) {
	textos := []string{
		"$9.500 disponible o 12 cuotas de $792",
		"12 cuotas de $792 o precio $9.500 disponible",
		"$9.500 disponible, o $792 x 12 cuotas",
		"$9.500 disponible, cuota mensual de $792",
		"$792/mes, precio total $9.500 disponible",
		// El total pagable en cuotas sí es el precio, no la cuota.
		"Precio $9.500 en 12 cuotas, disponible",
	}
	for _, texto := range textos {
		o, err := ExtraerUna(entrada(texto))
		if err != nil || o.PrecioCentavos != 950000 {
			t.Errorf("ExtraerUna(%q) = %d, %v; quiero 950000", texto, o.PrecioCentavos, err)
		}
	}
	if _, err := ExtraerUna(entrada("12 cuotas de $792 disponible")); !errors.Is(err, ErrSinPrecio) {
		t.Fatalf("solo cuotas err = %v; quiero ErrSinPrecio", err)
	}
}

func TestEnvioGratisCeroONoConsta(t *testing.T) {
	gratis, err := ExtraerUna(entrada("$9.500 disponible, envío gratis"))
	if err != nil || gratis.EnvioEstado != EnvioGratis || gratis.EnvioCentavos != 0 {
		t.Fatalf("gratis = %+v, %v", gratis, err)
	}
	// Sin mención de envío: no consta, y el total no se inventa.
	sinDato, err := ExtraerUna(entrada("$9.500 disponible"))
	if err != nil || sinDato.EnvioEstado != EnvioNoConsta {
		t.Fatalf("sin dato = %+v, %v", sinDato, err)
	}
	if _, ok := sinDato.Total(); ok {
		t.Fatal("Total() con envío que no consta debe ser desconocido")
	}
	// "Por calcular" / "no incluido" tampoco es 0.
	for _, texto := range []string{
		"$9.500 disponible, envío por calcular",
		"$9.500 disponible, envío no incluido",
		"$9.500 disponible, no incluye envío",
	} {
		o, err := ExtraerUna(entrada(texto))
		if err != nil || o.EnvioEstado != EnvioNoConsta {
			t.Errorf("ExtraerUna(%q) envío = %v, %v; quiero no consta", texto, o.EnvioEstado, err)
		}
	}
	// Monto de envío explícito: se suma, no se confunde con el precio.
	conCosto, err := ExtraerUna(entrada("$9.500 disponible + envío $5.000"))
	if err != nil || conCosto.PrecioCentavos != 950000 || conCosto.EnvioEstado != EnvioConCosto || conCosto.EnvioCentavos != 500000 {
		t.Fatalf("con costo = %+v, %v", conCosto, err)
	}
	if total, ok := conCosto.Total(); !ok || total != 1450000 {
		t.Fatalf("Total() = %d, %v; quiero 1450000", total, ok)
	}
	// Envío $0 explícito es gratis conocido.
	cero, err := ExtraerUna(entrada("Precio $9.500 disponible, envío $0"))
	if err != nil || cero.EnvioEstado != EnvioGratis || cero.EnvioCentavos != 0 {
		t.Fatalf("envío $0 = %+v, %v", cero, err)
	}
	// Umbral de envío gratis no es precio ni envío.
	umbral, err := ExtraerUna(entrada("Precio $9.500 disponible, envío gratis en compras desde $50.000"))
	if err != nil || umbral.PrecioCentavos != 950000 || umbral.EnvioEstado != EnvioGratis {
		t.Fatalf("umbral = %+v, %v", umbral, err)
	}
	// Gratis y con costo a la vez: conflicto, falla cerrada.
	if _, err := ExtraerUna(entrada("$9.500 disponible, envío gratis, envío $5.000")); !errors.Is(err, ErrEnvioConflictivo) {
		t.Fatalf("envío conflictivo err = %v", err)
	}
}

func TestFallaCerradaSinMetadatos(t *testing.T) {
	base := entrada("$9.500 disponible")

	sinFecha := base
	sinFecha.Fecha = time.Time{}
	if _, err := ExtraerUna(sinFecha); !errors.Is(err, ErrFaltaFecha) {
		t.Errorf("sin fecha err = %v", err)
	}
	for _, u := range []string{"", "tienda.example/producto", "ftp://tienda.example/x", "https://", "https://tienda.example/con espacio"} {
		e := base
		e.URL = u
		if _, err := ExtraerUna(e); !errors.Is(err, ErrFaltaURL) {
			t.Errorf("URL %q err = %v; quiero ErrFaltaURL", u, err)
		}
	}
	sinFuente := base
	sinFuente.Fuente = FuenteDesconocida
	if _, err := ExtraerUna(sinFuente); !errors.Is(err, ErrFuenteDesconocida) {
		t.Errorf("sin fuente err = %v", err)
	}
	// Sin disponibilidad declarada ni en el texto: no se asume disponible.
	if _, err := ExtraerUna(entrada("$9.500")); !errors.Is(err, ErrFaltaDisponibilidad) {
		t.Errorf("sin disponibilidad err = %v", err)
	}
	if _, err := ExtraerUna(entrada("$9.500 disponible pero agotado")); !errors.Is(err, ErrDisponibilidadConflictiva) {
		t.Errorf("disponibilidad conflictiva err = %v", err)
	}
	// Disponibilidad declarada por quien consultó sí basta.
	declarada := entrada("$9.500")
	declarada.Disponibilidad = Disponible
	if o, err := ExtraerUna(declarada); err != nil || o.Disponibilidad != Disponible {
		t.Errorf("declarada = %+v, %v", o, err)
	}
	// Dos precios distintos sin rótulo: no se elige uno al azar.
	if _, err := ExtraerUna(entrada("$9.500 y $12.000 disponible")); !errors.Is(err, ErrMultiplesPrecios) {
		t.Errorf("dos precios err = %v", err)
	}
	// El mismo precio repetido es la misma cifra.
	if o, err := ExtraerUna(entrada("$9.500 disponible, precio $9.500")); err != nil || o.PrecioCentavos != 950000 {
		t.Errorf("precio repetido = %+v, %v", o, err)
	}
	if _, err := ExtraerUna(entrada("Precio $0 disponible")); err == nil {
		t.Error("precio $0 debe rechazarse")
	}
}

func TestMinMaxSoloDisponiblesYOrdenDeFuente(t *testing.T) {
	mk := func(texto string, fuente Fuente, url string) Entrada {
		return Entrada{Texto: texto, Fuente: fuente, Fecha: fecha, URL: url}
	}
	res, err := Extraer([]Entrada{
		mk("$8.000 disponible", FuenteForo, "https://foro.example/hilo"),
		mk("$9.500 disponible, envío gratis", FuenteOficial, "https://oficial.example/producto"),
		mk("$7.000 agotado", FuenteMarketplace, "https://market.example/item"),
		mk("$10.000 disponible", FuenteTienda, "https://tienda.example/producto"),
		mk("$11.000 disponible", FuenteOficial, "https://oficial.example/otro"),
	})
	if err != nil {
		t.Fatal(err)
	}
	// El agotado de $7.000 no baja el mínimo: rango solo de disponibles.
	if !res.HayDisponibles || res.MinPrecioCentavos != 800000 || res.MaxPrecioCentavos != 1100000 {
		t.Fatalf("rango = %d..%d hay=%v", res.MinPrecioCentavos, res.MaxPrecioCentavos, res.HayDisponibles)
	}
	// Orden: oficial > tienda > marketplace > foro.
	orden := []Fuente{FuenteOficial, FuenteOficial, FuenteTienda, FuenteMarketplace, FuenteForo}
	for i, f := range orden {
		if res.Ofertas[i].Fuente != f {
			t.Fatalf("Ofertas[%d].Fuente = %v; quiero %v (todas: %+v)", i, res.Ofertas[i].Fuente, f, res.Ofertas)
		}
	}
	// Preferida: la oficial disponible más barata, no la del foro.
	pref, ok := res.Preferida()
	if !ok || pref.Fuente != FuenteOficial || pref.PrecioCentavos != 950000 {
		t.Fatalf("Preferida() = %+v, %v", pref, ok)
	}
	// Cada cifra lleva fecha, disponibilidad y URL.
	for _, o := range res.Ofertas {
		if o.Fecha.IsZero() || o.URL == "" || o.Disponibilidad == DisponibilidadDesconocida {
			t.Fatalf("cifra sin metadatos: %+v", o)
		}
	}
}

func TestSinDisponiblesNoHayRango(t *testing.T) {
	res, err := Extraer([]Entrada{entrada("$7.000 agotado")})
	if err != nil {
		t.Fatal(err)
	}
	if res.HayDisponibles {
		t.Fatal("HayDisponibles con todo agotado")
	}
	if _, ok := res.Preferida(); ok {
		t.Fatal("Preferida() sin disponibles")
	}
	if len(res.Ofertas) != 1 || res.Ofertas[0].Disponibilidad != Agotado {
		t.Fatalf("ofertas = %+v", res.Ofertas)
	}
}

func TestExtraerFallaCompletaSiUnaEntradaFalla(t *testing.T) {
	mala := entrada("$9.5 disponible")
	if _, err := Extraer([]Entrada{entrada("$9.500 disponible"), mala}); !errors.Is(err, ErrAmbiguo) {
		t.Fatalf("err = %v; quiero ErrAmbiguo sin resultado parcial", err)
	}
	if _, err := Extraer(nil); err == nil {
		t.Fatal("Extraer(nil) debe fallar")
	}
}

func TestParseFuenteYDisponibilidad(t *testing.T) {
	for s, quiero := range map[string]Fuente{
		"oficial": FuenteOficial, "Tienda": FuenteTienda,
		"marketplace": FuenteMarketplace, "foro": FuenteForo,
	} {
		got, err := ParseFuente(s)
		if err != nil || got != quiero {
			t.Errorf("ParseFuente(%q) = %v, %v", s, got, err)
		}
	}
	if !(FuenteOficial.Prioridad() > FuenteTienda.Prioridad() &&
		FuenteTienda.Prioridad() > FuenteMarketplace.Prioridad() &&
		FuenteMarketplace.Prioridad() > FuenteForo.Prioridad()) {
		t.Fatal("prioridad oficial > tienda > marketplace > foro rota")
	}
	if _, err := ParseFuente("red social"); err == nil {
		t.Error("ParseFuente desconocida debe fallar")
	}
	if d, err := ParseDisponibilidad("sin stock"); err != nil || d != Agotado {
		t.Errorf("ParseDisponibilidad = %v, %v", d, err)
	}
}

func TestConcurrente(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				o, err := ExtraerUna(entrada("Antes $12.000 ahora $9.500 disponible, envío gratis o 12 cuotas de $792"))
				if err != nil || o.PrecioCentavos != 950000 {
					t.Errorf("concurrente: %+v, %v", o, err)
					return
				}
			}
		}()
	}
	wg.Wait()
}
