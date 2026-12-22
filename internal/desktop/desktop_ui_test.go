package desktop

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iglm/chase/internal/agent"
)

// Lucas 2026-12-15 noche: desktop no puede ser una caja de chat
// pelada; interfaz verdadera con paneles que hacen cosas reales.
// Lucas 2026-12-22 mañana (poda de botones aprobada, decisión
// del integrador sobre el «7 botones» literal): la pantalla
// principal es el chat y sus únicos controles son ☰, ＋ Nuevo
// chat, 📌 Panel, Dictar, Foto/Adjuntar y Enviar; la tira de
// estado vivo es texto informativo sin botón. Todo lo demás vive
// dentro de ☰ en una sola lista, incluidas Dosis, Cuentas y el
// interruptor Modelo fuerte. Sin perder capacidades: Centro,
// Ajustes y paleta Ctrl+K conservan grafo, conectores,
// herramientas, archivos y presupuesto.
func paginaDesktopServida(t *testing.T) string {
	t.Helper()
	a, err := agent.New(t.TempDir(), t.TempDir()+"/ledger.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	s := New(a)
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, testReq("GET", "/?token="+s.Token, nil))
	if rec.Code != 200 {
		t.Fatal(rec.Code)
	}
	return rec.Body.String()
}

func TestDesktopInterfazCompleta(t *testing.T) {
	body := paginaDesktopServida(t)
	for _, want := range []string{
		// Cabecera podada: solo ☰, título, nuevo chat y panel.
		`id="menuBtn"`, `id="btnNuevo"`, `id="btnPanel"`,
		// Composer podado: Dictar, Foto/Adjuntar y Enviar.
		`id="btnMic"`, `id="btnAdjuntar"`, "Foto/Adjuntar",
		`id="enviar"`, `id="adjFoto"`, `id="adjArchivo"`,
		// Una sola lista de menú dentro de ☰, con Dosis, Cuentas
		// y el interruptor Modelo fuerte.
		`id="menuCentro"`, `id="menuMemoria"`, "Notas y memoria",
		`id="qaDosis"`, `id="qaCuentas"`,
		`id="btnFuerte"`, `role="switch"`, "Modelo fuerte: apagado",
		`id="menuTermux"`, `id="campoHibrido"`, `id="aprobaciones"`,
		`id="menuConfigurar"`, `id="menuAjustes"`, `id="menuAyuda"`,
		// Acceso avanzado desde Ajustes, no navegación principal.
		`id="setGrafo"`, `id="setConectores"`,
		// Capacidades intactas: vistas, centro, paleta, endpoints.
		`id="viewGrafo"`, `id="viewPanel"`, `id="viewNotas"`,
		`id="viewCentro"`, `id="inspector"`, `id="paleta"`, `id="ajustes"`,
		"Paleta de comandos", "Estado vivo", "Chats paralelos",
		"/api/chats/rename", "/api/chats/delete", "/api/connectors",
		"/api/graph", "/api/health", "/api/status", "/api/notes",
		"/api/notes/read", "/api/export", "exportarChat",
		`id="selProveedor"`, `id="selModelo"`, "/api/modelo/probar",
		// Inspector: estado + actualizaciones, sin navegación.
		`id="inspRefrescar"`, `id="inspActualizaciones"`,
		"Buscar y aplicar actualizaciones",
		// Estado vivo como texto informativo, sin botón: el toque
		// para abrirlo es 📌 Panel.
		`<div id="estadoVivo"`,
		// Por chat: abrir + menú ⋯ (exportar vive ahí).
		"chat-menu", "⬇ Exportar (Markdown)",
		// Error de red humano con reintento (caso Lucas 2026-12-22).
		"Chase se está reiniciando", "apiReintento", "addErrorRed",
		"fetchDescarga",
		"↻ Reintentar", `id="listaError"`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("desktop sin %q", want)
		}
	}
	// Lo podado no vuelve: botones de cabecera duplicados, Estado
	// engañoso, parrilla CARDS, Limpiar, bloques duplicados,
	// navegación del inspector y error crudo en inglés.
	for _, banned := range []string{
		`id="btnGrafo"`, `id="btnTools"`, `id="btnConn"`, `id="btnStatus"`,
		`id="btnNotas"`, `id="btnPaleta"`, `id="btnExportar"`,
		`id="btnAjustes"`, `id="btnTema"`, `id="btnMas"`, `id="btnMenos"`,
		`id="btnAyuda"`, `id="btnFilita"`, `id="btnMemoria"`,
		`id="btnArchivos"`, `id="btnPresupuesto"`, `id="btnSidebar"`,
		`id="cardGrid"`, "const CARDS", `id="btnLimpiar"`,
		`id="btnPlantillas"`, `id="qaPreguntar"`, `id="qaBuscar"`,
		"Accesos rápidos", "mobile-sections", `id="btnPrimerExito"`,
		`id="inspFilitaBtn"`, `id="inspHerramientas"`, `id="inspMemoria"`,
		`id="inspArchivos"`, `id="inspPresupuesto"`, `id="inspConectores"`,
		`id="inspNotas"`, `id="inspGrafo"`, `id="evPanel"`,
		"📊 Estado", "Reiniciar Chase", "Failed to fetch",
		"No pude cargar este chat: '+e)", "chase-primer-exito",
		`id="dash"`,
		// La tira de estado no vuelve a ser botón, la parrilla de
		// acciones rápidas no vuelve a la pantalla principal y el
		// error crudo no vuelve a los toast de descarga/exportar.
		`<button id="estadoVivo"`, "$('estadoVivo').onclick",
		`id="accionesRapidas"`, `id="setCards"`,
		"No pude exportar: '+e)", "No pude descargar: '+e)",
		"apiReintento('/api/chats/new'",
	} {
		if strings.Contains(body, banned) {
			t.Fatalf("botón podado sigue en la página: %q", banned)
		}
	}
	// Nada de CDN ni fuentes externas: la interfaz es incrustada y
	// funciona sin internet en loopback.
	for _, banned := range []string{"cdn.", "googleapis", "unpkg", "jsdelivr", "/chase-foto.jpg", `id="hero"`} {
		if strings.Contains(body, banned) {
			t.Fatalf("desktop depende de red externa: %q", banned)
		}
	}
	if strings.Contains(body, "__TOKEN__") {
		t.Fatal("token sin sustituir en la página")
	}
}

