package debloat

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

var ahoraPrueba = time.Date(2026, 12, 18, 5, 0, 0, 0, time.UTC)

func inventarioPrueba() *Inventario {
	inv := &Inventario{
		Serial:      "R5CX123ABC",
		CapturadoEn: ahoraPrueba.Add(-time.Hour),
		Paquetes: map[string]bool{
			"com.samsung.android.bixby.agent": true,
			"com.miui.msa.global":             true,
			"com.spotify.music":               false, // ya desactivado
			"com.android.systemui":            true,
			"com.example.desconocida":         true,
		},
	}
	inv.HashGuardado = inv.Hash()
	return inv
}

func compuertaOK() *Compuerta {
	return &Compuerta{
		Inventario: inventarioPrueba(),
		Respaldo: &Respaldo{
			ID:         "/respaldo/telefono-2026-12-17.zip",
			CreadoEn:   ahoraPrueba.Add(-12 * time.Hour),
			SHA256:     strings.Repeat("a", 64),
			Verificado: true,
			Categorias: []string{"fotos", "contactos", "documentos", "chats"},
		},
		Ahora: ahoraPrueba,
	}
}

// runnerFalso registra los argv y responde como pm; puede fallar en un
// paquete concreto.
type runnerFalso struct {
	llamadas [][]string
	fallaEn  string
}

func (r *runnerFalso) Run(_ context.Context, args ...string) (string, error) {
	r.llamadas = append(r.llamadas, append([]string(nil), args...))
	joined := strings.Join(args, " ")
	if r.fallaEn != "" && strings.Contains(joined, r.fallaEn) {
		return "Failure [DELETE_FAILED_INTERNAL_ERROR]", fmt.Errorf("exit status 1")
	}
	switch {
	case strings.Contains(joined, "list packages -e"):
		return "package:com.samsung.android.bixby.agent\npackage:com.android.systemui\n", nil
	case strings.Contains(joined, "list packages -d"):
		return "package:com.spotify.music\n", nil
	case strings.Contains(joined, "disable-user"):
		return "Package " + args[len(args)-1] + " new state: disabled-user\n", nil
	case strings.Contains(joined, "pm enable"):
		return "Package " + args[len(args)-1] + " new state: enabled\n", nil
	}
	return "", fmt.Errorf("comando inesperado: %s", joined)
}

func TestCatalogoVerdeRojoYDesconocido(t *testing.T) {
	if zona, _ := Clasificar("com.miui.msa.global"); zona != ZonaVerde {
		t.Fatalf("msa debía ser verde, es %s", zona)
	}
	for _, rojo := range []string{
		"com.android.systemui", "com.google.android.gms",
		"com.android.providers.telephony", // patrón providers
		"com.fake.systemui",               // patrón systemui
		"com.fake.launcher",               // patrón launcher
		"com.fake.permissioncontroller",   // patrón permisos
		"org.teclado.inputmethod.latin",   // patrón teclado
	} {
		if zona, _ := Clasificar(rojo); zona != ZonaRoja {
			t.Errorf("%s debía ser rojo, es %s", rojo, zona)
		}
	}
	if zona, _ := Clasificar("com.example.loquesea"); zona != ZonaDesconocida {
		t.Fatalf("desconocido debía ser desconocida, es %s", zona)
	}
	// Ninguna ficha verde puede caer en un patrón rojo.
	for _, e := range Catalogo {
		if e.Zona == ZonaVerde {
			if zona, _ := Clasificar(e.Paquete); zona != ZonaVerde {
				t.Errorf("ficha verde %s clasifica como %s", e.Paquete, zona)
			}
		}
		if !PaqueteValido(e.Paquete) && e.Paquete != "android" {
			t.Errorf("paquete de catálogo no válido: %s", e.Paquete)
		}
	}
}

