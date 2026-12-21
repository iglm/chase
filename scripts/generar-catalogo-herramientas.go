//go:build ignore

// Genera la documentación completa del catálogo de herramientas
// locales de Chase desde el catálogo vivo (internal/tools:
// Catalog, MasterCatalog120, Registry y ToolCounts), para que la
// documentación nunca afirme un conteo ni una herramienta que el
// binario no tenga. Solo biblioteca estándar de Go:
//
//	go run scripts/generar-catalogo-herramientas.go          # escribe las docs
//	go run scripts/generar-catalogo-herramientas.go -check   # verifica sin escribir
//
// Escribe docs/herramientas-catalogo.md y
// docs/herramientas-catalogo.en.md. Con -check regenera en memoria,
// exige que los archivos en disco sean idénticos, verifica los
// conteos contra el catálogo vivo y que todo enlace relativo de
// las dos docs del catálogo y de herramientas-locales(.en).md
// apunte a un archivo existente (y que las anclas del índice
// existan). Sale con código distinto de cero si algo no cuadra.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/iglm/chase/internal/tools"
)

// entry es una entrada de Catalog() con su ficha del registro
// único y el grupo documental al que pertenece.
type entry struct {
	tool   tools.Tool
	spec   tools.Spec
	group  string // clave de grupo
	family string // familia (ampliación 60), si aplica
}

// groupOrder fija el orden documental de los grupos.
var groupOrder = []string{
	"nucleo", "universal", "avanzada", "auxiliares",
	"expansion60", "oleadas", "especiales", "despachador",
}

var groupTitleES = map[string]string{
	"nucleo":      "Núcleo: cálculo, texto y campo en lenguaje natural",
	"universal":   "Universales: estadística, finanzas, formato y diagnóstico",
	"avanzada":    "Suite avanzada: Excel, PDF y repositorios (nombre explícito)",
	"auxiliares":  "Auxiliares locales: preparar y auditar antes de un modelo auxiliar",
	"expansion60": "Ampliación de 60: vida real en 12 familias (nombre explícito)",
	"oleadas":     "Oleadas 2–4: familias cosechadas de Python a Go (prefijo explícito)",
	"especiales":  "Negocios, trading analítico paper y ciencia de datos",
	"despachador": "Despachador del catálogo maestro de 120",
}

var groupTitleEN = map[string]string{
	"nucleo":      "Core: calculation, text and field work in natural language",
	"universal":   "Universal: statistics, finance, formats and diagnostics",
	"avanzada":    "Advanced suite: Excel, PDF and repositories (explicit name)",
	"auxiliares":  "Local auxiliaries: prepare and audit before an auxiliary model",
	"expansion60": "60-tool expansion: real life in 12 families (explicit name)",
	"oleadas":     "Waves 2–4: families harvested from Python to Go (explicit prefix)",
	"especiales":  "Business, paper analytical trading and data science",
	"despachador": "Dispatcher for the 120-tool master catalog",
}

// familyEN traduce los nombres de familia (maestro 120 y
// ampliación 60); lo no traducido queda en español, declarado.
var familyEN = map[string]string{
	"1. Contexto, Memoria y Ahorro de Tokens":                "1. Context, Memory and Token Saving",
	"2. Razonamiento Lógico, Reglas y Decisión":              "2. Logical Reasoning, Rules and Decision",
	"3. Búsqueda Local, Indexación y Recuperación":           "3. Local Search, Indexing and Retrieval",
	"4. Código, Configuración, Repositorios y DevOps":        "4. Code, Configuration, Repositories and DevOps",
	"5. Datos, Gráficos, Series y Análisis Cuantitativo":     "5. Data, Charts, Series and Quantitative Analysis",
	"6. Documentos, Redacción Técnica y Citación":            "6. Documents, Technical Writing and Citation",
	"7. Tiempo, Agenda, Tareas y Ventanas Operativas":        "7. Time, Agenda, Tasks and Operating Windows",
	"8. Finanzas Personales, Presupuestos e Impuestos":       "8. Personal Finance, Budgets and Taxes",
	"9. Salud, Bienestar y Actividad Física (No Médico)":     "9. Health, Wellbeing and Physical Activity (Not Medical)",
	"10. Viajes, Logística, Rutas y Movilidad":               "10. Travel, Logistics, Routes and Mobility",
	"11. Aprendizaje, Estudio y Memoria Activa":              "11. Learning, Study and Active Memory",
	"12. Seguridad Local, Permisos, Auditoría y Resiliencia": "12. Local Security, Permissions, Auditing and Resilience",
	"Hogar, cocina y compras":                                "Home, kitchen and shopping",
	"Campo, agua y terreno":                                  "Field, water and land",
	"Negocio y ventas":                                       "Business and sales",
	"Datos y oficina":                                        "Data and office",
	"Texto y documentos":                                     "Text and documents",
	"Código y web":                                           "Code and web",
	"Tiempo y productividad":                                 "Time and productivity",
	"Finanzas personales":                                    "Personal finance",
	"Educación y estudio":                                    "Education and study",
	"Viajes y movilidad":                                     "Travel and mobility",
	"Seguridad y privacidad":                                 "Security and privacy",
	"Energía y ambiente":                                     "Energy and environment",
}

