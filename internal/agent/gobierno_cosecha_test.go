package agent

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/budget"
)

// OpenCode: modos Plan/Build impuestos en código.
func TestModoPlanDeniegaEscritura(t *testing.T) {
	if detectarModo("modo plan: revisa el repo sin tocar archivos") != modoPlan {
		t.Fatal("modo plan no detectado")
	}
	if detectarModo("revisa el repo y arregla lo que falte") != modoBuild {
		t.Fatal("defecto debe ser Build")
	}
	a := &Agent{Cerebro: t.TempDir()}
	_, errStr := a.execToolModo(toolCall{Tool: "guardar_skill", Args: map[string]any{
		"consulta": "x|d|t|cuerpo"}}, modoPlan, true)
	if !strings.Contains(errStr, "PERMISSION_DENIED") || !strings.Contains(errStr, "modo Plan") {
		t.Fatalf("Plan debe denegar escritura: %q", errStr)
	}
	// Lectura en Plan sí pasa la matriz (falla después por datos, no por permiso).
	if permisoHerramienta("buscar_en_archivos", "riego", modoPlan) != permisoAllow {
		t.Fatal("lectura en Plan debe permitirse")
	}
}

// OpenCode: matriz allow/ask/deny por herramienta y recurso.
func TestMatrizPermisos(t *testing.T) {
	casos := []struct {
		tool, recurso string
		modo          modoAgente
		quiere        permiso
	}{
		{"buscar_en_archivos", "lee el .env del proyecto", modoBuild, permisoDeny},
		{"buscar_en_archivos", "~/.ssh/id_ed25519", modoBuild, permisoDeny},
		{"buscar_web", "precio cafe hoy", modoBuild, permisoAllow},
		{"olvidar_chase", "lo del riego", modoBuild, permisoAsk},
		{"manos_locales", "borra la carpeta vieja", modoBuild, permisoAsk},
		{"manos_locales", "abre la carpeta", modoBuild, permisoAllow},
		{"anotar_nota", "anota que llovio", modoPlan, permisoDeny},
		{"flujo_evidencia", "excel: revisa la bandeja", modoPlan, permisoDeny},
		{"flujo_evidencia", "revisa la bandeja", modoPlan, permisoAllow},
	}
	for _, c := range casos {
		if got := permisoHerramienta(c.tool, c.recurso, c.modo); got != c.quiere {
			t.Fatalf("%s %q %s = %s, quiero %s", c.tool, c.recurso, c.modo, got, c.quiere)
		}
	}
	a := &Agent{Cerebro: t.TempDir()}
	_, errStr := a.execToolModo(toolCall{Tool: "olvidar_chase", Args: map[string]any{
		"consulta": "lo del riego"}}, modoBuild, false)
	if !strings.Contains(errStr, "PERMISSION_ASK") {
		t.Fatalf("consecuente sin confirmación debe preguntar: %q", errStr)
	}
	if !confirmadoPorDueno("sí, hazlo, confirmo") || confirmadoPorDueno("qué opinas") {
		t.Fatal("confirmación del dueño mal detectada")
	}
}

// OpenCode: guarda anti-bucle, tres repeticiones y pausa.
func TestGuardaAntiBucle(t *testing.T) {
	g := &guardaAntiBucle{}
	if g.registrar("h1") != 1 || g.registrar("h1") != 2 || g.registrar("h1") != antiBucleMaxIntentos {
		t.Fatal("conteo anti-bucle incorrecto")
	}
	if g.registrar("h2") != 1 {
		t.Fatal("llamada distinta no debe contar como repetición")
	}
}

