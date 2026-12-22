package aprendizaje

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/iglm/chase/internal/schedule"
)

func ahoraPrueba() time.Time {
	loc, _ := time.LoadLocation("America/Bogota")
	return time.Date(2026, 12, 22, 8, 0, 0, 0, loc)
}

func TestConsultasCuatroIdiomas(t *testing.T) {
	consultas := Consultas(ConfigDefecto())
	if len(consultas) != 32 {
		t.Fatalf("consultas %d, quiero 32 (8 temas × 4 idiomas)", len(consultas))
	}
	porIdioma := map[string]int{}
	for _, c := range consultas {
		porIdioma[c.Idioma]++
		if strings.Contains(c.Web, "site:") {
			t.Errorf("consulta web general con site: (nace vacía): %q", c.Web)
		}
		if !strings.Contains(c.X, "-is:retweet lang:"+c.Idioma) {
			t.Errorf("consulta X sin filtro de idioma: %q", c.X)
		}
		if (c.Idioma == "es" || c.Idioma == "en") && !strings.HasPrefix(c.WebX, "site:x.com ") {
			t.Errorf("variante site:x.com ausente en %s: %q", c.Idioma, c.WebX)
		}
		if (c.Idioma == "zh" || c.Idioma == "ja") && c.WebX != "" {
			t.Errorf("variante site:x.com no debe ir en %s", c.Idioma)
		}
	}
	for _, id := range []string{"es", "en", "zh", "ja"} {
		if porIdioma[id] != 8 {
			t.Errorf("idioma %s: %d consultas, quiero 8", id, porIdioma[id])
		}
	}
	// Traducciones reales, no el tema en español repetido.
	var zh, ja string
	for _, c := range consultas {
		if c.Tema == "proyectos open source de Muse" && c.Idioma == "zh" {
			zh = c.Web
		}
		if c.Tema == "Muse para ganar dinero" && c.Idioma == "ja" {
			ja = c.Web
		}
	}
	if !strings.Contains(zh, "开源") || !strings.Contains(ja, "稼ぐ") {
		t.Errorf("traducciones zh/ja falsas: zh=%q ja=%q", zh, ja)
	}
	// Tema personalizado: literal con Muse si no lo trae.
	custom := Consultas(Config{Temas: []string{"agentes para caficultura"}})
	if len(custom) != 4 || !strings.Contains(custom[0].Web, "agentes para caficultura Muse") {
		t.Errorf("tema personalizado mal: %+v", custom)
	}
}

func TestFiltroPublicidadClasificacionFuente(t *testing.T) {
	if pub, _ := EsPublicidad("Muse curso pago, buy now", ""); !pub {
		t.Error("publicidad no detectada")
	}
	if pub, _ := EsPublicidad("Muse 报名付费课程", ""); !pub {
		t.Error("publicidad zh no detectada")
	}
	if pub, _ := EsPublicidad("Tutorial gratuito de Muse", ""); pub {
		t.Error("tutorial gratuito marcado publicidad")
	}
	casos := []struct{ titulo, url, quiero string }{
		{"Muse open source 开源项目", "https://github.com/x/y", CatOpenSource},
		{"Nueva Muse Skill para Excel", "https://example.com/a", CatSkill},
		{"Prompt workflow automatización Muse", "https://example.com/b", CatPromptFlujo},
		{"Recurso gratis Muse 免费", "https://example.com/c", CatRecursoGratis},
		{"Ganar dinero con Muse, monetización", "https://example.com/d", CatMonetizacion},
		{"Eficiencia con Muse: ahorra tiempo", "https://example.com/e", CatEficiencia},
		{"Tutorial Muse paso a paso", "https://example.com/f", CatTutorial},
	}
	for _, c := range casos {
		if got := Clasificar(c.titulo, "", c.url); got != c.quiero {
			t.Errorf("Clasificar(%q) = %s, quiero %s", c.titulo, got, c.quiero)
		}
	}
	if FuenteDe("https://x.com/a/status/123", "") != FuenteXWeb ||
		FuenteDe("https://twitter.com/a/status/123", "") != FuenteXWeb ||
		FuenteDe("https://github.com/a/b", "") != FuenteWeb ||
		FuenteDe("https://x.com/a/status/123", FuenteXAPI) != FuenteXAPI {
		t.Error("fuente por host real mal marcada")
	}
	if URLCanonica("https://www.X.com/a/status/123?s=20&t=abc&utm_source=x#frag") !=
		"https://x.com/a/status/123" {
		t.Errorf("canónica X mal: %s", URLCanonica("https://www.X.com/a/status/123?s=20&t=abc&utm_source=x#frag"))
	}
}

