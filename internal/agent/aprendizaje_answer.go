package agent

// Aprendizaje autónomo programado (Lucas, 2026-12-22): frases
// cerradas del dueño antes del modelo, patrón potenciaAnswer.
// El estado vive junto al ledger (dirEstado/aprendizaje, al lado
// de schedule.json): config, base de conocimientos y cuarentena
// de skills propuestas. Nada se instala en las skills vivas del
// cerebro ni se reescribe en silencio; instalaciones solo tras
// confirmación del dueño. Sin CHASE_X_BEARER_TOKEN la búsqueda es
// web general (publicaciones públicas y espejos en
// GitHub/docs/blogs) con variante site:x.com es/en si la cota lo
// permite; con token, API oficial de X con ventana de 12 horas
// (start_time) y cota de consultas. Los temas son de Muse (Meta
// Muse, no Claude).
//
// Vías distinguidas sin falsificación: el ciclo manual solo entra
// por la frase cerrada del dueño; el programado solo por
// aprendizajeProgramado, que llama RunDue para la acción cerrada
// del programador (creada únicamente al activar el dueño) y que
// ninguna frase de chat puede invocar. Pausado, el programado no
// busca ni quema consultas; el manual del dueño sí corre y lo
// declara.

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/aprendizaje"
	"github.com/iglm/chase/internal/schedule"
	"github.com/iglm/chase/internal/social"
)

// rechazoProgramarAprendizaje cierra el salto de solo-dueño por
// programador: ninguna frase cerrada de aprendizaje se programa a
// mano (ni por «programa:», ni natural, ni herramienta del
// modelo); la vía es «activa aprendizaje» del dueño.
func (a *Agent) rechazoProgramarAprendizaje(payload string) (Reply, bool) {
	if !schedule.EsFraseAprendizaje(payload) {
		return Reply{}, false
	}
	if !a.esDuenoDelTurno() {
		return Reply{Text: "⏰ Eso lo programa solo el dueño 🐶, con «activa aprendizaje».", Route: "schedule"}, true
	}
	return Reply{Text: "⏰ El aprendizaje no se programa a mano 🐶: dime «activa aprendizaje» y programo los ciclos y el informe.", Route: "schedule"}, true
}

// rechazoHerramientaProgramarAprendizaje es la misma compuerta
// para programar_recordatorio del modelo, donde la frase puede
// venir dentro de una consulta mayor.
func (a *Agent) rechazoHerramientaProgramarAprendizaje(val string) bool {
	return schedule.ContieneFraseAprendizaje(val)
}

// aprendizajeMu serializa ciclos en el proceso (manual y
// programado); entre procesos manda el cerrojo de archivo de la
// base (aprendizaje.ConCerrojo dentro de Ciclo).
var aprendizajeMu sync.Mutex

var temasAprendizajeRe = regexp.MustCompile(`(?is)^[¿?¡!\s]*(?:aprendizaje\s+temas\s*:\s*|/aprendizaje\s+temas\s+)(.+)$`)

// clasificarFraseAprendizaje reconoce solo formas cerradas: la
// conversación abierta («qué opinas del aprendizaje autónomo»)
// NO reclama y va al modelo. El «¿» inicial no corrompe el parseo
// de temas (regex sobre el texto original, sin cortes por largo).
func clasificarFraseAprendizaje(msg string) (accion string, temas []string, ok bool) {
	orig := strings.TrimSpace(msg)
	if m := temasAprendizajeRe.FindStringSubmatch(orig); m != nil {
		for _, t := range strings.FieldsFunc(m[1], func(r rune) bool {
			return r == ';' || r == '\n'
		}) {
			if t = strings.Trim(t, " \t¿?¡!"); t != "" {
				temas = append(temas, t)
			}
		}
		if len(temas) > 0 {
			return "temas", temas, true
		}
		return "", nil, false
	}
	low := strings.Trim(normLow(orig), "¿?¡!., ")
	switch low {
	case "aprendizaje estado", "estado de aprendizaje", "aprendizaje",
		"/aprendizaje", "/aprendizaje estado":
		return "estado", nil, true
	case "activa aprendizaje", "activa el aprendizaje",
		"activa el aprendizaje autonomo", "activar aprendizaje",
		"/aprendizaje activar":
		return "activar", nil, true
	case "pausa aprendizaje", "pausa el aprendizaje",
		"pausa el aprendizaje autonomo", "/aprendizaje pausar":
		return "pausar", nil, true
	case "ejecuta ciclo de aprendizaje", "aprendizaje ciclo",
		"ciclo de aprendizaje", "/aprendizaje ciclo":
		return "ciclo", nil, true
	case "informe de aprendizaje", "aprendizaje informe",
		"/aprendizaje informe":
		return "informe", nil, true
	}
	return "", nil, false
}