func TestPlanBloqueaRojoDesconocidoYAplicados(t *testing.T) {
	plan, err := ConstruirPlan("R5CX123ABC", Desactivar, []string{
		"com.miui.msa.global", "com.miui.msa.global", // duplicado
		"com.android.systemui",    // rojo
		"com.example.desconocida", // desconocido
		"com.spotify.music",       // ya desactivado
		"com.netflix.mediaclient", // verde pero no instalado
		"paquete;rm -rf",          // inyección
	}, inventarioPrueba(), ahoraPrueba)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Pasos) != 1 || plan.Pasos[0].Paquete != "com.miui.msa.global" {
		t.Fatalf("pasos inesperados: %+v", plan.Pasos)
	}
	if len(plan.Bloqueados) != 5 {
		t.Fatalf("bloqueados esperados 5, hay %d: %+v", len(plan.Bloqueados), plan.Bloqueados)
	}
	if plan.Hash == "" || !strings.HasPrefix(plan.ConfirmacionEsperada(), "CONFIRMO ") {
		t.Fatalf("hash/confirmación mal formados: %q %q", plan.Hash, plan.ConfirmacionEsperada())
	}
	// Mismo contenido, mismo hash; otro serial, otro hash.
	otro, _ := ConstruirPlan("R5CX123ABC", Desactivar,
		[]string{"com.miui.msa.global"}, inventarioPrueba(), ahoraPrueba.Add(time.Hour))
	if otro.Hash != plan.Hash {
		t.Fatal("el hash debe depender del contenido, no de la hora ni de los bloqueados")
	}
}

func TestPlanReactivarAdmiteRojoPeroNoDesconocido(t *testing.T) {
	inv := inventarioPrueba()
	inv.Paquetes["com.android.systemui"] = false // alguien lo desactivó antes
	plan, err := ConstruirPlan("R5CX123ABC", Reactivar, []string{
		"com.android.systemui", "com.example.desconocida", "com.spotify.music",
	}, inv, ahoraPrueba)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Pasos) != 2 || len(plan.Bloqueados) != 1 {
		t.Fatalf("pasos=%+v bloqueados=%+v", plan.Pasos, plan.Bloqueados)
	}
}

func planDesactivar(t *testing.T) *Plan {
	t.Helper()
	plan, err := ConstruirPlan("R5CX123ABC", Desactivar,
		[]string{"com.samsung.android.bixby.agent", "com.miui.msa.global"},
		inventarioPrueba(), ahoraPrueba)
	if err != nil {
		t.Fatal(err)
	}
	return plan
}

func TestEjecutarExigeConfirmacionDelHash(t *testing.T) {
	plan := planDesactivar(t)
	runner := &runnerFalso{}
	if _, err := Ejecutar(context.Background(), runner, plan, "CONFIRMO 000000000000", compuertaOK()); err == nil {
		t.Fatal("confirmación ajena al hash debía fallar")
	}
	if len(runner.llamadas) != 0 {
		t.Fatal("sin confirmación válida no debe llamarse a adb")
	}
	res, err := Ejecutar(context.Background(), runner, plan, plan.ConfirmacionEsperada(), compuertaOK())
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Aplicados) != 2 || len(runner.llamadas) != 2 {
		t.Fatalf("aplicados=%v llamadas=%v", res.Aplicados, runner.llamadas)
	}
	esperado := "-s R5CX123ABC shell pm disable-user --user 0 com.miui.msa.global"
	if strings.Join(runner.llamadas[0], " ") != esperado {
		t.Fatalf("argv inesperado: %v", runner.llamadas[0])
	}
	for _, llamada := range runner.llamadas {
		if strings.Contains(strings.Join(llamada, " "), "uninstall") {
			t.Fatal("jamás se desinstala")
		}
	}
}

func TestEjecutarRechazaPlanManipulado(t *testing.T) {
	plan := planDesactivar(t)
	plan.Pasos = append(plan.Pasos, Paso{Paquete: "com.android.systemui"})
	runner := &runnerFalso{}
	if _, err := Ejecutar(context.Background(), runner, plan, plan.ConfirmacionEsperada(), compuertaOK()); err == nil {
		t.Fatal("plan manipulado (hash viejo) debía rechazarse")
	}
	// Aunque recalcule el hash, la zona roja lo frena.
	plan.Hash = plan.calcularHash()
	if _, err := Ejecutar(context.Background(), runner, plan, plan.ConfirmacionEsperada(), compuertaOK()); err == nil {
		t.Fatal("paso rojo debía rechazarse aunque el hash cuadre")
	}
	if len(runner.llamadas) != 0 {
		t.Fatal("no debe llamarse a adb con un plan rechazado")
	}
}