func main() {
	check := flag.Bool("check", false, "verifica docs, conteos y enlaces sin escribir")
	rootFlag := flag.String("root", "", "raíz del repo (por defecto se busca go.mod hacia arriba)")
	flag.Parse()

	root, err := findRoot(*rootFlag)
	if err != nil {
		fatal(err)
	}
	entries, master, counts := loadCatalog()
	es := render(entries, master, counts, false)
	en := render(entries, master, counts, true)

	files := map[string]string{
		filepath.Join(root, "docs", "herramientas-catalogo.md"):    es,
		filepath.Join(root, "docs", "herramientas-catalogo.en.md"): en,
	}
	if *check {
		for path, want := range files {
			got, err := os.ReadFile(path)
			if err != nil {
				fatal(fmt.Errorf("leer %s: %w", path, err))
			}
			if string(got) != want {
				fatal(fmt.Errorf("%s no coincide con el catálogo vivo; regenera con: go run scripts/generar-catalogo-herramientas.go", path))
			}
		}
	} else {
		for path, content := range files {
			if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
				fatal(err)
			}
			fmt.Printf("escrito %s (%d bytes)\n", rel(root, path), len(content))
		}
	}
	if err := verify(root, entries, master, counts, es, en); err != nil {
		fatal(err)
	}
	printSummary(entries, master, counts)
	if *check {
		fmt.Println("check OK: docs idénticas al catálogo vivo, conteos y enlaces relativos verificados")
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "ERROR:", err)
	os.Exit(1)
}

func rel(root, path string) string {
	r, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return r
}

func findRoot(flagRoot string) (string, error) {
	if flagRoot != "" {
		return filepath.Abs(flagRoot)
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			if _, err := os.Stat(filepath.Join(dir, "internal", "tools")); err == nil {
				return dir, nil
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no se encontró la raíz del repo (go.mod + internal/tools) desde el directorio actual")
		}
		dir = parent
	}
}

// loadCatalog lee el catálogo vivo y clasifica cada entrada en su
// grupo documental usando los subcatálogos reales, sin listas
// copiadas a mano: lo que no está en ningún subcatálogo ni es
// especial es núcleo.
func loadCatalog() ([]entry, []tools.MasterToolSpec, tools.Counts) {
	cat := tools.Catalog()
	specs := make(map[string]tools.Spec, len(cat))
	for _, s := range tools.Registry() {
		specs[s.Name] = s
	}
	groupOf := make(map[string]string)
	familyOf := make(map[string]string)
	for _, u := range tools.UniversalCatalog() {
		groupOf[u.Name] = "universal"
	}
	for _, u := range tools.AdvancedCatalog() {
		groupOf[u.Name] = "avanzada"
	}
	for _, t := range tools.AuxiliaryLocalCatalog() {
		groupOf[t.Name] = "auxiliares"
	}
	for _, s := range tools.Expansion60Specs() {
		groupOf[s.Name] = "expansion60"
		familyOf[s.Name] = s.Family
	}
	for _, t := range tools.Oleadas234Catalog() {
		groupOf[t.Name] = "oleadas"
	}
	for _, name := range []string{"chase-negocios", "chase-trading-analitico-paper", "ciencia-datos"} {
		groupOf[name] = "especiales"
	}
	groupOf["catalogo-maestro-120"] = "despachador"

	entries := make([]entry, 0, len(cat))
	for _, t := range cat {
		g := groupOf[t.Name]
		if g == "" {
			g = "nucleo"
		}
		entries = append(entries, entry{tool: t, spec: specs[t.Name], group: g, family: familyOf[t.Name]})
	}
	return entries, tools.MasterCatalog120(), tools.ToolCounts()
}

func aliasesOf(t tools.Tool) []string {
	var out []string
	for _, a := range t.Aliases {
		if a != t.Name {
			out = append(out, a)
		}
	}
	return out
}

func anchorID(prefix, name string) string {
	var b strings.Builder
	b.WriteString(prefix)
	b.WriteByte('-')
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return b.String()
}

// fence devuelve un cerco de código más largo que cualquier racha
// de acentos graves dentro del ejemplo.
func fence(s string) string {
	longest, run := 0, 0
	for _, r := range s {
		if r == '`' {
			run++
			if run > longest {
				longest = run
			}
		} else {
			run = 0
		}
	}
	n := longest + 1
	if n < 3 {
		n = 3
	}
	return strings.Repeat("`", n)
}

func esc(s string) string { return strings.ReplaceAll(s, "|", "\\|") }

type lang struct{ en bool }

func (l lang) t(es, en string) string {
	if l.en {
		return en
	}
	return es
}