func (a *Agent) aprendizajeConfigBase() (aprendizaje.Config, aprendizaje.Base, error) {
	dir := a.dirEstado()
	cfg, err := aprendizaje.CargarConfig(dir)
	if err != nil {
		return cfg, aprendizaje.Base{}, err
	}
	cfg.UsarX = a.socialClient().XEnabled()
	base, err := aprendizaje.CargarBase(dir)
	return cfg, base, err
}

func (a *Agent) aprendizajeAhora(cfg aprendizaje.Config) time.Time {
	loc, err := time.LoadLocation(cfg.Zona)
	if err != nil {
		loc = time.Local
	}
	return time.Now().In(loc)
}

// zonaProgramadorAprendizaje es la zona general del programador
// (la del dueño, CHASE_TZ) para declararla en el estado si
// difiere de la del aprendizaje: la del aprendizaje NO se impone
// globalmente, sus trabajos llevan zona propia (Job.Zona) y los
// demás trabajos conservan la general.
func (a *Agent) zonaProgramadorAprendizaje() string {
	if a.Schedule == nil {
		return ""
	}
	return a.Schedule.LocActual().String()
}

// buscadorAprendizaje: API oficial de X solo en modo «x» (el
// ciclo ya aplicó la cota), con start_time = ahora-12h (ventana
// real); el resto, búsqueda web general o variante site:x.com.
func (a *Agent) buscadorAprendizaje(ctx context.Context, c aprendizaje.Consulta) ([]aprendizaje.Candidato, error) {
	if c.Modo == "x" {
		desde := c.Desde
		if desde.IsZero() {
			desde = time.Now().Add(-12 * time.Hour)
		}
		posts, err := a.socialClient().SearchXDesde(ctx, c.Texto, desde)
		if err != nil {
			return nil, err
		}
		out := make([]aprendizaje.Candidato, 0, len(posts))
		for _, p := range posts {
			out = append(out, aprendizaje.Candidato{
				Titulo: "@" + p.Author, URL: p.URL, Resumen: p.Text,
				Publicado: p.When, Fuente: aprendizaje.FuenteXAPI,
			})
		}
		return out, nil
	}
	results, _, err := a.webClient().Search(ctx, c.Texto)
	if err != nil {
		return nil, err
	}
	out := make([]aprendizaje.Candidato, 0, len(results))
	for _, r := range results {
		out = append(out, aprendizaje.Candidato{
			Titulo: r.Title, URL: r.URL, Resumen: r.Snippet,
		})
	}
	return out, nil
}

var urlEnTextoRe = regexp.MustCompile(`https?://[^\s<>"')\]]+`)

// lectorAprendizaje lee en destino: enlace X por el lector social
// (publicación y enlaces externos; comentarios solo si la página
// los trae, sin API no se prometen), el resto por web.Fetch con
// su URL final tras redirección.
func (a *Agent) lectorAprendizaje(ctx context.Context, h aprendizaje.Hallazgo) (aprendizaje.Lectura, error) {
	if social.IsSocialLink(h.URL) == "x" {
		r, err := a.socialClient().ReadXLink(ctx, h.URL)
		if err != nil {
			return aprendizaje.Lectura{}, err
		}
		return aprendizaje.Lectura{Titulo: r.Title, Texto: r.Text,
			Publicado: r.When, Enlaces: r.Links, URLFinal: r.URL}, nil
	}
	page, err := a.webClient().Fetch(ctx, h.URL)
	if err != nil {
		return aprendizaje.Lectura{}, err
	}
	texto := page.Text
	if texto == "" {
		texto = page.Description
	}
	enlaces := urlEnTextoRe.FindAllString(texto+" "+page.Description, 10)
	return aprendizaje.Lectura{Titulo: page.Title, Texto: texto,
		Publicado: page.Published, Enlaces: enlaces, URLFinal: page.URL}, nil
}

func (a *Agent) dominadosAprendizaje() []string {
	nombres := make([]string, 0, len(a.Skills))
	for _, s := range a.Skills {
		nombres = append(nombres, s.Name)
	}
	return nombres
}

// aprendizajeAnswer reclama solo formas cerradas del dueño (vía
// manual).
func (a *Agent) aprendizajeAnswer(msg string) (Reply, bool) {
	accion, temas, ok := clasificarFraseAprendizaje(msg)
	if !ok {
		return Reply{}, false
	}
	if !a.esDuenoDelTurno() {
		return Reply{Text: "Eso lo hace solo el dueño 🐶.", Route: "aprendizaje", Origin: origenSistema}, true
	}
	return a.aprendizajeEjecutar(a.ctxTurno(), accion, temas, false, time.Time{}), true
}