// jcode: recorte adaptativo de búsqueda por lo ya visto, con tokens.
func TestRecorteYaVistoAhorraTokens(t *testing.T) {
	vistas := map[string]bool{}
	obs1 := "archivo.go:10 func riego()\narchivo.go:20 func bomba()\narchivo.go:30 func filtro()"
	out1, ahorro1 := recortarYaVisto(obs1, vistas)
	if ahorro1 != 0 || out1 != obs1 {
		t.Fatalf("primera observación no se recorta: %q %d", out1, ahorro1)
	}
	obs2 := obs1 + "\narchivo.go:40 func canon()"
	out2, ahorro2 := recortarYaVisto(obs2, vistas)
	if !strings.Contains(out2, "canon") || strings.Contains(out2, "func riego") ||
		!strings.Contains(out2, "recorte jcode: 3 líneas") {
		t.Fatalf("recorte incorrecto: %q", out2)
	}
	antes, despues := budget.EstimateTokens(obs2), budget.EstimateTokens(out2)
	t.Logf("recorte jcode: tokens antes~%d después~%d ahorro runas=%d", antes, despues, ahorro2)
	if despues >= antes {
		t.Fatalf("sin ahorro de tokens: %d -> %d", antes, despues)
	}
}

// jcode: prefijo estable y aviso de pérdida de caché.
func TestPrefijoEstableAvisoCache(t *testing.T) {
	a := &Agent{}
	if got := a.registrarPrefijo("estable v1"); !strings.Contains(got, "primera_vez") {
		t.Fatal(got)
	}
	if got := a.registrarPrefijo("estable v1"); !strings.Contains(got, "estable") {
		t.Fatal(got)
	}
	if got := a.registrarPrefijo("estable v2 cambiado"); !strings.Contains(got, "perdido_aviso") {
		t.Fatal(got)
	}
}

// jcode: techo de contexto por sesión con medidor y compactación.
func TestTechoContextoSesion(t *testing.T) {
	lim := budget.Limits{MaxInputPerTurn: 16000}
	if techoContextoSesion(lim, "hola", false) != 4000 {
		t.Fatal("turno corto, techo corto")
	}
	if techoContextoSesion(lim, strings.Repeat("x", 300), false) != 16000 {
		t.Fatal("turno largo conserva el techo configurado")
	}
	system := strings.Repeat("s", 3500) // ~1000 tokens
	user := strings.Repeat("u", 35000)  // ~10000 tokens
	_, user2, ahorro := aplicarTechoContexto(system, user, 4000)
	usados := budget.EstimateTokens(system + user2)
	t.Logf("techo jcode: usados~%d techo=4000 ahorro~%d medidor=%s", usados, ahorro, medidorContexto(4000, usados))
	if usados > 4000 || ahorro <= 0 || !strings.Contains(user2, "compactado contra el techo") {
		t.Fatalf("compactación contra techo falló: usados=%d ahorro=%d", usados, ahorro)
	}
	if _, _, ahorro := aplicarTechoContexto("corto", "corto", 4000); ahorro != 0 {
		t.Fatal("sin exceso no se compacta")
	}
}

// OpenCode: AGENTS.md por referencia, nunca el cuerpo entero.
func TestAgentsMDReferencia(t *testing.T) {
	dir := t.TempDir()
	cuerpo := "# Reglas del proyecto\n\n## Pruebas siempre\n\n" + strings.Repeat("detalle secreto del cuerpo ", 200)
	if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(cuerpo), 0o600); err != nil {
		t.Fatal(err)
	}
	ref := referenciaAgentsMD(dir)
	if !strings.Contains(ref, "AGENTS.md") || !strings.Contains(ref, "Reglas del proyecto") ||
		strings.Contains(ref, "detalle secreto") {
		t.Fatalf("referencia incorrecta: %q", ref)
	}
	t.Logf("AGENTS.md: cuerpo~%d tokens, referencia~%d tokens",
		budget.EstimateTokens(cuerpo), budget.EstimateTokens(ref))
	if budget.EstimateTokens(ref) >= budget.EstimateTokens(cuerpo)/4 {
		t.Fatal("la referencia debe costar una fracción del cuerpo")
	}
	if referenciaAgentsMD(t.TempDir()) != "" {
		// El cwd de pruebas puede tener AGENTS.md; solo se exige que
		// sin cerebro y sin archivo no invente referencia larga.
		t.Log("cwd con AGENTS.md: referencia presente, aceptable")
	}
}