func (l lang) groupTitle(g string) string {
	if l.en {
		return groupTitleEN[g]
	}
	return groupTitleES[g]
}

func (l lang) family(f string) string {
	if l.en {
		if tr, ok := familyEN[f]; ok {
			return tr
		}
	}
	return f
}

// invocation explica cómo se pide cada grupo, según el despacho
// real en internal/tools (Try y sus subdespachadores).
func (l lang) invocation(e entry) string {
	switch e.group {
	case "nucleo", "universal", "especiales":
		return l.t(
			"En palabras ordinarias, como en los ejemplos: el router local la reclama solo si la intención es clara y los datos están completos; una mención conversacional («qué opinas de…») no la secuestra y pasa al modelo.",
			"In ordinary words, as in the examples: the local router claims it only when the intent is clear and the data is complete; a conversational mention (\"what do you think about…\") does not hijack it and goes to the model.")
	case "avanzada":
		return l.t(
			"Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal. Escribe «suite avanzada» para listar la suite viva.",
			"Only by explicit name \"name: data\", so normal conversation is never hijacked. Type «suite avanzada» to list the live suite.")
	case "auxiliares":
		return l.t(
			"Por nombre explícito al inicio del mensaje, seguido de «:» y los datos, como en el ejemplo.",
			"By explicit name at the start of the message, followed by \":\" and the data, as in the example.")
	case "expansion60":
		return l.t(
			"Por nombre o alias explícito «nombre: datos», para no secuestrar conversación normal. Escribe «catalogo ampliado» para listar las 60 vivas.",
			"By explicit name or alias \"name: data\", so normal conversation is never hijacked. Type «catalogo ampliado» to list the live 60.")
	case "oleadas":
		base := l.t(
			"Por prefijo explícito de familia al inicio del mensaje (ver ejemplo); la palabra suelta en conversación nunca secuestra. Las subcapacidades de la descripción también se piden en palabras ordinarias y pueden ejecutarse como herramienta del modelo con adjuntos o datos pegados.",
			"By explicit family prefix at the start of the message (see example); the bare word in conversation never hijacks. The sub-capabilities in the description can also be asked for in ordinary words and may run as a model tool with attachments or pasted data.")
		switch e.tool.Name {
		case "oleada-documentos", "oleada-media", "oleada-ml", "oleada-optimizacion", "oleada-nuevas":
			base += l.t(
				" Honesto: el prefijo directo de esta familia hoy responde con la guía para pedirla en palabras ordinarias, no ejecuta por sí solo cada subcapacidad.",
				" Honest note: this family's direct prefix currently replies with guidance to ask in ordinary words; it does not by itself execute every sub-capability.")
		default:
			base += l.t(
				" El prefijo directo ejecuta los subcasos ya implementados tras él; lo demás se pide en palabras ordinarias.",
				" The direct prefix executes the sub-cases already implemented behind it; the rest is asked for in ordinary words.")
		}
		return base
	case "despachador":
		return l.t(
			"Escribe «catalogo-120» para la lista viva completa; cada herramienta del maestro se invoca por su nombre explícito «nombre: datos» (ver la sección del catálogo maestro más abajo).",
			"Type «catalogo-120» for the complete live list; each master tool is invoked by its explicit name \"name: data\" (see the master catalog section below).")
	}
	return ""
}

// defaultPreconditions son las precondiciones genéricas del
// registro único; no se repiten por herramienta porque ya van en
// los límites globales y en la línea de límites de cada ficha.
var defaultPreconditions = map[string]bool{
	"slots completos: si falta un dato se pide solo ese":                      true,
	"entrada de chat (≤8000 caracteres); documentos grandes van a su paquete": true,
	"sin red: corre offline a 0 tokens":                                       true,
}

const defaultSpecMarker = "sin ficha explícita: defaults conservadores (riesgo medio, no idempotente) hasta declarar slots/riesgo propios"

