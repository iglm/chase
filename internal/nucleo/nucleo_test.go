package nucleo

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"image"
	"image/color"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestBoveda61(t *testing.T) {
	b, err := NuevaBoveda("frase-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	b.chunkSize = 4
	if err := b.Guardar("a1", "audio", "nota", []byte("0123456789")); err != nil {
		t.Fatal(err)
	}
	if got, _ := b.LeerFragmento("a1", 1); string(got) != "4567" {
		t.Fatalf("fragmento: %q", got)
	}
	raw, _ := b.Exportar()
	if strings.Contains(string(raw), "0123456789") {
		t.Fatal("exportó texto claro")
	}
	b2, err := ImportarBoveda(raw)
	if err != nil || b2.Desbloqueada() {
		t.Fatal("importada debe venir bloqueada")
	}
	if _, err := b2.Leer("a1"); err == nil {
		t.Fatal("leyó bloqueada")
	}
	if err := b2.Desbloquear("frase-mala-123"); err == nil {
		t.Fatal("aceptó frase mala")
	}
	if err := b2.Desbloquear("frase-de-prueba"); err != nil {
		t.Fatal(err)
	}
	if got, _ := b2.Leer("a1"); string(got) != "0123456789" {
		t.Fatalf("lectura: %q", got)
	}
	b2.Bloquear()
	if _, err := b2.LeerFragmento("a1", 0); err == nil {
		t.Fatal("leyó tras bloquear")
	}
}

func TestSandbox67(t *testing.T) {
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	payload := []byte("codigo skill")
	s := Skill{Nombre: "riego", Version: "1.0.0", Autor: "casa",
		Permisos: []string{"leer-notas", "gastar"}, SHA256: HuellaPayload(payload),
		Limites: Limites{SegundosCPU: 10, MemoriaMB: 128}}
	FirmarSkill(&s, priv)
	if errs := VerificarSkill(s, payload); len(errs) != 0 {
		t.Fatal(errs)
	}
	if errs := VerificarSkill(s, []byte("otro")); len(errs) == 0 {
		t.Fatal("aceptó payload distinto")
	}
	s2 := s
	s2.Permisos = []string{"leer-notas", "gastar", "red"} // firma ya no cubre
	if errs := VerificarSkill(s2, payload); len(errs) == 0 {
		t.Fatal("aceptó permisos alterados tras firmar")
	}
	c := Concesion{Permisos: map[string]bool{"leer-notas": true, "gastar": true},
		Vence: time.Now().Add(time.Hour)}
	if err := c.Puede(s, "leer-notas", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := c.Puede(s, "gastar", time.Now()); err == nil {
		t.Fatal("gastar sin confirmación por pieza")
	}
	if _, err := ResolverDentro("/base", "../fuera"); err == nil {
		t.Fatal("escapó del sandbox")
	}
	if p, err := ResolverDentro("/base", "datos/x.txt"); err != nil || p != "/base/datos/x.txt" {
		t.Fatal(p, err)
	}
}

type motorFalso struct{ nombre string }

func (m motorFalso) Nombre() string { return m.nombre }
func (m motorFalso) Transcribir(ctx context.Context, a []byte, i string) (string, error) {
	return "hola", nil
}
func (m motorFalso) Sintetizar(ctx context.Context, texto, voz string) ([]byte, error) {
	return []byte("audio"), nil
}

func TestMotores24628(t *testing.T) {
	sha := strings.Repeat("a", 64)
	stt := NuevoRegistroSTT()
	if _, _, err := stt.Elegir("es", 4096, true); err == nil {
		t.Fatal("eligió motor inexistente")
	}
	_ = stt.Registrar(motorFalso{"remoto"}, InfoMotor{"remoto", []string{"es"}, false, 512, sha, true})
	_ = stt.Registrar(motorFalso{"local"}, InfoMotor{"local", []string{"es"}, true, 1024, sha, true})
	_ = stt.Registrar(motorFalso{"sinverificar"}, InfoMotor{"sinverificar", []string{"es"}, true, 128, sha, false})
	_, info, err := stt.Elegir("es", 4096, false)
	if err != nil || info.Nombre != "local" {
		t.Fatal(info, err)
	}
	tts := NuevoRegistroTTS()
	_ = tts.Registrar(motorFalso{"voz"}, InfoMotor{"voz", []string{"es"}, true, 256, sha, true})
	if _, _, err := tts.Elegir("es", 1024); err != nil {
		t.Fatal(err)
	}
	if trozos := TrocearTTS("Uno dos. Tres cuatro. Cinco.", 12); len(trozos) < 2 {
		t.Fatal(trozos)
	}
	// 6: banco etiquetado
	var muestras []MuestraSonido
	for i, et := range []string{"lluvia", "lluvia", "motor", "motor"} {
		muestras = append(muestras, MuestraSonido{ID: string(rune('a' + i)), Etiqueta: et,
			Fuente: "campo", Consentido: true, SHA256: strings.Repeat(string(rune('1'+i)), 64),
			Features: []float64{1, 2}})
	}
	banco := BancoSonidos{muestras}
	if errs := ValidarBanco(banco, 2); len(errs) != 0 {
		t.Fatal(errs)
	}
	tr, te := PartirBanco(banco, 0.5)
	if len(tr.Muestras) != 2 || len(te.Muestras) != 2 {
		t.Fatal(len(tr.Muestras), len(te.Muestras))
	}
	ex, _, err := Metricas([]string{"a", "b"}, []string{"a", "a"})
	if err != nil || ex != 0.5 {
		t.Fatal(ex, err)
	}
	// 28: dron
	v, err := ImportarVueloCSV("vuelo.csv",
		"tiempo,lat,lon,alt_m,foto\n2026-12-17T10:00:00Z,4.4,-76.1,50,f1.jpg\n2026-12-17T10:01:00Z,4.41,-76.1,50,f2.jpg\n")
	if err != nil || len(v.Puntos) != 2 {
		t.Fatal(v, err)
	}
	if _, err := ImportarVueloCSV("x", "t,lat,lon,alt\nmal,999,0,0\n"); err == nil {
		t.Fatal("aceptó vuelo inválido")
	}
	dets, _ := ContadorManual{[]Deteccion{
		{"planta", 4.4, -76.1, "f1"}, {"planta", 4.40001, -76.1, "f2"}, {"planta", 4.41, -76.1, "f2"},
	}}.Contar(v)
	if r := ResumenConteo(dets, 5); r["planta"] != 2 {
		t.Fatal(r)
	}
}

func TestDesktopD11D55D83D96D97(t *testing.T) {
	gen := func(ctx context.Context, emitir func(string) error) error {
		for _, tok := range []string{"Ho", "la", " mundo"} {
			if err := emitir(tok); err != nil {
				return err
			}
		}
		return nil
	}
	rec := httptest.NewRecorder()
	HandlerChatSSE(gen)(rec, httptest.NewRequest("POST", "/api/chat", nil))
	cuerpo := rec.Body.String()
	if strings.Count(cuerpo, "data: ") != 4 || !strings.Contains(cuerpo, `"tipo":"fin"`) {
		t.Fatal(cuerpo)
	}
	var fin EventoSSE
	for _, linea := range strings.Split(cuerpo, "\n") {
		if strings.HasPrefix(linea, "data: ") {
			_ = json.Unmarshal([]byte(linea[6:]), &fin)
		}
	}
	if fin.Tokens != 3 || !CumplePrimerTexto(fin) {
		t.Fatal(fin)
	}
	if m := ElegirModo(4, ""); m.Nombre != "ligero" || m.Animaciones {
		t.Fatal(m)
	}
	med := Medir(time.Now(), ElegirModo(4, ""))
	if med.Modo != "ligero" || med.PresupuestoMB != 256 || med.HeapMB <= 0 {
		t.Fatal(med)
	}
	p := PreferenciasA11y{ReducirMovimiento: true, EscalaLetra: 1.5}
	if p.Validar() != nil || !strings.Contains(p.CSS(), "prefers-reduced-motion") ||
		!strings.Contains(p.CSS(), "font-size:150%") {
		t.Fatal(p.CSS())
	}
	ratio, err := ContrasteWCAG("#000000", "#FFFFFF")
	if err != nil || ratio < 20.9 || ratio > 21.1 {
		t.Fatal(ratio, err)
	}
	d, err := DescriptorPara("linux")
	if err != nil || !strings.Contains(d.Backend, "Secret Service") {
		t.Fatal(d, err)
	}
	if _, err := DescriptorPara("plan9"); err == nil {
		t.Fatal("plataforma inventada")
	}
	ll := NuevoLlaveroMemoria()
	_ = ll.Guardar("chase", "prueba", "senuelo-no-real")
	if v, _ := ll.Leer("chase", "prueba"); v != "senuelo-no-real" {
		t.Fatal(v)
	}
	_ = ll.Borrar("chase", "prueba")
	if _, err := ll.Leer("chase", "prueba"); err == nil {
		t.Fatal("no borró")
	}
}

func TestMiniAppsD17D31D34D36D37D39(t *testing.T) {
	m := MiniApp{ID: "fert", Nombre: "Fertilizante", Version: "1.0.0",
		Permisos: []string{"leer-notas"}, Entrada: "index.html"}
	if errs := m.Validar(); len(errs) != 0 {
		t.Fatal(errs)
	}
	if !strings.Contains(m.IframeSandbox(), `sandbox="allow-scripts"`) ||
		strings.Contains(m.IframeSandbox(), "allow-same-origin") {
		t.Fatal(m.IframeSandbox())
	}
	if kg, _ := MiniAppFertilizante(200, 2.5); kg != 500 {
		t.Fatal(kg)
	}
	cita, err := NuevaCitaWeb("https://ejemplo.org/a", "Título", "texto citado", time.Now())
	if err != nil || !cita.Verificar() || !strings.Contains(cita.Formatear(), "ejemplo.org") {
		t.Fatal(cita, err)
	}
	if _, err := NuevaCitaWeb("file:///etc/passwd", "x", "y", time.Now()); err == nil {
		t.Fatal("citó file://")
	}
	d := DiffLineas("a\nb\nc", "a\nB\nc\nd")
	if AplicarDiff(d) != "a\nB\nc\nd" || RevertirDiff(d) != "a\nb\nc" {
		t.Fatal(d)
	}
	if strings.Contains(DiffHTML(DiffLineas("<x>", "<y>")), "<x>") {
		t.Fatal("diff sin escapar")
	}
	img := image.NewRGBA(image.Rect(0, 0, 10, 10))
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			if (x+y)%2 == 0 {
				img.SetRGBA(x, y, color.RGBA{0, 0, 0, 255})
			} else {
				img.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
			}
		}
	}
	out := Difuminar(img, []image.Rectangle{image.Rect(2, 2, 8, 8)}, 2)
	if out.RGBAAt(0, 0) != img.RGBAAt(0, 0) {
		t.Fatal("tocó fuera del rectángulo")
	}
	if c := out.RGBAAt(5, 5); c.R == 0 || c.R == 255 {
		t.Fatal("no difuminó el centro", c)
	}
	ahora := time.Now()
	reglas := []ReglaPermiso{
		{"carpeta", "/finca", "leer", true, time.Time{}},
		{"carpeta", "/finca/privado", "leer", false, time.Time{}},
		{"sitio", "ejemplo.org", "enviar", true, ahora.Add(-time.Hour)}, // vencida
	}
	if !DecidirPermiso(reglas, "carpeta", "/finca/notas", "leer", ahora) {
		t.Fatal("debió permitir")
	}
	if DecidirPermiso(reglas, "carpeta", "/finca/privado/x", "leer", ahora) {
		t.Fatal("regla específica deniega")
	}
	if DecidirPermiso(reglas, "sitio", "ejemplo.org", "enviar", ahora) {
		t.Fatal("regla vencida permitió")
	}
	if DecidirPermiso(nil, "app", "x", "leer", ahora) {
		t.Fatal("sin regla debe denegar")
	}
	estado := map[string]string{"bandeja": "0"}
	res := Simular(estado, AccionSimulable{Tipo: "correo", Resumen: "enviar",
		Efectos: []string{"sale 1 correo"}, Cambios: map[string]string{"bandeja": "1"}})
	if res.Ejecutado || estado["bandeja"] != "0" || res.Despues["bandeja"] != "1" {
		t.Fatal(res, estado)
	}
	if r2 := Simular(estado, AccionSimulable{Tipo: "correo"}); len(r2.Bloqueos) == 0 {
		t.Fatal("simuló sin efectos declarados")
	}
}