// segmentoEntre devuelve el tramo servido entre dos marcas, para
// verificar DÓNDE vive cada control y no solo que existe.
func segmentoEntre(t *testing.T, body, inicio, fin string) string {
	t.Helper()
	i := strings.Index(body, inicio)
	if i < 0 {
		t.Fatalf("sin marca inicial %q", inicio)
	}
	j := strings.Index(body[i:], fin)
	if j < 0 {
		t.Fatalf("sin marca final %q tras %q", fin, inicio)
	}
	return body[i : i+j]
}

// funcionJS extrae una función del JS servido balanceando llaves,
// para verificar su contrato interno y no solo su presencia.
func funcionJS(t *testing.T, body, firma string) string {
	t.Helper()
	i := strings.Index(body, firma)
	if i < 0 {
		t.Fatalf("sin función %q en el JS servido", firma)
	}
	abre := strings.Index(body[i:], "{")
	if abre < 0 {
		t.Fatalf("función %q sin cuerpo", firma)
	}
	profundidad := 0
	for k := i + abre; k < len(body); k++ {
		switch body[k] {
		case '{':
			profundidad++
		case '}':
			profundidad--
			if profundidad == 0 {
				return body[i : k+1]
			}
		}
	}
	t.Fatalf("función %q sin cerrar", firma)
	return ""
}