func render(entries []entry, master []tools.MasterToolSpec, counts tools.Counts, en bool) string {
	l := lang{en: en}
	var b strings.Builder

	byGroup := make(map[string][]entry)
	for _, e := range entries {
		byGroup[e.group] = append(byGroup[e.group], e)
	}
	masterNames := make(map[string]bool, len(master))
	for _, m := range master {
		masterNames[m.Name] = true
	}
	catalogNames := make(map[string]bool, len(entries))
	networkDeclared := 0
	for _, e := range entries {
		catalogNames[e.tool.Name] = true
		if e.spec.NeedsNetwork {
			networkDeclared++
		}
	}

	// Encabezado.
	b.WriteString(l.t("# Catálogo completo de herramientas locales de Chase\n\n",
		"# Complete catalog of Chase local tools\n\n"))
	b.WriteString("[Español](herramientas-catalogo.md) · [English](herramientas-catalogo.en.md)\n\n")
	b.WriteString(l.t("Autor: Lucas Mateo Tabares Franco · Licencia MIT\n\n",
		"Author: Lucas Mateo Tabares Franco · MIT License\n\n"))
	b.WriteString(l.t(
		"Documento generado desde el catálogo vivo del binario (`internal/tools`: `Catalog()`, `MasterCatalog120()`, `Registry()` y `ToolCounts()`); no se edita a mano. Para regenerarlo tras tocar el catálogo:\n\n```sh\ngo run scripts/generar-catalogo-herramientas.go\ngo run scripts/generar-catalogo-herramientas.go -check\n```\n\nEl diseño de las herramientas locales (librería embebida en Go, router tool-first, citas y seguridad) vive en [herramientas-locales.md](herramientas-locales.md); esta página es el inventario herramienta por herramienta.\n\n",
		"Document generated from the binary's live catalog (`internal/tools`: `Catalog()`, `MasterCatalog120()`, `Registry()` and `ToolCounts()`); do not edit by hand. To regenerate it after touching the catalog:\n\n```sh\ngo run scripts/generar-catalogo-herramientas.go\ngo run scripts/generar-catalogo-herramientas.go -check\n```\n\nThe local-tools design (embedded Go library, tool-first router, citations and security) lives in [herramientas-locales.en.md](herramientas-locales.en.md); this page is the tool-by-tool inventory.\n\n"))
	if en {
		b.WriteString("**Translation scope, honestly declared:** headings, structure, invocation guidance, limits and field labels on this page are translated into English, as are group and family names. Each tool's description, aliases, examples, input slots and preconditions are reproduced verbatim in Spanish from the live catalog, because that is the text the binary itself declares and the invocation examples must match what the router actually claims; they are labeled \"(Spanish, verbatim from the catalog)\" wherever they appear. Tool names are identifiers and never change.\n\n")
	}

	// Conteos honestos.
	b.WriteString(l.t("## Conteos, desde el catálogo vivo\n\n", "## Counts, from the live catalog\n\n"))
	fmt.Fprintf(&b, l.t(
		"- **%d herramientas nombradas invocables** en total.\n- **%d entradas** en `Catalog()` (una de ellas, `catalogo-maestro-120`, es el despachador del maestro).\n- **%d herramientas** en el catálogo maestro `MasterCatalog120()`, despachadas por nombre explícito.\n- **%d solapes**: nombres del maestro que ya existen como entrada de `Catalog()` (se cuentan una sola vez en el total: %d − 1 + %d − %d = %d).\n- **%d de %d entradas** declaran red en el registro único; el resto corre offline.\n\n",
		"- **%d callable named tools** in total.\n- **%d entries** in `Catalog()` (one of them, `catalogo-maestro-120`, is the master dispatcher).\n- **%d tools** in the master catalog `MasterCatalog120()`, dispatched by explicit name.\n- **%d overlaps**: master names that already exist as a `Catalog()` entry (counted once in the total: %d − 1 + %d − %d = %d).\n- **%d of %d entries** declare network use in the single registry; the rest run offline.\n\n"),
		counts.Named, counts.Entries, counts.Master, counts.Overlaps,
		counts.Entries, counts.Master, counts.Overlaps, counts.Named,
		networkDeclared, counts.Entries)

	// Cómo se pide y límites globales.
	b.WriteString(l.t("## Cómo se pide una herramienta, en palabras ordinarias\n\n",
		"## How to ask for a tool, in ordinary words\n\n"))
	b.WriteString(l.t(
		"No hay comandos que aprender para lo frecuente: se escribe la petición como se la dirías a una persona («cuánto es (15+5)*3», «convierte 5 km a millas», «días entre 2026-01-01 y 2026-02-01») y el router determinista la resuelve en el binario antes de llamar a cualquier modelo. Las familias de despacho explícito se piden con su nombre y dos puntos («nombre: datos»), tal como muestran sus ejemplos, para que una conversación normal nunca quede secuestrada por un nombre suelto. Listas vivas dentro del chat: «catalogo-120» (maestro), «catalogo ampliado» (ampliación de 60) y «suite avanzada».\n\n",
		"There are no commands to learn for the frequent cases: write the request as you would say it to a person (\"how much is (15+5)*3\", «convierte 5 km a millas», «días entre 2026-01-01 y 2026-02-01\") and the deterministic router resolves it in the binary before calling any model. Explicit-dispatch families are asked for with their name and a colon (\"name: data\"), exactly as their examples show, so normal conversation is never hijacked by a bare name. Live lists inside the chat: «catalogo-120» (master), «catalogo ampliado» (60-tool expansion) and «suite avanzada».\n\n"))
	b.WriteString(l.t("## Límites que aplican a todo el catálogo\n\n", "## Limits that apply to the whole catalog\n\n"))
	b.WriteString(l.t(
		"- **0 tokens**: cada entrada declara `CostTokens = 0` y cada herramienta del maestro `ZeroCost = true`; si el router la resuelve, no se llama a ningún modelo.\n"+
			"- **Sin red salvo declaración**: solo las entradas que el registro único marca con red la usan (ver conteos y la línea de límites de cada ficha); el resto corre offline, sin shell y sin scripts externos.\n"+
			"- **Entrada máxima de 8.000 runas** por mensaje: un mensaje más largo no lo reclama el router local (no se trunca en silencio; sigue su ruta normal hacia el modelo o el paquete de documentos que corresponda).\n"+
			"- **Intención clara o nada**: si faltan datos, la herramienta no inventa; se pide el dato que falta o el mensaje pasa al modelo. Una mención conversacional («qué opinas de…») nunca secuestra una herramienta.\n"+
			"- **Salida**: respuesta de texto en el chat con el resultado o el error declarado en lenguaje llano; el catálogo no declara un esquema de salida tipado por herramienta, así que esta página no inventa uno. Casi todo es determinista; las excepciones declaradas son los generadores aleatorios seguros (`uuid`, `contrasena` y los tokens de `cripto-codec`, con `crypto/rand`).\n"+
			"- **Archivos**: las herramientas que leen archivos solo lo hacen dentro de la raíz autorizada (ruta limpia y enlaces resueltos dentro de la raíz); sin raíz autorizada, deniegan.\n"+
			"- **Riesgo e idempotencia**: salen del registro único. Donde una herramienta no tiene ficha explícita, el registro aplica defaults conservadores (riesgo medio, no idempotente) y esta página lo dice en su ficha en vez de presumirla inocua.\n\n",
		"- **0 tokens**: every entry declares `CostTokens = 0` and every master tool `ZeroCost = true`; when the router resolves it, no model is called.\n"+
			"- **No network unless declared**: only entries the single registry marks as networked use the network (see the counts and each card's limits line); the rest run offline, with no shell and no external scripts.\n"+
			"- **Maximum input of 8,000 runes** per message: a longer message is not claimed by the local router (it is not silently truncated; it follows its normal route to the model or the matching document package).\n"+
			"- **Clear intent or nothing**: if data is missing, the tool does not invent it; the missing datum is asked for or the message goes to the model. A conversational mention (\"what do you think about…\") never hijacks a tool.\n"+
			"- **Output**: a text reply in the chat with the result or the error declared in plain language; the catalog declares no typed output schema per tool, so this page does not invent one. Almost everything is deterministic; the declared exceptions are the secure random generators (`uuid`, `contrasena` and the tokens in `cripto-codec`, via `crypto/rand`).\n"+
			"- **Files**: tools that read files only do so inside the authorized root (cleaned path, symlinks resolved inside the root); with no authorized root, they deny.\n"+
			"- **Risk and idempotency**: taken from the single registry. Where a tool has no explicit card, the registry applies conservative defaults (medium risk, not idempotent) and this page says so on its card instead of presuming it harmless.\n\n"))

	// Índice de entradas de Catalog().
	b.WriteString(l.t("## Índice de entradas del catálogo\n\n", "## Index of catalog entries\n\n"))
	for _, g := range groupOrder {
		group := byGroup[g]
		if len(group) == 0 {
			continue
		}
		fmt.Fprintf(&b, "### %s (%d)\n\n", l.groupTitle(g), len(group))
		b.WriteString(l.t("| Herramienta | Alias | Red |\n|---|---|---|\n",
			"| Tool | Aliases | Network |\n|---|---|---|\n"))
		for _, e := range group {
			aliases := aliasesOf(e.tool)
			aliasText := "—"
			if len(aliases) > 0 {
				aliasText = esc(strings.Join(aliases, ", "))
			}
			red := l.t("no", "no")
			if e.spec.NeedsNetwork {
				red = l.t("**sí, declarada**", "**yes, declared**")
			}
			fmt.Fprintf(&b, "| [`%s`](#%s) | %s | %s |\n", e.tool.Name, anchorID("herramienta", e.tool.Name), aliasText, red)
		}
		b.WriteString("\n")
	}

	// Índice del maestro por familia.
	b.WriteString(l.t("## Índice del catálogo maestro de 120\n\n", "## Index of the 120-tool master catalog\n\n"))
	b.WriteString(l.t(
		"Despacho solo por nombre explícito «nombre: datos». El resumen que declara cada ficha del maestro es mecánico (el nombre con espacios), así que la semántica real de cada herramienta se lee de su nombre y su ejemplo vivo, reproducidos tal cual en su ficha.\n\n",
		"Dispatch only by explicit name \"name: data\". The summary each master card declares is mechanical (the name with spaces), so each tool's real semantics are read from its name and its live example, reproduced verbatim on its card.\n\n"))
	families := []string{}
	byFamily := make(map[string][]tools.MasterToolSpec)
	for _, m := range master {
		if _, ok := byFamily[m.Family]; !ok {
			families = append(families, m.Family)
		}
		byFamily[m.Family] = append(byFamily[m.Family], m)
	}
	for _, fam := range families {
		fmt.Fprintf(&b, "### %s (%d)\n\n", l.family(fam), len(byFamily[fam]))
		for _, m := range byFamily[fam] {
			fmt.Fprintf(&b, "- [`%s`](#%s)\n", m.Name, anchorID("maestro", m.Name))
		}
		b.WriteString("\n")
	}

	// Fichas de Catalog().
	b.WriteString(l.t("## Fichas: entradas del catálogo\n\n", "## Cards: catalog entries\n\n"))
	for _, g := range groupOrder {
		group := byGroup[g]
		if len(group) == 0 {
			continue
		}
		fmt.Fprintf(&b, "### %s\n\n", l.groupTitle(g))
		lastFamily := ""
		for _, e := range group {
			if e.family != "" && e.family != lastFamily {
				fmt.Fprintf(&b, "#### %s\n\n", l.family(e.family))
				lastFamily = e.family
			}
			renderEntry(&b, l, e, masterNames[e.tool.Name])
		}
	}

	// Fichas del maestro.
	b.WriteString(l.t("## Fichas: catálogo maestro de 120\n\n", "## Cards: 120-tool master catalog\n\n"))
	for _, fam := range families {
		fmt.Fprintf(&b, "### %s\n\n", l.family(fam))
		for _, m := range byFamily[fam] {
			renderMaster(&b, l, m, catalogNames[m.Name])
		}
	}
	return b.String()
}