func TestEjecutarSeDetieneEnElFalloYRevertir(t *testing.T) {
	plan := planDesactivar(t)
	runner := &runnerFalso{fallaEn: "com.samsung.android.bixby.agent"}
	res, err := Ejecutar(context.Background(), runner, plan, plan.ConfirmacionEsperada(), compuertaOK())
	if err == nil || res.Fallo != "com.samsung.android.bixby.agent" {
		t.Fatalf("debía detenerse en bixby: res=%+v err=%v", res, err)
	}
	if len(res.Aplicados) != 1 || res.Aplicados[0] != "com.miui.msa.global" {
		t.Fatalf("aplicados antes del fallo: %v", res.Aplicados)
	}
	runner2 := &runnerFalso{}
	rev, err := Revertir(context.Background(), runner2, plan, res.Aplicados)
	if err != nil || len(rev.Aplicados) != 1 {
		t.Fatalf("revertir: %+v %v", rev, err)
	}
	if got := strings.Join(runner2.llamadas[0], " "); got != "-s R5CX123ABC shell pm enable com.miui.msa.global" {
		t.Fatalf("argv de reversión inesperado: %s", got)
	}
	if _, err := Revertir(context.Background(), runner2, plan, []string{"com.android.systemui"}); err == nil {
		t.Fatal("revertir no debe tocar paquetes fuera del plan")
	}
}

func TestCompuertaBloqueos(t *testing.T) {
	if bloqueos := compuertaOK().Evaluar("R5CX123ABC"); len(bloqueos) != 0 {
		t.Fatalf("compuerta sana debía abrir: %v", bloqueos)
	}
	casos := map[string]func(*Compuerta){
		"sin inventario":         func(c *Compuerta) { c.Inventario = nil },
		"inventario ajeno":       func(c *Compuerta) { c.Inventario.Serial = "OTRO123" },
		"inventario viejo":       func(c *Compuerta) { c.Inventario.CapturadoEn = ahoraPrueba.Add(-48 * time.Hour) },
		"inventario editado":     func(c *Compuerta) { c.Inventario.Paquetes["com.miui.msa.global"] = false },
		"sin respaldo":           func(c *Compuerta) { c.Respaldo = nil },
		"respaldo sin verificar": func(c *Compuerta) { c.Respaldo.Verificado = false },
		"respaldo sin hash":      func(c *Compuerta) { c.Respaldo.SHA256 = "abc" },
		"respaldo viejo":         func(c *Compuerta) { c.Respaldo.CreadoEn = ahoraPrueba.Add(-30 * 24 * time.Hour) },
		"respaldo incompleto":    func(c *Compuerta) { c.Respaldo.Categorias = []string{"fotos"} },
		"batería crítica": func(c *Compuerta) {
			c.Bateria = DiagnosticarBateria([]Muestra{{En: ahoraPrueba, Nivel: 50, Hinchada: true}})
		},
	}
	for nombre, mutar := range casos {
		c := compuertaOK()
		mutar(c)
		if bloqueos := c.Evaluar("R5CX123ABC"); len(bloqueos) == 0 {
			t.Errorf("%s: la compuerta debía bloquear", nombre)
		}
		// Y Ejecutar no debe ni llamar a adb.
		plan := planDesactivar(t)
		runner := &runnerFalso{}
		if _, err := Ejecutar(context.Background(), runner, plan, plan.ConfirmacionEsperada(), c); err == nil {
			t.Errorf("%s: Ejecutar debía negarse", nombre)
		}
		if len(runner.llamadas) != 0 {
			t.Errorf("%s: se llamó a adb con la compuerta cerrada", nombre)
		}
	}
}

func TestCapturarYParsearInventario(t *testing.T) {
	runner := &runnerFalso{}
	inv, err := CapturarInventario(context.Background(), runner, "R5CX123ABC", ahoraPrueba)
	if err != nil {
		t.Fatal(err)
	}
	if !inv.Paquetes["com.android.systemui"] || inv.Paquetes["com.spotify.music"] {
		t.Fatalf("inventario mal parseado: %+v", inv.Paquetes)
	}
	if inv.HashGuardado != inv.Hash() {
		t.Fatal("el hash guardado debe coincidir al capturar")
	}
	if _, err := ParsearInventario("R5CX123ABC", "esto no es pm\n", "", ahoraPrueba); err == nil {
		t.Fatal("salida rara debía rechazarse")
	}
	if _, err := CapturarInventario(context.Background(), runner, "serial;malo", ahoraPrueba); err == nil {
		t.Fatal("serial con inyección debía rechazarse")
	}
}

func buscarHallazgo(inf *InformeBateria, codigo string) *Hallazgo {
	for i := range inf.Hallazgos {
		if inf.Hallazgos[i].Codigo == codigo {
			return &inf.Hallazgos[i]
		}
	}
	return nil
}