// Revisión en frío 2026-12-22, bloqueo grave móvil/APK: el menú ☰
// nunca se abría porque la inicialización añadía side-collapsed
// también ≤820px (esa clase impone display:none al cajón) y
// abrirSide() en la rama móvil solo añadía open+scrim sin quitarla.
// El contrato que lo impide, verificado sobre el JS servido:
// abrirSide quita side-collapsed incondicionalmente ANTES de la
// rama por ancho, y la inicialización solo colapsa con la guarda
// innerWidth>820 en cada cláusula que añade la clase.
func TestMenuMovilAbreElCajon(t *testing.T) {
	body := paginaDesktopServida(t)
	// La interacción existe: side-collapsed oculta el cajón a
	// cualquier ancho y .open es lo que lo trae en el móvil.
	for _, want := range []string{
		"body.side-collapsed aside#side{display:none}",
		"aside.open{transform:none}",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("CSS del cajón sin %q", want)
		}
	}
	abrir := funcionJS(t, body, "function abrirSide()")
	quita := strings.Index(abrir, "document.body.classList.remove('side-collapsed')")
	rama := strings.Index(abrir, "if(window.innerWidth<=820)")
	if quita < 0 || rama < 0 {
		t.Fatalf("abrirSide sin quitar side-collapsed o sin rama móvil: %s", abrir)
	}
	if quita > rama {
		t.Fatalf("abrirSide quita side-collapsed DESPUÉS de la rama por ancho: en móvil el cajón queda display:none: %s", abrir)
	}
	if strings.Contains(abrir[:quita], "if(") {
		t.Fatalf("abrirSide quita side-collapsed solo bajo condición: %s", abrir)
	}
	for _, want := range []string{
		"$('side').classList.add('open')",
		"$('scrim').classList.add('show')",
	} {
		if idx := strings.Index(abrir, want); idx < rama {
			t.Fatalf("abrirSide sin %q en la rama móvil: %s", want, abrir)
		}
	}
	// Inicialización: cada add('side-collapsed') del bloque debe
	// estar en una cláusula guardada por innerWidth>820; un else o
	// un catch sin guarda reintroduce el bloqueo en el móvil.
	init := segmentoEntre(t, body,
		"try{const sidebarVisible=localStorage.getItem('chase-sidebar')",
		"aplicarPrefs();cargarStatus();")
	const anade = "document.body.classList.add('side-collapsed')"
	if !strings.Contains(init, anade) {
		t.Fatalf("inicialización sin colapso por defecto en pantalla ancha: %s", init)
	}
	for resto := init; ; {
		idx := strings.Index(resto, anade)
		if idx < 0 {
			break
		}
		clausula := resto[:idx]
		if corte := strings.LastIndexAny(clausula, ";{}"); corte >= 0 {
			clausula = clausula[corte+1:]
		}
		if !strings.Contains(clausula, "window.innerWidth>820") {
			t.Fatalf("inicialización colapsa sin guarda de ancho (cláusula %q): en móvil ☰ no abre", clausula)
		}
		resto = resto[idx+len(anade):]
	}
}

