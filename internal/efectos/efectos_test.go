package efectos_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/iglm/chase/internal/efectos"
)

// destinoFalso cuenta efectos reales por clave de idempotencia,
// como un destino con clave nativa: aplicar dos veces la misma
// clave produce UN efecto. Sin clave nativa cuenta cada llamada.
type destinoFalso struct {
	mu       sync.Mutex
	efectos  map[string]int // clave -> veces aplicado de verdad
	llamadas int
}

func nuevoDestino() *destinoFalso { return &destinoFalso{efectos: map[string]int{}} }

func (d *destinoFalso) aplicar(clave string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.llamadas++
	if d.efectos[clave] == 0 {
		d.efectos[clave] = 1
	}
}

func (d *destinoFalso) total() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	n := 0
	for _, v := range d.efectos {
		n += v
	}
	return n
}

func (d *destinoFalso) presente(clave string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.efectos[clave] > 0
}

func abrir(t *testing.T, dir string) *efectos.Store {
	t.Helper()
	s, err := efectos.Open(dir, efectos.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func fichaSMS(id string) efectos.Ficha {
	return efectos.Ficha{
		ID: id, Herramienta: "termuxapi.sms-enviar", Destino: "+573001234567",
		Resumen: "SMS de prueba", ArgsHash: efectos.HashArgs("+573001234567", "hola"),
		Irreversible: true, TieneSonda: true, ManualConfirmado: true,
	}
}

func sondaDelDestino(d *destinoFalso, autoritativo bool) efectos.Sonda {
	return func(_ context.Context, e efectos.Efecto) (efectos.SondaResultado, error) {
		return efectos.SondaResultado{
			Presente: d.presente(e.ClaveIdempotencia), Autitativo: autoritativo,
			Evidencia: "registro del destino falso",
		}, nil
	}
}

// Timeout tras aplicar el efecto: la sonda confirma y el
// reintento no vuelve a despachar. Un solo efecto.
func TestTimeoutConSondaUnSoloEfecto(t *testing.T) {
	dir := t.TempDir()
	s := abrir(t, dir)
	d := nuevoDestino()
	ctx := context.Background()
	despacho := func(_ context.Context, clave string) (string, error) {
		d.aplicar(clave)
		return "", errors.New("timeout esperando respuesta")
	}
	res, err := s.Execute(ctx, fichaSMS("paso-1"), despacho, sondaDelDestino(d, true))
	if err != nil {
		t.Fatalf("la sonda debió confirmar: %v", err)
	}
	if res.Efecto.Estado != efectos.Confirmed {
		t.Fatalf("estado %s, quiero confirmed", res.Efecto.Estado)
	}
	// Reintento del mismo paso: recibo guardado, cero despacho.
	res2, err := s.Execute(ctx, fichaSMS("paso-1"), despacho, sondaDelDestino(d, true))
	if err != nil || res2.Ejecutado {
		t.Fatalf("reintento debió devolver lo guardado: %+v %v", res2, err)
	}
	if d.total() != 1 || d.llamadas != 1 {
		t.Fatalf("efectos=%d llamadas=%d, quiero 1/1", d.total(), d.llamadas)
	}
}

// Timeout sin sonda (irreversible con confirmación del dueño):
// cuarentena, reintento bloqueado, un solo efecto, resolución
// manual solo con la frase exacta.
func TestTimeoutSinSondaCuarentena(t *testing.T) {
	dir := t.TempDir()
	s := abrir(t, dir)
	d := nuevoDestino()
	ctx := context.Background()
	f := fichaSMS("paso-2")
	f.TieneSonda = false
	despacho := func(_ context.Context, clave string) (string, error) {
		d.aplicar(clave)
		return "", errors.New("red caída tras enviar")
	}
	res, err := s.Execute(ctx, f, despacho, nil)
	if !errors.Is(err, efectos.ErrCuarentena) || res.Efecto.Estado != efectos.Quarantine {
		t.Fatalf("quiero cuarentena: %+v %v", res, err)
	}
	if _, err := s.Execute(ctx, f, despacho, nil); !errors.Is(err, efectos.ErrCuarentena) {
		t.Fatalf("reintento debió bloquearse: %v", err)
	}
	if d.total() != 1 || d.llamadas != 1 {
		t.Fatalf("efectos=%d llamadas=%d, quiero 1/1", d.total(), d.llamadas)
	}
	// Frase inexacta no resuelve; la exacta sí.
	if _, err := s.ResolverManual("paso-2", true, "sí, llegó"); err == nil {
		t.Fatal("resolución sin frase exacta debió fallar")
	}
	e, err := s.ResolverManual("paso-2", true, "RESOLVER paso-2 CONFIRMADO")
	if err != nil || e.Estado != efectos.Confirmed {
		t.Fatalf("resolución exacta: %+v %v", e, err)
	}
}

// Irreversible sin sonda y sin confirmación del dueño no corre
// en automático: el despacho ni se llama.
func TestIrreversibleSinSondaNoCorreAutomatico(t *testing.T) {
	s := abrir(t, t.TempDir())
	f := fichaSMS("paso-3")
	f.TieneSonda = false
	f.ManualConfirmado = false
	llamado := false
	_, err := s.Execute(context.Background(), f, func(_ context.Context, _ string) (string, error) {
		llamado = true
		return "ok", nil
	}, nil)
	if !errors.Is(err, efectos.ErrSinSonda) || llamado {
		t.Fatalf("debió negarse sin despachar: err=%v llamado=%v", err, llamado)
	}
}

// Rechazo definitivo = absent con evidencia; el reintento con la
// misma clave sí despacha y el efecto ocurre una sola vez.
func TestRechazoDefinitivoAbsentYReintento(t *testing.T) {
	s := abrir(t, t.TempDir())
	d := nuevoDestino()
	ctx := context.Background()
	intento := 0
	despacho := func(_ context.Context, clave string) (string, error) {
		intento++
		if intento == 1 {
			return "", efectos.Definitivo(errors.New("HTTP 400: número inválido"))
		}
		d.aplicar(clave)
		return "recibo-1", nil
	}
	res, err := s.Execute(ctx, fichaSMS("paso-4"), despacho, sondaDelDestino(d, true))
	if err == nil || res.Efecto.Estado != efectos.Absent {
		t.Fatalf("quiero absent con error: %+v %v", res, err)
	}
	res, err = s.Execute(ctx, fichaSMS("paso-4"), despacho, sondaDelDestino(d, true))
	if err != nil || res.Efecto.Estado != efectos.Confirmed || d.total() != 1 {
		t.Fatalf("reintento tras absent: %+v %v efectos=%d", res, err, d.total())
	}
}

// Muerte simulada en cada frontera: prepared (nunca salió),
// dispatched (salió, nadie asentó el desenlace) y unknown.
// En ninguna el reintento duplica el efecto.
func TestMuerteEnCadaFrontera(t *testing.T) {
	ctx := context.Background()

	// Frontera prepared: se asienta y el proceso muere antes de
	// despachar. Al reabrir sigue prepared y despacha una vez.
	dir := t.TempDir()
	s := abrir(t, dir)
	d := nuevoDestino()
	if _, err := s.Prepare(fichaSMS("muerte-prepared")); err != nil {
		t.Fatal(err)
	}
	s = abrir(t, dir) // reinicio
	res, err := s.Execute(ctx, fichaSMS("muerte-prepared"), func(_ context.Context, clave string) (string, error) {
		d.aplicar(clave)
		return "ok", nil
	}, sondaDelDestino(d, true))
	if err != nil || res.Efecto.Estado != efectos.Confirmed || d.total() != 1 {
		t.Fatalf("prepared: %+v %v efectos=%d", res, err, d.total())
	}

	// Frontera dispatched: el despacho aplica el efecto y el
	// proceso muere (pánico) antes de asentar el desenlace. Al
	// reabrir, dispatched -> unknown (hay sonda); el reintento
	// sondea, confirma y NO re-despacha.
	dir2 := t.TempDir()
	s2 := abrir(t, dir2)
	d2 := nuevoDestino()
	func() {
		defer func() { _ = recover() }()
		_, _ = s2.Execute(ctx, fichaSMS("muerte-dispatched"), func(_ context.Context, clave string) (string, error) {
			d2.aplicar(clave)
			panic("muerte simulada tras despachar")
		}, sondaDelDestino(d2, true))
	}()
	s2 = abrir(t, dir2) // reinicio: recuperación
	e, ok, err := s2.Get("muerte-dispatched")
	if err != nil || !ok || e.Estado != efectos.Unknown {
		t.Fatalf("tras reinicio quiero unknown: %+v ok=%v %v", e, ok, err)
	}
	res, err = s2.Execute(ctx, fichaSMS("muerte-dispatched"), func(_ context.Context, clave string) (string, error) {
		d2.aplicar(clave)
		return "ok", nil
	}, sondaDelDestino(d2, true))
	if err != nil || res.Ejecutado || res.Efecto.Estado != efectos.Confirmed {
		t.Fatalf("reintento tras muerte en dispatched: %+v %v", res, err)
	}
	if d2.total() != 1 || d2.llamadas != 1 {
		t.Fatalf("efectos=%d llamadas=%d, quiero 1/1", d2.total(), d2.llamadas)
	}

	// Frontera unknown sin sonda: muerte en dispatched sin sonda
	// -> cuarentena al reabrir; reintento bloqueado; un efecto.
	dir3 := t.TempDir()
	s3 := abrir(t, dir3)
	d3 := nuevoDestino()
	f3 := fichaSMS("muerte-unknown")
	f3.TieneSonda = false
	func() {
		defer func() { _ = recover() }()
		_, _ = s3.Execute(ctx, f3, func(_ context.Context, clave string) (string, error) {
			d3.aplicar(clave)
			panic("muerte simulada")
		}, nil)
	}()
	s3 = abrir(t, dir3)
	e, _, _ = s3.Get("muerte-unknown")
	if e.Estado != efectos.Quarantine {
		t.Fatalf("sin sonda quiero quarantine, tengo %s", e.Estado)
	}
	if _, err := s3.Execute(ctx, f3, func(_ context.Context, clave string) (string, error) {
		d3.aplicar(clave)
		return "ok", nil
	}, nil); !errors.Is(err, efectos.ErrCuarentena) {
		t.Fatalf("reintento debió bloquearse: %v", err)
	}
	if d3.total() != 1 || d3.llamadas != 1 {
		t.Fatalf("efectos=%d llamadas=%d, quiero 1/1", d3.total(), d3.llamadas)
	}
}

// absent solo con negativo autoritativo tras la ventana: antes
// de la ventana o sin autoridad, sigue incierto.
func TestAbsentSoloAutoritativoTrasVentana(t *testing.T) {
	dir := t.TempDir()
	ahora := time.Now()
	s, err := efectos.Open(dir, efectos.Options{Now: func() time.Time { return ahora }})
	if err != nil {
		t.Fatal(err)
	}
	d := nuevoDestino()
	ctx := context.Background()
	f := fichaSMS("paso-ventana")
	f.VentanaConsistencia = time.Hour
	// El despacho falla sin aplicar (no llegó) y sin desenlace.
	despacho := func(_ context.Context, clave string) (string, error) {
		return "", errors.New("timeout")
	}
	res, err := s.Execute(ctx, f, despacho, sondaDelDestino(d, true))
	if !errors.Is(err, efectos.ErrCuarentena) {
		t.Fatalf("ventana abierta: quiero cuarentena, %+v %v", res, err)
	}
	// Sonda autoritativa pero ventana aún abierta: no absent.
	e, err := s.Sondear(ctx, "paso-ventana", sondaDelDestino(d, true))
	if err != nil || e.Estado == efectos.Absent {
		t.Fatalf("absent prematuro: %+v %v", e, err)
	}
	// Ventana cumplida + negativo autoritativo: absent, y el
	// re-despacho con la misma clave produce el único efecto.
	ahora = ahora.Add(2 * time.Hour)
	e, err = s.Sondear(ctx, "paso-ventana", sondaDelDestino(d, true))
	if err != nil || e.Estado != efectos.Absent {
		t.Fatalf("quiero absent tras ventana: %+v %v", e, err)
	}
	res, err = s.Execute(ctx, f, func(_ context.Context, clave string) (string, error) {
		d.aplicar(clave)
		return "ok", nil
	}, sondaDelDestino(d, true))
	if err != nil || res.Efecto.Estado != efectos.Confirmed || d.total() != 1 {
		t.Fatalf("re-despacho tras absent: %+v %v efectos=%d", res, err, d.total())
	}

	// Negativo NO autoritativo nunca da absent, ni tras ventana.
	f2 := fichaSMS("paso-no-autoritativo")
	_, _ = s.Execute(ctx, f2, despacho, sondaDelDestino(d, false))
	ahora = ahora.Add(48 * time.Hour)
	e, _ = s.Sondear(ctx, "paso-no-autoritativo", sondaDelDestino(d, false))
	if e.Estado == efectos.Absent {
		t.Fatalf("negativo no autoritativo no puede dar absent: %+v", e)
	}
}

// Cuarentena bloquea dependientes; la rama independiente avanza.
func TestCuarentenaBloqueaDependientes(t *testing.T) {
	s := abrir(t, t.TempDir())
	d := nuevoDestino()
	ctx := context.Background()
	f := fichaSMS("raiz")
	f.TieneSonda = false
	_, _ = s.Execute(ctx, f, func(_ context.Context, clave string) (string, error) {
		d.aplicar(clave)
		return "", errors.New("timeout")
	}, nil)

	dependiente := fichaSMS("dependiente")
	dependiente.DependeDe = []string{"raiz"}
	if _, err := s.Execute(ctx, dependiente, func(_ context.Context, clave string) (string, error) {
		d.aplicar(clave)
		return "ok", nil
	}, sondaDelDestino(d, true)); !errors.Is(err, efectos.ErrDependencia) {
		t.Fatalf("dependiente debió bloquearse: %v", err)
	}
	independiente := fichaSMS("independiente")
	res, err := s.Execute(ctx, independiente, func(_ context.Context, clave string) (string, error) {
		d.aplicar(clave)
		return "ok", nil
	}, sondaDelDestino(d, true))
	if err != nil || res.Efecto.Estado != efectos.Confirmed {
		t.Fatalf("rama independiente debió avanzar: %+v %v", res, err)
	}
	bloqueados, err := s.BloqueadosPor()
	if err != nil || len(bloqueados["raiz"]) != 1 {
		t.Fatalf("bloqueados por raíz: %v %v", bloqueados, err)
	}
	// Resuelta la raíz, el dependiente avanza.
	if _, err := s.ResolverManual("raiz", true, "RESOLVER raiz CONFIRMADO"); err != nil {
		t.Fatal(err)
	}
	res, err = s.Execute(ctx, dependiente, func(_ context.Context, clave string) (string, error) {
		d.aplicar(clave)
		return "ok", nil
	}, sondaDelDestino(d, true))
	if err != nil || res.Efecto.Estado != efectos.Confirmed {
		t.Fatalf("dependiente tras resolver raíz: %+v %v", res, err)
	}
}

// Compensación como efecto explícito enlazado.
func TestCompensacionEnlazada(t *testing.T) {
	s := abrir(t, t.TempDir())
	d := nuevoDestino()
	ctx := context.Background()
	_, err := s.Execute(ctx, fichaSMS("original"), func(_ context.Context, clave string) (string, error) {
		d.aplicar(clave)
		return "ok", nil
	}, sondaDelDestino(d, true))
	if err != nil {
		t.Fatal(err)
	}
	comp := efectos.Ficha{
		ID: "comp-1", Herramienta: "termuxapi.sms-enviar", Destino: "+573001234567",
		Resumen: "SMS de corrección", Irreversible: true, ManualConfirmado: true,
	}
	res, err := s.Compensar(ctx, "original", comp, func(_ context.Context, clave string) (string, error) {
		d.aplicar(clave)
		return "ok", nil
	}, nil)
	if err != nil || res.Efecto.Estado != efectos.Compensated {
		t.Fatalf("compensación: %+v %v", res, err)
	}
	enlazado, ok, _ := s.Get("comp-1")
	if !ok || enlazado.CompensaA != "original" || enlazado.Estado != efectos.Confirmed {
		t.Fatalf("efecto de compensación enlazado: %+v", enlazado)
	}
}

// Poda: solo terminales viejos; unknown/quarantine jamás.
func TestPodaSoloTerminalesViejos(t *testing.T) {
	dir := t.TempDir()
	ahora := time.Now()
	s, err := efectos.Open(dir, efectos.Options{Now: func() time.Time { return ahora }})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	d := nuevoDestino()
	_, _ = s.Execute(ctx, fichaSMS("viejo-confirmado"), func(_ context.Context, clave string) (string, error) {
		d.aplicar(clave)
		return "ok", nil
	}, sondaDelDestino(d, true))
	f := fichaSMS("vieja-cuarentena")
	f.TieneSonda = false
	_, _ = s.Execute(ctx, f, func(_ context.Context, clave string) (string, error) {
		d.aplicar(clave)
		return "", errors.New("timeout")
	}, nil)
	ahora = ahora.Add(90 * 24 * time.Hour)
	podados, err := s.Prune(ahora.Add(-30 * 24 * time.Hour))
	if err != nil || podados != 1 {
		t.Fatalf("podados=%d err=%v, quiero 1", podados, err)
	}
	if _, ok, _ := s.Get("viejo-confirmado"); ok {
		t.Fatal("el terminal viejo debió podarse")
	}
	if e, ok, _ := s.Get("vieja-cuarentena"); !ok || e.Estado != efectos.Quarantine {
		t.Fatalf("la cuarentena jamás se poda: %+v ok=%v", e, ok)
	}
}

// Corrupción intermedia = fallo cerrado; cola rasgada se ignora.
// Secretos nunca llegan al WAL; permisos 0700/0600.
func TestWALCorrupcionSecretosPermisos(t *testing.T) {
	dir := t.TempDir()
	s := abrir(t, dir)
	f := fichaSMS("con-secreto")
	f.Resumen = "SMS con token=supersecreto123456 y Bearer abcdefghijklmnopqrstuvwxyz012345"
	_, err := s.Execute(context.Background(), f, func(_ context.Context, _ string) (string, error) {
		return "recibo api_key=otrosecreto987654", nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	wal := filepath.Join(dir, "efectos.wal.jsonl")
	raw, err := os.ReadFile(wal)
	if err != nil {
		t.Fatal(err)
	}
	for _, secreto := range []string{"supersecreto123456", "otrosecreto987654", "abcdefghijklmnopqrstuvwxyz012345"} {
		if strings.Contains(string(raw), secreto) {
			t.Fatalf("secreto en el WAL: %s", secreto)
		}
	}
	if fi, _ := os.Stat(dir); fi.Mode().Perm() != 0o700 {
		t.Fatalf("dir %o, quiero 700", fi.Mode().Perm())
	}
	if fi, _ := os.Stat(wal); fi.Mode().Perm() != 0o600 {
		t.Fatalf("wal %o, quiero 600", fi.Mode().Perm())
	}
	// Cola rasgada: se ignora y el store abre.
	fh, _ := os.OpenFile(wal, os.O_APPEND|os.O_WRONLY, 0o600)
	_, _ = fh.WriteString("{\"v\":1,\"efecto\":{\"id\":\"rasgado\"")
	_ = fh.Close()
	if _, err := efectos.Open(dir, efectos.Options{}); err != nil {
		t.Fatalf("cola rasgada debió ignorarse: %v", err)
	}
	// Corrupción intermedia: fallo cerrado.
	lineas := strings.Split(strings.TrimSpace(string(raw)), "\n")
	corrupto := lineas[0] + "\nNO-ES-JSON\n" + strings.Join(lineas[1:], "\n") + "\n"
	if err := os.WriteFile(wal, []byte(corrupto), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := efectos.Open(dir, efectos.Options{}); err == nil {
		t.Fatal("corrupción intermedia debió fallar cerrado")
	}
}

// Mismo paso desde muchas goroutines: un solo despacho.
func TestConcurrenteMismoPaso(t *testing.T) {
	s := abrir(t, t.TempDir())
	d := nuevoDestino()
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = s.Execute(ctx, fichaSMS("concurrente"), func(_ context.Context, clave string) (string, error) {
				d.aplicar(clave)
				return "ok", nil
			}, sondaDelDestino(d, true))
		}()
	}
	wg.Wait()
	if d.total() != 1 || d.llamadas != 1 {
		t.Fatalf("efectos=%d llamadas=%d, quiero 1/1", d.total(), d.llamadas)
	}
}

// Conflicto de clave para el mismo id: no se despacha nada.
func TestConflictoDeClave(t *testing.T) {
	s := abrir(t, t.TempDir())
	ctx := context.Background()
	f := fichaSMS("conflicto")
	f.ClaveIdempotencia = "clave-a"
	if _, err := s.Prepare(f); err != nil {
		t.Fatal(err)
	}
	f.ClaveIdempotencia = "clave-b"
	if _, err := s.Execute(ctx, f, func(_ context.Context, _ string) (string, error) {
		return "ok", nil
	}, nil); !errors.Is(err, efectos.ErrConflicto) {
		t.Fatalf("quiero ErrConflicto: %v", err)
	}
}
