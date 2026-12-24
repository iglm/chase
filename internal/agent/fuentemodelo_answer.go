package agent

// Fuentes de modelo y capa agéntica en el chat (Lucas,
// 2026-12-23, M-386): el usuario escoge la fuente —Hugging
// Face, Ollama, llama.cpp, API pegando su clave o automático
// según su equipo— también en palabras normales, y un modelo
// sin tool-calling igual trabaja porque Chase ejecuta en Go lo
// que el modelo solo propone en texto, con lista blanca,
// aprobación y verificación.

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/iglm/chase/internal/agentico"
	"github.com/iglm/chase/internal/envfile"
	"github.com/iglm/chase/internal/fuentemodelo"
	"github.com/iglm/chase/internal/localmodel"
	"github.com/iglm/chase/internal/model"
)

var (
	fuentesModeloRe  = regexp.MustCompile(`^(fuentes de modelo|fuente de modelo|de donde sale (el|mi) modelo|opciones de modelo|que fuentes hay|/fuentes|/modelo fuentes)$`)
	automaticoRe     = regexp.MustCompile(`^(modelo automatico|fuente automatica|escoge tu el modelo|decide tu el modelo|que modelo me recomiendas segun mi equipo|/modelo automatico)$`)
	runtimeRe        = regexp.MustCompile(`^(runtime local|motores locales|que motor (local )?(tengo|hay)|ollama o llama|/runtime)$`)
	capaAgenticaRe   = regexp.MustCompile(`^(capa agentica|modelo sin herramientas|modelo sin tool|como trabajas con un modelo (local|pelado|sin herramientas)|/agentico)$`)
	huggingFaceRe    = regexp.MustCompile(`(?i)(?:hugging ?face|hf)\s+([A-Za-z0-9][A-Za-z0-9._-]*/[A-Za-z0-9][A-Za-z0-9._-]*)(?:\s+(\S+\.gguf))?`)
	usaOllamaRe      = regexp.MustCompile(`^(usa|usar|pon|conecta|conectate a|quiero usar) ollama$`)
	planAgenticoPref = "plan agentico:"
)

// fuenteModeloAnswer atiende las frases de fuente/modelo
// automático/runtime/capa agéntica. Devuelve false si no es
// de este carril, para no secuestrar conversación normal.
func (a *Agent) fuenteModeloAnswer(trim, low string) (Reply, bool) {
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "tool"}, true }
	limpio := strings.Trim(low, "¿?¡!., ")

	if strings.HasPrefix(limpio, planAgenticoPref) {
		propuesta := strings.TrimSpace(trim[len(planAgenticoPref):])
		return det(a.ejecutarPropuestaAgentica(propuesta))
	}
	if fuentesModeloRe.MatchString(limpio) {
		return det("🐶 " + fuentemodelo.TextoFuentes())
	}
	if automaticoRe.MatchString(limpio) {
		return det(a.textoAutomatico())
	}
	if runtimeRe.MatchString(limpio) {
		ctx, cancel := context.WithTimeout(a.ctxTurno(), 3*time.Second)
		defer cancel()
		return det("🐶 " + fuentemodelo.TextoRuntimes(fuentemodelo.DetectarRuntimes(ctx)))
	}
	if capaAgenticaRe.MatchString(limpio) {
		return det("🐶 " + agentico.Descripcion() + " Si quieres probarla ya, pégame «plan agentico: {\"pasos\":[{\"herramienta\":\"calcular\",\"args\":{\"expresion\":\"2 cargas a kilos\"}}]}» y Chase ejecuta en Go lo que ese texto propone, con la verificación al final.")
	}
	if usaOllamaRe.MatchString(limpio) {
		return det(a.usarMotorLocal("ollama"))
	}
	// M2 (auditoría Gemini 2026-12-23): la regex corre sobre el
	// texto original (trim), no sobre minúsculas (low), para no
	// perder las mayúsculas del repo ni del archivo .gguf; el
	// (?i) mantiene insensible la palabra clave.
	if m := huggingFaceRe.FindStringSubmatch(trim); m != nil &&
		(strings.Contains(low, "descarga") || strings.Contains(low, "baja") ||
			strings.Contains(low, "usa") || strings.Contains(low, "modelo") ||
			strings.Contains(low, "licencia") || strings.Contains(low, "que archivos")) {
		return det(a.textoHuggingFace(m[1], m[2]))
	}
	return Reply{}, false
}