// Decisión del integrador 2026-12-22: la pantalla principal queda
// solo con ☰, Nuevo chat, Panel, Dictar, Foto/Adjuntar y Enviar.
// Dosis, Cuentas y el interruptor Modelo fuerte viven en la lista
// única del menú ☰ y la tira estadoVivo es texto sin botón.
func TestPantallaPrincipalSeisControles(t *testing.T) {
	body := paginaDesktopServida(t)
	menu := segmentoEntre(t, body, `<div class="menu-list">`, "</div></nav>")
	for _, want := range []string{
		`id="qaDosis"`, `id="qaCuentas"`,
		`id="btnFuerte"`, `role="switch"`, `aria-checked="false"`,
		"Modelo fuerte: apagado",
	} {
		if !strings.Contains(menu, want) {
			t.Fatalf("menú ☰ sin %q", want)
		}
	}
	cabecera := segmentoEntre(t, body, "<header>", "</header>")
	for _, want := range []string{`id="menuBtn"`, `id="btnNuevo"`, `id="btnPanel"`} {
		if !strings.Contains(cabecera, want) {
			t.Fatalf("cabecera sin %q", want)
		}
	}
	principal := segmentoEntre(t, body, `<main id="contenido"`,
		`<section class="view" id="viewNotas">`)
	for _, banned := range []string{
		`id="qaDosis"`, `id="qaCuentas"`, `id="btnFuerte"`,
		`id="accionesRapidas"`, `<button id="estadoVivo"`,
	} {
		if strings.Contains(principal, banned) {
			t.Fatalf("pantalla principal con control fuera de la lista aprobada: %q", banned)
		}
	}
	if !strings.Contains(principal, `<div id="estadoVivo"`) {
		t.Fatal("tira estadoVivo no es texto informativo")
	}
	composer := segmentoEntre(t, body, `<div id="composer">`, "</section>")
	for _, want := range []string{`id="btnMic"`, `id="btnAdjuntar"`, `id="enviar"`} {
		if !strings.Contains(composer, want) {
			t.Fatalf("composer sin %q", want)
		}
	}
	// El interruptor conserva estado y función: alterna fuerte,
	// sincroniza aria y anuncia el estado en su propio texto.
	if !strings.Contains(body, "fuerte=!fuerte") ||
		!strings.Contains(body, "setAttribute('aria-checked'") ||
		!strings.Contains(body, "Modelo fuerte: encendido") {
		t.Fatal("interruptor Modelo fuerte sin estado/función completos")
	}
}

// Revisión en frío 2026-12-22: exportar/descargar imprimían el
// «TypeError: Failed to fetch» crudo por fetch directo fuera de
// api(), y nuevoChat reintentaba un POST no idempotente pudiendo
// crear chats duplicados.
func TestDescargasYNuevoChatSinErrorCrudoNiDuplicados(t *testing.T) {
	body := paginaDesktopServida(t)
	ayudante := funcionJS(t, body, "async function fetchDescarga(path)")
	if !strings.Contains(ayudante, "throw errorRed()") ||
		!strings.Contains(ayudante, "AbortError") {
		t.Fatalf("fetchDescarga no convierte el fallo de red en errorRed(): %s", ayudante)
	}
	for _, firma := range []string{
		"async function descargarArchivo(path,name)",
		"async function exportarChat(id,title)",
	} {
		fn := funcionJS(t, body, firma)
		if !strings.Contains(fn, "fetchDescarga(") ||
			!strings.Contains(fn, "e.esRed?MSG_REINICIO") {
			t.Fatalf("%s sin descarga envuelta ni mensaje humano: %s", firma, fn)
		}
		sinAyudante := strings.ReplaceAll(fn, "fetchDescarga(", "")
		if strings.Contains(sinAyudante, "fetch(") ||
			strings.Contains(fn, "'+e)") || strings.Contains(fn, "+e}") {
			t.Fatalf("%s con fetch directo o error crudo en toast: %s", firma, fn)
		}
	}
	nuevo := funcionJS(t, body, "async function nuevoChat()")
	if !strings.Contains(nuevo, "await api('/api/chats/new'") ||
		strings.Contains(nuevo, "apiReintento") {
		t.Fatalf("nuevoChat debe usar api() simple, sin reintento: %s", nuevo)
	}
	// apiReintento queda solo para lecturas idempotentes: ninguna
	// llamada suya lleva un POST.
	for resto := body; ; {
		idx := strings.Index(resto, "apiReintento(")
		if idx < 0 {
			break
		}
		ventana := resto[idx:]
		if len(ventana) > 160 {
			ventana = ventana[:160]
		}
		if strings.Contains(ventana, "method:'POST'") {
			t.Fatalf("apiReintento sobre POST no idempotente: %s", ventana)
		}
		resto = resto[idx+len("apiReintento("):]
	}
}