func renderEntry(b *strings.Builder, l lang, e entry, alsoMaster bool) {
	t := e.tool
	fmt.Fprintf(b, "<a id=\"%s\"></a>\n\n#### `%s`\n\n", anchorID("herramienta", t.Name), t.Name)
	aliases := aliasesOf(t)
	if len(aliases) > 0 {
		fmt.Fprintf(b, "- **%s:** %s\n", l.t("Alias", "Aliases"), strings.Join(aliases, ", "))
	} else {
		fmt.Fprintf(b, "- **%s:** %s\n", l.t("Alias", "Aliases"),
			l.t("ninguno declarado; se pide por su nombre", "none declared; ask for it by name"))
	}
	if e.family != "" {
		fmt.Fprintf(b, "- **%s:** %s\n", l.t("Familia", "Family"), l.family(e.family))
	}
	descLabel := l.t("Qué hace", "What it does (Spanish, verbatim from the catalog)")
	fmt.Fprintf(b, "- **%s:** %s\n", descLabel, t.Description)
	fmt.Fprintf(b, "- **%s:** %s\n", l.t("Cómo se invoca", "How to invoke it"), l.invocation(e))
	if len(t.Examples) > 0 {
		fmt.Fprintf(b, "- **%s:**\n\n", l.t("Pídela así (ejemplos vivos del catálogo)",
			"Ask for it like this (live examples from the catalog, in Spanish as the router claims them)"))
		for _, ex := range t.Examples {
			f := fence(ex)
			fmt.Fprintf(b, "  %s\n  %s\n  %s\n\n", f, strings.ReplaceAll(ex, "\n", "\n  "), f)
		}
	}
	// Entradas: slots del registro único.
	slotLabel := l.t("Entradas (slots declarados)", "Inputs (declared slots, Spanish verbatim)")
	if len(e.spec.Slots) > 0 {
		parts := make([]string, 0, len(e.spec.Slots))
		for _, s := range e.spec.Slots {
			req := l.t("opcional", "optional")
			if s.Required {
				req = l.t("requerido", "required")
			}
			parts = append(parts, fmt.Sprintf("`%s` (%s, %s): %s", s.Name, s.Kind, req, s.Description))
		}
		fmt.Fprintf(b, "- **%s:** %s\n", slotLabel, strings.Join(parts, "; "))
	}
	fmt.Fprintf(b, "- **%s:** %s\n", l.t("Salida", "Output"), l.t(
		"respuesta de texto en el chat con el resultado descrito arriba, o el error declarado en lenguaje llano si los datos no cuadran; sin esquema tipado declarado en el catálogo.",
		"a text reply in the chat with the result described above, or the error declared in plain language if the data does not add up; no typed schema is declared in the catalog."))
	// Precondiciones declaradas no genéricas.
	var pre []string
	hasDefault := false
	for _, p := range e.spec.Preconditions {
		if p == defaultSpecMarker {
			hasDefault = true
			continue
		}
		if defaultPreconditions[p] {
			continue
		}
		pre = append(pre, p)
	}
	if len(pre) > 0 {
		fmt.Fprintf(b, "- **%s:** %s\n", l.t("Precondiciones declaradas", "Declared preconditions (Spanish verbatim)"),
			strings.Join(pre, "; "))
	}
	if len(e.spec.Equivalents) > 0 {
		fmt.Fprintf(b, "- **%s:** %s\n", l.t("Equivalencias que aplica", "Equivalences it applies (Spanish verbatim)"),
			strings.Join(e.spec.Equivalents, "; "))
	}
	// Límites.
	red := l.t("sin red (offline)", "no network (offline)")
	if e.spec.NeedsNetwork {
		red = l.t("**con red declarada** en el registro único", "**network declared** in the single registry")
	}
	idem := l.t("no idempotente declarada", "not declared idempotent")
	if e.spec.Idempotent {
		idem = l.t("idempotente", "idempotent")
	}
	risk := string(e.spec.Risk)
	if l.en {
		risk = map[string]string{"bajo": "low", "medio": "medium", "alto": "high", "consecuente": "consequential"}[risk]
		if risk == "" {
			risk = string(e.spec.Risk)
		}
	}
	limits := fmt.Sprintf("%d tokens · %s · %s · %s %s · %s",
		e.spec.CostTokens, red,
		l.t("entrada ≤8.000 runas", "input ≤8,000 runes"),
		l.t("riesgo", "risk"), risk, idem)
	if hasDefault {
		limits += l.t(" (defaults conservadores: sin ficha explícita de slots/riesgo)",
			" (conservative defaults: no explicit slot/risk card)")
	}
	fmt.Fprintf(b, "- **%s:** %s\n", l.t("Límites", "Limits"), limits)
	if alsoMaster {
		fmt.Fprintf(b, "- **%s:** [%s](#%s)\n", l.t("También en el maestro", "Also in the master catalog"),
			l.t("ver su ficha del catálogo maestro", "see its master-catalog card"), anchorID("maestro", t.Name))
	}
	b.WriteString("\n")
}