func (a *Agent) apiConfigurada() bool {
	return a.Client != nil && a.Client.Available() &&
		!strings.Contains(a.Client.Snapshot().BaseURL, "127.0.0.1")
}

// textoAutomatico muestra la decisión automática con su
// explicación y deja la oferta lista para un «descárgalo»
// cuando la ruta es el modelo local probado.
func (a *Agent) textoAutomatico() string {
	h := localModelDetect()
	ctx, cancel := context.WithTimeout(a.ctxTurno(), 3*time.Second)
	defer cancel()
	corriendo := localmodel.Probe(ctx, nil)
	dec := fuentemodelo.PlanAutomatico(h, corriendo, a.apiConfigurada())
	s := "🐶 Modo automático de fuente de modelo. " + dec.Explicacion + "\nSiguiente paso: " + dec.Siguiente
	if dec.Fuente == "huggingface" {
		if m, ok := localmodel.Recommend(h); ok {
			a.pendingLocalModel = true
			a.saveLocalModelOffer(m.ID)
			s += "\nSi te sirve, dime «descárgalo» y lo dejo listo y probado aquí mismo; si prefieres otra fuente, dime «fuentes de modelo» y escoges tú."
		}
	}
	return s
}

// usarMotorLocal conecta un motor que ya corre (Ollama o
// llama.cpp) sin descargar nada; si no corre, guía verificada
// y ofrece la ruta Hugging Face, sin obligar a instalar.
func (a *Agent) usarMotorLocal(id string) string {
	ctx, cancel := context.WithTimeout(a.ctxTurno(), 3*time.Second)
	defer cancel()
	for _, e := range localmodel.Probe(ctx, nil) {
		if e.ID == id {
			path := envfile.LoadedPath()
			for _, line := range append(e.EnvLines(), "CHASE_MODEL_SOURCE="+id) {
				k, v, _ := strings.Cut(line, "=")
				_ = os.Setenv(k, v)
				_ = envfile.Set(path, k, v)
			}
			if a.Client == nil {
				a.Client = model.FromEnv()
				a.refrescarEleccionModeloForzada()
			}
			a.Client.ApplyLocalEngine(e.ID, e.BaseURL, e.DefaultModel)
			a.wireRouterInfo()
			return fmt.Sprintf("Listo 🐶: detecté %s corriendo en %s y ya trabajo con ese motor, sin descargar nada y sin internet. Si ese motor se cierra, dime «modelo automático» y te recomiendo la siguiente ruta según tu equipo.", e.Name, e.BaseURL)
		}
	}
	for _, r := range fuentemodelo.DetectarRuntimes(ctx) {
		if r.ID == id {
			return fmt.Sprintf("🐶 %s todavía no está corriendo en este equipo (%s). %s Mientras tanto, si quieres modelo local ya, dime «modelo automático» y te recomiendo el GGUF probado de Hugging Face para tu RAM con mi motor propio, sin instalar nada tú.", r.Nombre, r.Detalle, r.Guia)
		}
	}
	return "🐶 No reconozco ese motor local; dime «fuentes de modelo» y escoges entre automático, Hugging Face, Ollama, llama.cpp, API o determinista."
}