// buscadorFalso devuelve candidatos fijos solo en la primera
// consulta web es; el resto vacío. Sin red.
func buscadorFalso(cands []Candidato) Buscador {
	var mu sync.Mutex
	hecho := false
	return func(ctx context.Context, c Consulta) ([]Candidato, error) {
		mu.Lock()
		defer mu.Unlock()
		if c.Modo == "web" && c.Idioma == "es" && !hecho {
			hecho = true
			return cands, nil
		}
		return nil, nil
	}
}

func TestCicloSinRedFiltroDedupCuarentena(t *testing.T) {
	dir := t.TempDir()
	cfg := ConfigDefecto()
	cfg.Activo = true
	ahora := ahoraPrueba()
	cands := []Candidato{
		{Titulo: "Muse Skill para Excel", URL: "https://example.com/muse-skill-excel?utm_source=x",
			Resumen:   "Skill reutilizable de Muse con workflow completo, ejemplos prácticos paso a paso para hojas de cálculo, reportes y automatización diaria.",
			Publicado: "2026-12-22 07:00"},
		// Duplicado de la anterior con rastreo distinto.
		{Titulo: "Muse Skill para Excel", URL: "https://example.com/muse-skill-excel?fbclid=zzz",
			Resumen: "Skill reutilizable de Muse."},
		{Titulo: "Curso pago de Muse, buy now", URL: "https://example.com/curso",
			Resumen: "Compra ahora mi curso de Muse"},
		{Titulo: "El clima en Sevilla hoy", URL: "https://example.com/clima",
			Resumen: "Sin relación con el tema buscado"},
		{Titulo: "Muse en X: nuevo flujo", URL: "https://x.com/alguien/status/123456",
			Resumen: "Prompt workflow de Muse para automatizar reportes"},
		{Titulo: "Skill ya dominada de Muse", URL: "https://example.com/dominada",
			Resumen: "La skill cosecha-maxima de Muse ya existe en la casa"},
	}
	lector := func(ctx context.Context, h Hallazgo) (Lectura, error) {
		if strings.Contains(h.URL, "x.com") {
			return Lectura{}, errors.New("página no legible sin API")
		}
		return Lectura{Titulo: h.Titulo, Texto: "Método leído en destino para Muse: instalar la skill y correr el workflow.",
			Publicado: "2026-12-22 07:00", Enlaces: []string{"https://example.com/muse-skill-excel"}}, nil
	}
	base, resumen, err := Ciclo(context.Background(), dir, cfg, Base{},
		buscadorFalso(cands), lector, []string{"cosecha-maxima"}, ahora)
	if err != nil {
		t.Fatal(err)
	}
	if resumen.Errores != 0 || resumen.Candidatos != len(cands) {
		t.Errorf("resumen consultas/candidatos mal: %+v", resumen)
	}
	if resumen.Descartados != 2 {
		t.Errorf("descartados %d, quiero 2 (publicidad + ruido)", resumen.Descartados)
	}
	if resumen.Duplicados != 1 {
		t.Errorf("duplicados %d, quiero 1", resumen.Duplicados)
	}
	if resumen.Dominados != 1 {
		t.Errorf("dominados %d, quiero 1", resumen.Dominados)
	}
	if resumen.Nuevos != 2 || resumen.NoVerificados != 1 {
		t.Errorf("nuevos/no-verificados mal: %+v", resumen)
	}
	// La skill verificada de puntaje alto queda en cuarentena con
	// su SKILL.md, sin instalarse en skills vivas.
	if resumen.EnCuarentena != 1 {
		t.Fatalf("en cuarentena %d, quiero 1: %+v", resumen.EnCuarentena, resumen.Hallazgos)
	}
	archivos, _ := filepath.Glob(filepath.Join(dir, "aprendizaje", "cuarentena", "*", "SKILL.md"))
	if len(archivos) != 1 {
		t.Fatalf("SKILL.md en cuarentena: %v", archivos)
	}
	contenido, _ := os.ReadFile(archivos[0])
	if !strings.Contains(string(contenido), "en-cuarentena") ||
		!strings.Contains(string(contenido), "https://example.com/muse-skill-excel") {
		t.Errorf("cuarentena sin estado/enlace:\n%s", contenido)
	}
	// El hallazgo de X no leído queda no-verificado, fuente x-web.
	for _, h := range base.Hallazgos {
		if strings.Contains(h.URL, "x.com") {
			if h.Estado != EstadoNoVerificado || h.Verificado || h.Fuente != FuenteXWeb {
				t.Errorf("hallazgo X mal: %+v", h)
			}
		}
	}
	// Base persistida 0600 y recargable.
	info, err := os.Stat(filepath.Join(dir, "aprendizaje", "base.json"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("base.json permisos: %v %v", info, err)
	}
	recargada, err := CargarBase(dir)
	if err != nil || len(recargada.Hallazgos) != len(base.Hallazgos) || recargada.UltimoCiclo == nil {
		t.Errorf("base recargada mal: %v %+v", err, recargada)
	}

	// Segundo ciclo idéntico: todo duplicado/dominado, nada nuevo.
	_, resumen2, err := Ciclo(context.Background(), dir, cfg, recargada,
		buscadorFalso(cands), lector, []string{"cosecha-maxima"}, ahora.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if resumen2.Nuevos != 0 || resumen2.Actualizaciones != 0 {
		t.Errorf("segundo ciclo debió ser duplicados: %+v", resumen2)
	}

	// Misma URL con contenido distinto: actualización avisada.
	cands[0].Resumen = "Skill reutilizable de Muse, versión 2 con workflow nuevo y más ejemplos prácticos."
	base3, resumen3, err := Ciclo(context.Background(), dir, cfg, recargada,
		buscadorFalso(cands[:1]), lector, nil, ahora.Add(4*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if resumen3.Actualizaciones != 1 {
		t.Fatalf("actualizaciones %d, quiero 1: %+v", resumen3.Actualizaciones, resumen3)
	}
	encontrada := false
	for _, h := range base3.Hallazgos {
		if h.Estado == EstadoActualizacion && strings.Contains(h.Motivo, "actualización") {
			encontrada = true
		}
	}
	if !encontrada {
		t.Error("actualización sin aviso en la base")
	}
}

func TestCicloErroresNoTumbanYCotaX(t *testing.T) {
	cfg := ConfigDefecto()
	cfg.UsarX = true
	cfg.MaxConsultasX = 8
	ahora := ahoraPrueba()
	plan := planConsultas(cfg, ahora)
	x := 0
	for _, c := range plan {
		if c.Modo == "x" {
			x++
		}
	}
	if x != 8 {
		t.Errorf("consultas X %d, quiero cota 8", x)
	}
	buscador := func(ctx context.Context, c Consulta) ([]Candidato, error) {
		return nil, errors.New("buscador caído")
	}
	_, resumen, err := Ciclo(context.Background(), "", cfg, Base{}, buscador, nil, nil, ahora)
	if err != nil {
		t.Fatalf("errores por consulta no deben tumbar el ciclo: %v", err)
	}
	if resumen.Errores != resumen.Consultas || resumen.Nuevos != 0 {
		t.Errorf("resumen de errores mal: %+v", resumen)
	}
}

func TestInformeConEnlacesYNoVerificadoAparte(t *testing.T) {
	cfg := ConfigDefecto()
	ahora := ahoraPrueba()
	base := Base{Hallazgos: []Hallazgo{
		{Titulo: "Repo Muse open source", URL: "https://github.com/ejemplo/repo",
			Fuente: FuenteWeb, Tema: "proyectos open source de Muse", Idioma: "en",
			Categoria: CatOpenSource, Publicado: "2026-12-22 07:00", Descubierto: ahora,
			Estado: EstadoNuevo, Verificado: true, Puntaje: 80},
		{Titulo: "Skill Muse en cuarentena", URL: "https://example.com/skill",
			Fuente: FuenteWeb, Tema: "Muse Skills", Idioma: "es",
			Categoria: CatSkill, Publicado: "2026-12-22 07:00", Descubierto: ahora,
			Estado: EstadoEnCuarentena, Verificado: true, Puntaje: 70,
			Metodo:        "Instalar la skill de Muse y correr el flujo.",
			EnlacesLeidos: []string{"https://github.com/ejemplo/skill"}},
		{Titulo: "Rumor Muse sin leer", URL: "https://x.com/a/status/999",
			Fuente: FuenteXWeb, Tema: "consejos de Muse", Idioma: "es",
			Categoria: CatOtro, Descubierto: ahora, Estado: EstadoNoVerificado,
			Verificado: false, Puntaje: 10},
	}}
	texto := Informe(cfg, base, ahora, &ResumenCiclo{Cuando: ahora, Consultas: 40, Nuevos: 3})
	for _, quiero := range []string{
		"Nuevas formas de uso", "Habilidades en cuarentena",
		"Herramientas candidatas a revisar (sin revisión de código aún)", "Potencial de monetización",
		"Capacidades por desarrollar", "No verificado (aparte",
		"https://github.com/ejemplo/repo", "https://x.com/a/status/999",
		"sin cuenta/API de X", "espejos web", "fecha no verificada",
		"No instalé nada",
	} {
		if !strings.Contains(texto, quiero) {
			t.Errorf("informe sin %q:\n%s", quiero, texto)
		}
	}
	// Lo no verificado va después de su sección, no mezclado.
	if strings.Index(texto, "https://x.com/a/status/999") <
		strings.Index(texto, "No verificado (aparte") {
		t.Error("hallazgo no verificado fuera de su sección")
	}
	// Sin hallazgos: se dice, no se inventa.
	vacio := Informe(cfg, Base{}, ahora, nil)
	if !strings.Contains(vacio, "no invento ninguno") {
		t.Errorf("informe vacío debe declararlo:\n%s", vacio)
	}
}

func TestProgramarIdempotenteYPausar(t *testing.T) {
	dir := t.TempDir()
	loc, _ := time.LoadLocation("America/Bogota")
	store := &schedule.Store{Path: filepath.Join(dir, "schedule.json"),
		LogPath: filepath.Join(dir, "schedule.log.jsonl"), Loc: loc}
	cfg := ConfigDefecto()
	cfg.Activo = true
	ahora := ahoraPrueba()
	jobs, err := Programar(store, cfg, ahora)
	if err != nil || len(jobs) != 3 {
		t.Fatalf("programar: %v %v", jobs, err)
	}
	esperados := map[string]bool{"daily:08:00/ciclo": true, "daily:20:00/ciclo": true, "daily:22:00/informe": true}
	for _, j := range jobs {
		if j.Action != schedule.ActionAprendizaje || !esperados[j.Spec+"/"+j.Payload] {
			t.Errorf("job inesperado: %+v", j)
		}
	}
	// Idempotente: segunda vez no duplica.
	jobs2, err := Programar(store, cfg, ahora)
	if err != nil || len(jobs2) != 3 || len(JobsAprendizaje(store)) != 3 {
		t.Fatalf("programar no idempotente: %v %v", jobs2, err)
	}
	n, err := Pausar(store)
	if err != nil || n != 3 || len(JobsAprendizaje(store)) != 0 {
		t.Fatalf("pausar: n=%d err=%v", n, err)
	}
}

func TestConfigPersistida0600(t *testing.T) {
	dir := t.TempDir()
	cfg := ConfigDefecto()
	cfg.Activo = true
	cfg.Temas = []string{"tema propio"}
	if err := GuardarConfig(dir, cfg); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, "aprendizaje", "config.json"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("config.json permisos: %v %v", info, err)
	}
	leida, err := CargarConfig(dir)
	if err != nil || !leida.Activo || len(leida.Temas) != 1 || leida.Zona != "America/Bogota" ||
		leida.HoraInforme != "22:00" || len(leida.HorasBusqueda) != 2 {
		t.Errorf("config recargada mal: %v %+v", err, leida)
	}
	// Sin archivo: defecto apagado, sin error.
	def, err := CargarConfig(t.TempDir())
	if err != nil || def.Activo || len(def.Temas) != 8 {
		t.Errorf("defecto mal: %v %+v", err, def)
	}
}