func renderMaster(b *strings.Builder, l lang, m tools.MasterToolSpec, alsoCatalog bool) {
	fmt.Fprintf(b, "<a id=\"%s\"></a>\n\n#### `%s`\n\n", anchorID("maestro", m.Name), m.Name)
	fmt.Fprintf(b, "- **%s:** %s · #%d\n", l.t("Familia", "Family"), l.family(m.Family), m.ID)
	fmt.Fprintf(b, "- **%s:** %s\n", l.t("Alias", "Aliases"),
		l.t("ninguno declarado; despacho solo por este nombre explícito", "none declared; dispatch only by this explicit name"))
	fmt.Fprintf(b, "- **%s:** %s %s\n", l.t("Qué hace", "What it does"),
		m.Summary, l.t(
			"(resumen mecánico declarado en el catálogo: el nombre con espacios; la semántica real se lee del nombre y del ejemplo).",
			"(mechanical summary declared in the catalog: the name with spaces; the real semantics are read from the name and the example)."))
	fmt.Fprintf(b, "- **%s:** %s\n", l.t("Cómo se invoca", "How to invoke it"), l.t(
		"Solo por nombre explícito «nombre: datos», para no secuestrar conversación normal; «catalogo-120» lista el maestro vivo.",
		"Only by explicit name \"name: data\", so normal conversation is never hijacked; «catalogo-120» lists the live master catalog."))
	if m.Example != "" {
		fmt.Fprintf(b, "- **%s:**\n\n", l.t("Pídela así (ejemplo vivo del catálogo)",
			"Ask for it like this (live example from the catalog, in Spanish as the router claims it)"))
		f := fence(m.Example)
		fmt.Fprintf(b, "  %s\n  %s\n  %s\n\n", f, strings.ReplaceAll(m.Example, "\n", "\n  "), f)
	}
	fmt.Fprintf(b, "- **%s:** %s\n", l.t("Entradas", "Inputs"), l.t(
		"los datos tras «nombre:», en el formato que muestra el ejemplo; la ficha del maestro no declara slots tipados, así que no se inventan aquí.",
		"the data after \"name:\", in the format the example shows; the master card declares no typed slots, so none are invented here."))
	fmt.Fprintf(b, "- **%s:** %s\n", l.t("Salida", "Output"), l.t(
		"respuesta de texto en el chat con el resultado, o el error declarado si los datos no cuadran; sin esquema tipado declarado en el catálogo.",
		"a text reply in the chat with the result, or the declared error if the data does not add up; no typed schema is declared in the catalog."))
	fmt.Fprintf(b, "- **%s:** %s\n", l.t("Límites", "Limits"), l.t(
		"0 tokens (`ZeroCost`) · sin red ni shell declarados · entrada ≤8.000 runas por mensaje.",
		"0 tokens (`ZeroCost`) · no network or shell declared · input ≤8,000 runes per message."))
	if alsoCatalog {
		fmt.Fprintf(b, "- **%s:** [%s](#%s)\n", l.t("También en el catálogo", "Also in the catalog"),
			l.t("ver su ficha de entrada del catálogo", "see its catalog-entry card"), anchorID("herramienta", m.Name))
	}
	b.WriteString("\n")
}