// textoHuggingFace consulta los metadatos y muestra licencia y
// archivos ANTES de descargar; la descarga misma exige la
// confirmación del dueño en el flujo de instalación.
func (a *Agent) textoHuggingFace(repo, archivo string) string {
	ctx, cancel := context.WithTimeout(a.ctxTurno(), 20*time.Second)
	defer cancel()
	m, err := fuentemodelo.ConsultarHF(ctx, nil, "", repo, archivo)
	if err != nil {
		return "🐶 " + err.Error()
	}
	var b strings.Builder
	b.WriteString("🐶 " + m.TextoLicencia() + "\n")
	if m.Escogido != nil {
		fmt.Fprintf(&b, "Para descargarlo con esa licencia a la vista, en terminal: chase modelo huggingface %s %s --descargar (te pide confirmar la licencia, verifica tamaño y huella si la fuente los declara y reanuda si se corta). En Chase Desktop está en Avanzado: proveedor y modelo, fuente Hugging Face.", repo, archivo)
		return b.String()
	}
	if len(m.Archivos) == 0 {
		b.WriteString("Ese repo no publica archivos GGUF, así que mi motor local no lo puede correr tal cual; busca la versión GGUF del mismo modelo (suele llevar «-GGUF» en el nombre) o escoge otra fuente con «fuentes de modelo».")
		return b.String()
	}
	b.WriteString("Archivos GGUF que publica ese repo, del más liviano al más pesado:\n")
	for i, ar := range m.Archivos {
		if i >= 12 {
			fmt.Fprintf(&b, "… y %d más.\n", len(m.Archivos)-12)
			break
		}
		fmt.Fprintf(&b, "• %s (%.0f MB%s)\n", ar.Nombre, float64(ar.Bytes)/1e6,
			map[bool]string{true: ", huella SHA-256 declarada", false: ""}[ar.SHA256 != ""])
	}
	b.WriteString("Escoge el que quepa en tu RAM y dime «descarga de Hugging Face " + repo + " <archivo.gguf>» para ver su licencia exacta antes de bajarlo, o usa el automático y te recomiendo el probado para tu equipo.")
	return b.String()
}

// ejecutarPropuestaAgentica corre un plan propuesto en texto
// (modelo sin tool-calling) sobre el catálogo cerrado real de
// Chase: lista blanca, aprobación para lo consecuente (sin
// confirmación en este mensaje, lo consecuente se frena),
// goroutines acotadas, reintento y verificación posterior.
func (a *Agent) ejecutarPropuestaAgentica(propuesta string) string {
	plan, err := agentico.ParsePropuesta(propuesta)
	if err != nil {
		return "🐶 " + err.Error() + ". El modelo propone texto y Chase solo ejecuta planes cerrados contra su lista blanca."
	}
	reg := agentico.NuevoRegistro()
	for nombre, argName := range toolArgSchema {
		nombre, argName := nombre, argName
		reg.Registrar(agentico.Herramienta{
			Nombre:       nombre,
			Consecuente:  herramientasEscritura[nombre],
			Reintentable: !herramientasEscritura[nombre],
			Ejecutar: func(ctx context.Context, args map[string]any) (string, error) {
				val, _ := args[argName].(string)
				if strings.TrimSpace(val) == "" {
					// Acepta también {"consulta":...} genérico.
					val, _ = args["consulta"].(string)
				}
				out, clase := a.execToolModo(toolCall{Tool: nombre,
					Args: map[string]any{argName: val}}, modoBuild, false)
				if clase != "" {
					return out, fmt.Errorf("%s", clase)
				}
				return out, nil
			},
		})
	}
	res := agentico.Ejecutar(a.ctxTurno(), plan, reg, nil, agentico.LimitesPorDefecto(), nil)
	return "🐶 " + agentico.TextoResultado(res)
}

// FuentesModeloEstado es el bloque que Chase Desktop y el
// asistente de ChaseOS leen para ofrecer la elección de
// fuente con la decisión automática ya calculada.
func (a *Agent) FuentesModeloEstado() map[string]any {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	estado := fuentemodelo.ResumenDoctor(ctx)
	estado["fuentes_detalle"] = fuentemodelo.Fuentes
	return estado
}