// aprendizajeProgramado es la vía del programador (RunDue, acción
// cerrada creada solo al activar el dueño): pausado no busca ni
// quema consultas. Ninguna frase de chat llega aquí.
func (a *Agent) aprendizajeProgramado(ctx context.Context, payload string, ahora time.Time) Reply {
	accion := "ciclo"
	if payload == "informe" {
		accion = "informe"
	}
	return a.aprendizajeEjecutar(ctx, accion, nil, true, ahora)
}

func (a *Agent) aprendizajeEjecutar(ctx context.Context, accion string, temas []string,
	programado bool, ahoraForzada time.Time) Reply {
	det := func(s string) Reply {
		return Reply{Text: s, Route: "aprendizaje", Origin: origenSistema}
	}
	if accion == "ciclo" {
		if !aprendizajeMu.TryLock() {
			return det("📚 Ya hay un ciclo de aprendizaje corriendo 🐶; este no se duplicó.")
		}
		defer aprendizajeMu.Unlock()
	}
	dir := a.dirEstado()
	cfg, base, err := a.aprendizajeConfigBase()
	if err != nil {
		return det("📚 No pude leer el estado del aprendizaje 🐶: " + err.Error())
	}
	ahora := a.aprendizajeAhora(cfg)
	if !ahoraForzada.IsZero() {
		if loc, err := time.LoadLocation(cfg.Zona); err == nil {
			ahora = ahoraForzada.In(loc)
		} else {
			ahora = ahoraForzada
		}
	}
	if programado && !cfg.Activo && (accion == "ciclo" || accion == "informe") {
		return det("📚 Aprendizaje pausado 🐶: el trabajo programado no corrió, " +
			"sin buscar ni quemar consultas. «activa aprendizaje» lo reactiva.")
	}
	switch accion {
	case "estado":
		return det(aprendizaje.EstadoTextoEnZona(cfg, base, aprendizaje.JobsAprendizaje(a.Schedule), a.zonaProgramadorAprendizaje()))
	case "activar":
		prev := cfg
		cfg.Activo = true
		if err := aprendizaje.GuardarConfig(dir, cfg); err != nil {
			return det("📚 No pude guardar la configuración 🐶: " + err.Error())
		}
		jobs, err := aprendizaje.Programar(a.Schedule, cfg, ahora)
		if err != nil {
			// Sin estado parcial: se revierte la configuración.
			if rerr := aprendizaje.GuardarConfig(dir, prev); rerr != nil {
				return det("📚 No pude programar los trabajos 🐶: " + err.Error() +
					"; tampoco pude revertir la configuración: " + rerr.Error())
			}
			return det("📚 No pude programar los trabajos 🐶: " + err.Error() +
				". Revertí la configuración a como estaba; nada quedó a medias.")
		}
		var b strings.Builder
		b.WriteString("📚 Aprendizaje autónomo activo 🐶. Trabajos programados (idempotente, sin duplicar):\n")
		for _, j := range jobs {
			fmt.Fprintf(&b, "• %s · %s · próximo %s\n", j.Spec, j.Payload,
				j.NextRun.Format("2006-01-02 15:04"))
		}
		b.WriteString(aprendizaje.EstadoTextoEnZona(cfg, base, jobs, a.zonaProgramadorAprendizaje()))
		return det(b.String())
	case "pausar":
		prev := cfg
		cfg.Activo = false
		if err := aprendizaje.GuardarConfig(dir, cfg); err != nil {
			return det("📚 No pude guardar la configuración 🐶: " + err.Error())
		}
		n, err := aprendizaje.Pausar(a.Schedule)
		if err != nil {
			if rerr := aprendizaje.GuardarConfig(dir, prev); rerr != nil {
				return det("📚 No pude retirar los trabajos 🐶: " + err.Error() +
					"; tampoco pude revertir la configuración: " + rerr.Error())
			}
			return det("📚 No pude retirar los trabajos 🐶: " + err.Error() +
				". Revertí la configuración a como estaba; nada quedó a medias.")
		}
		return det(fmt.Sprintf("📚 Aprendizaje autónomo pausado 🐶: retiré %d trabajo(s) programado(s). "+
			"La base de conocimientos y la cuarentena quedan intactas; «activa aprendizaje» lo vuelve a programar.", n))
	case "temas":
		cfg.Temas = temas
		// Lo guardado manda: deduplicados y tope de 16, y la
		// respuesta dice cuántos quedaron de verdad.
		cfg = aprendizaje.Normalizar(cfg)
		if err := aprendizaje.GuardarConfig(dir, cfg); err != nil {
			return det("📚 No pude guardar los temas 🐶: " + err.Error())
		}
		nota := ""
		if len(cfg.Temas) != len(temas) {
			nota = fmt.Sprintf(" Pediste %d y quedaron guardados %d (tope de 16 temas y repetidos fuera).",
				len(temas), len(cfg.Temas))
		}
		return det(fmt.Sprintf("📚 Temas de aprendizaje actualizados 🐶 (%d guardados): %s.%s "+
			"El próximo ciclo busca estos en español, inglés, chino y japonés.",
			len(cfg.Temas), strings.Join(cfg.Temas, " · "), nota))
	case "ciclo":
		ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
		base, resumen, err := aprendizaje.Ciclo(ctx, dir, cfg, base,
			a.buscadorAprendizaje, a.lectorAprendizaje, a.dominadosAprendizaje(), ahora)
		if err != nil {
			return det("📚 El ciclo falló o se canceló 🐶: " + err.Error() +
				". No se guardó como ciclo completado.")
		}
		var b strings.Builder
		if !cfg.Activo && !programado {
			b.WriteString("Corrida manual del dueño aunque el aprendizaje está pausado 🐶: " +
				"este ciclo corrió una vez y la programación sigue pausada.\n")
		}
		b.WriteString(aprendizaje.ResumenTexto(resumen) + "\n")
		verificados := 0
		for _, h := range resumen.Hallazgos {
			if h.Verificado {
				verificados++
			}
		}
		if verificados == 0 {
			b.WriteString("Sin hallazgos nuevos verificados en este ciclo; no invento ninguno. " +
				"«informe de aprendizaje» trae el detalle con lo no verificado aparte.")
			return det(b.String())
		}
		for i, h := range resumen.Hallazgos {
			if i >= 10 {
				fmt.Fprintf(&b, "… y %d más en la base.\n", len(resumen.Hallazgos)-10)
				break
			}
			verificado := "no verificado"
			if h.Verificado {
				verificado = "verificado en destino"
			}
			fmt.Fprintf(&b, "- %s — %s (%s, %s, %s)", h.Titulo, h.URL,
				h.Categoria, h.Estado, verificado)
			if !h.Verificado && h.Motivo != "" {
				fmt.Fprintf(&b, " · motivo: %s", h.Motivo)
			}
			b.WriteString("\n")
			if len(h.EnlacesLeidos) > 0 {
				fmt.Fprintf(&b, "  enlaces leídos: %s\n", strings.Join(h.EnlacesLeidos, " · "))
			}
		}
		b.WriteString("Skills propuestas quedan en cuarentena hasta tu palabra; nada se instaló. " +
			"«informe de aprendizaje» trae el informe completo.")
		_ = base
		return det(b.String())
	case "informe":
		return det(aprendizaje.Informe(cfg, base, ahora, base.UltimoCiclo))
	}
	return det("📚 Uso: «aprendizaje estado», «activa aprendizaje», «pausa aprendizaje», " +
		"«ejecuta ciclo de aprendizaje», «informe de aprendizaje», «aprendizaje temas: a; b; c».")
}