var linkRe = regexp.MustCompile(`\]\(([^)\s]+)\)`)

// verify comprueba conteos contra el catálogo vivo y enlaces
// relativos de las docs generadas y de herramientas-locales.
func verify(root string, entries []entry, master []tools.MasterToolSpec, counts tools.Counts, es, en string) error {
	if counts.Entries != len(entries) || counts.Master != len(master) {
		return fmt.Errorf("conteos no cuadran: ToolCounts=%+v, entradas=%d, maestro=%d", counts, len(entries), len(master))
	}
	if want := counts.Entries - 1 + counts.Master - counts.Overlaps; counts.Named != want {
		return fmt.Errorf("total nombrado no cuadra: %d != %d", counts.Named, want)
	}
	seen := make(map[string]bool)
	for _, e := range entries {
		if seen[e.tool.Name] {
			return fmt.Errorf("nombre duplicado en Catalog(): %s", e.tool.Name)
		}
		seen[e.tool.Name] = true
		if len(e.tool.Examples) == 0 {
			return fmt.Errorf("%s sin ejemplos en el catálogo", e.tool.Name)
		}
	}
	seenMaster := make(map[string]bool)
	for _, m := range master {
		if seenMaster[m.Name] {
			return fmt.Errorf("nombre duplicado en MasterCatalog120(): %s", m.Name)
		}
		seenMaster[m.Name] = true
		if m.Example == "" {
			return fmt.Errorf("%s sin ejemplo en el maestro", m.Name)
		}
	}
	for _, doc := range []struct{ name, content string }{
		{"herramientas-catalogo.md", es}, {"herramientas-catalogo.en.md", en},
	} {
		if got := strings.Count(doc.content, `<a id="herramienta-`); got != len(entries) {
			return fmt.Errorf("%s: %d fichas de catálogo, esperadas %d", doc.name, got, len(entries))
		}
		if got := strings.Count(doc.content, `<a id="maestro-`); got != len(master) {
			return fmt.Errorf("%s: %d fichas del maestro, esperadas %d", doc.name, got, len(master))
		}
		if err := verifyLinks(root, filepath.Join(root, "docs", doc.name), doc.content); err != nil {
			return err
		}
	}
	for _, name := range []string{"herramientas-locales.md", "herramientas-locales.en.md"} {
		path := filepath.Join(root, "docs", name)
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := verifyLinks(root, path, string(content)); err != nil {
			return err
		}
	}
	return nil
}