func TestBateriaNocheSaltosYPantalla(t *testing.T) {
	base := time.Date(2026, 12, 17, 23, 0, 0, 0, time.UTC)
	// Noche: 100 → 76 en 8 h en reposo = 3 %/h, alto.
	inf := EvaluarNoche(
		Muestra{En: base, Nivel: 100},
		Muestra{En: base.Add(8 * time.Hour), Nivel: 76},
	)
	h := buscarHallazgo(inf, "drenaje-noche")
	if h == nil || h.Severidad != SevAlta || inf.DrenajeNochePctHora != 3 {
		t.Fatalf("drenaje noche mal diagnosticado: %+v", inf)
	}
	// Noche sana: 100 → 96 en 8 h = 0,5 %/h.
	inf = EvaluarNoche(Muestra{En: base, Nivel: 100}, Muestra{En: base.Add(8 * time.Hour), Nivel: 96})
	if h = buscarHallazgo(inf, "drenaje-noche"); h == nil || h.Severidad != SevInfo {
		t.Fatalf("noche sana debía ser info: %+v", inf.Hallazgos)
	}
	// Salto: −8% en 10 minutos sin cargar; y subida sin cargar.
	inf = DiagnosticarBateria([]Muestra{
		{En: base, Nivel: 80, PantallaEncendida: true},
		{En: base.Add(10 * time.Minute), Nivel: 72, PantallaEncendida: true},
		{En: base.Add(20 * time.Minute), Nivel: 76, PantallaEncendida: true},
	})
	saltos := 0
	for _, hall := range inf.Hallazgos {
		if hall.Codigo == "salto-nivel" {
			saltos++
		}
	}
	if saltos != 2 {
		t.Fatalf("saltos esperados 2, hallazgos: %+v", inf.Hallazgos)
	}
	// Pantalla: 90 → 65 en 1 h = 25 %/h, alto.
	inf = DiagnosticarBateria([]Muestra{
		{En: base, Nivel: 90, PantallaEncendida: true},
		{En: base.Add(time.Hour), Nivel: 65, PantallaEncendida: true},
	})
	if h = buscarHallazgo(inf, "drenaje-pantalla"); h == nil || h.Severidad != SevAlta {
		t.Fatalf("drenaje pantalla mal diagnosticado: %+v", inf.Hallazgos)
	}
}

func TestBateriaHinchadaSaludYTemperatura(t *testing.T) {
	base := ahoraPrueba
	inf := DiagnosticarBateria([]Muestra{{En: base, Nivel: 60, Hinchada: true}})
	if !inf.Critico || buscarHallazgo(inf, "bateria-hinchada") == nil {
		t.Fatalf("hinchada debía ser crítica: %+v", inf)
	}
	inf = DiagnosticarBateria([]Muestra{{En: base, Nivel: 60, Salud: "dead"}})
	if !inf.Critico {
		t.Fatal("salud dead debía ser crítica")
	}
	inf = DiagnosticarBateria([]Muestra{{En: base, Nivel: 60, TempC: 57}})
	if !inf.Critico || buscarHallazgo(inf, "temperatura-critica") == nil {
		t.Fatalf("57 °C debía ser crítico: %+v", inf.Hallazgos)
	}
	inf = DiagnosticarBateria([]Muestra{{En: base, Nivel: 60, TempC: 46, Salud: "good"}})
	if inf.Critico || buscarHallazgo(inf, "temperatura-alta") == nil {
		t.Fatalf("46 °C debía ser alto, no crítico: %+v", inf.Hallazgos)
	}
	if len(ProtocoloPruebaNoche()) < 5 {
		t.Fatal("el protocolo de la noche debe tener pasos completos")
	}
}

func TestParsearDumpsysBattery(t *testing.T) {
	salida := "Current Battery Service state:\n" +
		"  AC powered: false\n  USB powered: true\n  status: 2\n" +
		"  health: 2\n  level: 87\n  scale: 100\n  voltage: 4123\n  temperature: 285\n"
	m, err := ParsearDumpsysBattery(salida, ahoraPrueba, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if m.Nivel != 87 || !m.Cargando || m.Salud != "good" || m.TempC != 28.5 || m.VoltajeMV != 4123 {
		t.Fatalf("muestra mal parseada: %+v", m)
	}
	if _, err := ParsearDumpsysBattery("sin datos", ahoraPrueba, false, false); err == nil {
		t.Fatal("salida sin nivel debía fallar")
	}
}