// herramientaAprendizaje es la herramienta del modelo: solo dueño
// del turno y solo lectura (estado|informe). El ciclo no entra:
// correrlo gasta búsquedas y solo lo dispara el dueño con su frase
// cerrada («ejecuta ciclo de aprendizaje») o el programador.
func (a *Agent) herramientaAprendizaje(val string) (string, string) {
	if !a.esDuenoDelTurno() {
		return "", "PERMISSION_DENIED: herramienta_aprendizaje es solo del dueño"
	}
	switch strings.TrimSpace(strings.ToLower(val)) {
	case "estado", "":
		cfg, base, err := a.aprendizajeConfigBase()
		if err != nil {
			return "", "ERROR: " + err.Error()
		}
		return aprendizaje.EstadoTextoEnZona(cfg, base, aprendizaje.JobsAprendizaje(a.Schedule), a.zonaProgramadorAprendizaje()), ""
	case "informe":
		cfg, base, err := a.aprendizajeConfigBase()
		if err != nil {
			return "", "ERROR: " + err.Error()
		}
		return aprendizaje.Informe(cfg, base, a.aprendizajeAhora(cfg), base.UltimoCiclo), ""
	default:
		return "", "PERMISSION_DENIED: herramienta_aprendizaje solo acepta estado|informe; " +
			"el ciclo lo corre el dueño con «ejecuta ciclo de aprendizaje» o el programador"
	}
}