// stripFenced quita los bloques de código cercados: los ejemplos
// vivos pueden contener enlaces de mentira («[local](docs/guia.md)»)
// que son datos de la herramienta, no enlaces de esta página.
func stripFenced(content string) string {
	var out []string
	fenceLen := 0
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			n := 0
			for n < len(trimmed) && trimmed[n] == '`' {
				n++
			}
			if fenceLen == 0 {
				fenceLen = n
			} else if n >= fenceLen {
				fenceLen = 0
			}
			continue
		}
		if fenceLen == 0 {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

func verifyLinks(root, docPath, content string) error {
	for _, m := range linkRe.FindAllStringSubmatch(stripFenced(content), -1) {
		target := m[1]
		if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") ||
			strings.HasPrefix(target, "mailto:") {
			continue
		}
		file, anchor, _ := strings.Cut(target, "#")
		if file == "" {
			// Ancla interna: las del índice deben existir como id.
			if strings.HasPrefix(anchor, "herramienta-") || strings.HasPrefix(anchor, "maestro-") {
				if !strings.Contains(content, `<a id="`+anchor+`">`) {
					return fmt.Errorf("%s: ancla #%s sin destino", rel(root, docPath), anchor)
				}
			}
			continue
		}
		resolved := filepath.Join(filepath.Dir(docPath), filepath.FromSlash(file))
		if _, err := os.Stat(resolved); err != nil {
			return fmt.Errorf("%s: enlace relativo roto -> %s", rel(root, docPath), target)
		}
	}
	return nil
}

func printSummary(entries []entry, master []tools.MasterToolSpec, counts tools.Counts) {
	byGroup := make(map[string]int)
	aliases, examples, network := 0, 0, 0
	for _, e := range entries {
		byGroup[e.group]++
		aliases += len(aliasesOf(e.tool))
		examples += len(e.tool.Examples)
		if e.spec.NeedsNetwork {
			network++
		}
	}
	groups := make([]string, 0, len(byGroup))
	for _, g := range groupOrder {
		if byGroup[g] > 0 {
			groups = append(groups, fmt.Sprintf("%s=%d", g, byGroup[g]))
		}
	}
	fmt.Printf("catálogo vivo: %d entradas Catalog(), %d maestro, %d solapes, %d nombradas invocables\n",
		counts.Entries, counts.Master, counts.Overlaps, counts.Named)
	fmt.Printf("grupos: %s\n", strings.Join(groups, " "))
	fmt.Printf("alias declarados (sin contar el propio nombre): %d · ejemplos vivos: %d · entradas con red declarada: %d\n",
		aliases, examples, network)
}