// ElegirFuenteModelo aplica la elección del asistente de
// escritorio. Hugging Face sin confirmación de licencia solo
// devuelve la licencia y los datos para confirmar: nunca
// descarga a escondidas.
func (a *Agent) ElegirFuenteModelo(fuente, repo, archivo string, confirmoLicencia bool) string {
	f, ok := fuentemodelo.FuentePorID(fuente)
	if !ok {
		return "Fuente no reconocida; escoge entre automático, Hugging Face, Ollama, llama.cpp, API o determinista."
	}
	switch f.ID {
	case "automatico":
		return a.textoAutomatico()
	case "ollama", "llamacpp":
		return a.usarMotorLocal(f.ID)
	case "api":
		return "Para pegar tu clave API corre «chase modelo api» (o «chase setup») en terminal: el asistente guiado guarda la clave sin mostrarla en registros. Tu configuración actual no se tocó."
	case "determinista":
		_ = os.Setenv("CHASE_MODEL_SOURCE", "determinista")
		_ = envfile.Set(envfile.LoadedPath(), "CHASE_MODEL_SOURCE", "determinista")
		return "Listo: fuente determinista declarada. Chase sigue con sus herramientas locales en Go a cero tokens, sin descargas ni clave; tu modelo configurado queda guardado por si vuelves a escogerlo."
	case "huggingface":
		if repo == "" {
			return a.textoAutomatico() + "\nSi quieres un repo concreto, escribe usuario/repo y el archivo GGUF en el asistente y te muestro su licencia antes de descargar."
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		m, err := fuentemodelo.ConsultarHF(ctx, nil, "", repo, archivo)
		if err != nil {
			return err.Error()
		}
		if archivo == "" || !confirmoLicencia {
			return m.TextoLicencia() + " Confirma la licencia en el asistente para descargar " +
				map[bool]string{true: m.Escogido.Nombre, false: "el archivo GGUF que escojas"}[m.Escogido != nil] +
				" con verificación de tamaño y huella cuando la fuente los declara."
		}
		go a.descargarHFEnSegundoPlano(m)
		return m.TextoLicencia() + " Descarga iniciada en segundo plano con reanudación y verificación; pregunta «cómo va la descarga» para ver el avance y te aviso al quedar probado."
	}
	return "Fuente no reconocida."
}

// descargarHFEnSegundoPlano baja el GGUF confirmado, arranca
// el motor propio para probarlo y deja la fuente persistida.
func (a *Agent) descargarHFEnSegundoPlano(m fuentemodelo.ModeloHF) {
	dir := localModelDir()
	writeDownloadState(dir, "descargando de Hugging Face "+m.Repo, 0, m.Escogido.Bytes, "")
	dst, err := fuentemodelo.DescargarHF(context.Background(), nil, m, dir, func(hecho, total int64) {
		writeDownloadState(dir, "descargando de Hugging Face "+m.Repo, hecho, total, "")
	})
	if err != nil {
		writeDownloadState(dir, "error", 0, m.Escogido.Bytes, err.Error())
		return
	}
	bin, err := localmodel.EnsureEngine(dir, nil)
	if err != nil {
		writeDownloadState(dir, "error", 0, 0, err.Error())
		return
	}
	eng, err := localmodel.StartEngine(bin, dst)
	if err != nil {
		writeDownloadState(dir, "error", 0, 0, err.Error())
		return
	}
	if a.localEngineStop != nil {
		a.localEngineStop()
	}
	a.localEngineStop = eng.Stop
	path := envfile.LoadedPath()
	id := m.Repo + "/" + m.Escogido.Nombre
	for _, line := range append(fuentemodelo.EnvLinesHF(m, dst), "CHASE_API_BASE=") {
		k, v, _ := strings.Cut(line, "=")
		_ = os.Setenv(k, v)
		_ = envfile.Set(path, k, v)
	}
	if a.Client == nil {
		a.Client = model.FromEnv()
		a.refrescarEleccionModeloForzada()
	}
	a.Client.ApplyLocalEngine("llamacpp", eng.BaseURL, id)
	a.wireRouterInfo()
	writeDownloadState(dir, "listo y probado", m.Escogido.Bytes, m.Escogido.Bytes, "")
}
