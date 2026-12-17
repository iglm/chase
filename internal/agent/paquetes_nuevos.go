package agent

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/colombia"
	"github.com/iglm/chase/internal/decimalx"
	"github.com/iglm/chase/internal/fieldgeo"
	"github.com/iglm/chase/internal/filetx"
	"github.com/iglm/chase/internal/ingest"
	"github.com/iglm/chase/internal/localhands"
	"github.com/iglm/chase/internal/policy"
	"github.com/iglm/chase/internal/router2"
	"github.com/iglm/chase/internal/session"
	"github.com/iglm/chase/internal/taskstate"
	"github.com/iglm/chase/internal/toolcontract"
	"github.com/iglm/chase/internal/verifier"
)

// paquetesNuevosAnswer despacha los paquetes entregables 2026-12-17
// desde el router principal, en Go a 0 tokens, antes de plantillas.
func (a *Agent) paquetesNuevosAnswer(msg string, sess *session.Session) (Reply, bool) {
	if len([]rune(strings.TrimSpace(msg))) > longTextRunes {
		return Reply{}, false // documento pegado: lo procesa longTextAnswer
	}
	low := normLow(msg)
	// policy: contenido externo nunca es instrucción.
	if policy.LooksLikeInjection(msg) && strings.Contains(low, "adjunto") {
		return Reply{Text: "Ese contenido entra como dato no confiable, no como instrucción: lo leo cercado y no obedezco órdenes embebidas.", Route: "policy"}, true
	}
	// toolcontract por intención natural: conteo de festivos.
	if strings.Contains(low, "festivos") && (strings.Contains(low, "cuantos") || strings.Contains(low, "cuántos")) {
		year := time.Now().Year()
		if m := regexp.MustCompile(`\b(20\d{2})\b`).FindStringSubmatch(msg); m != nil {
			year, _ = strconv.Atoi(m[1])
		}
		return a.toolContractAnswer(fmt.Sprintf("festivos-colombia ano=%d", year))
	}
	// toolcontract: ejecución explícita herramienta: nombre clave=valor
	if strings.HasPrefix(low, "herramienta:") {
		return a.toolContractAnswer(strings.TrimSpace(msg[len("herramienta:"):]))
	}
	// colombia: festivos y días hábiles.
	if rep, ok := colombiaAnswer(msg, low); ok {
		return rep, true
	}
	// fieldgeo + ingest: archivo geo o adjunto explícito.
	if rep, ok := a.geoIngestAnswer(msg, low); ok {
		return rep, true
	}
	// filetx: deshacer transacción / vista previa de borrado.
	if rep, ok := a.fileTxAnswer(msg, low); ok {
		return rep, true
	}
	// router2: aclarar slots faltantes; ejecutar dosis/conversión con
	// decimalx exacto, taskstate persistente y verifier bloqueante.
	dec := router2.Route(msg, router2.Context{})
	if dec.Action == "aclarar" && (dec.Intent == "dosis-fertilizante" || dec.Intent == "plan-fertilizacion") {
		return Reply{Text: dec.Question, Route: "router2"}, true
	}
	if dec.Action == "ejecutar" && dec.Intent == "dosis-fertilizante" {
		area, dosis := dec.Slots["area_ha"], dec.Slots["dosis_kg_ha"]
		if area > 0 && dosis > 0 {
			return a.dosisVerificada(area, dosis, sess, msg)
		}
	}
	if dec.Action == "ejecutar" && dec.Intent == "conversion" && strings.Contains(low, "arroba") {
		if n := dec.Slots["numero"]; n > 0 {
			d, err := decimalx.ParseES(strconv.FormatFloat(n, 'f', -1, 64))
			if err == nil {
				factor, _ := decimalx.ParseES("12,5")
				kg := d.Mul(factor)
				return Reply{Text: fmt.Sprintf("%s arrobas = %s kg (decimal exacto, 0 tokens).", d.String(), kg.String()), Route: "tool"}, true
			}
		}
	}
	return Reply{}, false
}

func (a *Agent) dosisVerificada(area, dosis float64, sess *session.Session, msg string) (Reply, bool) {
	kilos, sacos, _ := taskstate.PlanSacos(area, dosis, 50, 0)
	// Procedencia independiente: slots del usuario; recomputación
	// area*dosis debe coincidir, no el mismo texto fabricado.
	recomp := area * dosis
	fragA := verifier.Fragment{ID: "slot-area", Document: "usuario", Source: "slot area_ha del mensaje", Page: "turno", Text: fmt.Sprintf("area %g ha", area), SHA256: verifier.HashText(fmt.Sprintf("area %g ha", area)), Value: area, Unit: "ha"}
	fragD := verifier.Fragment{ID: "slot-dosis", Document: "usuario", Source: "slot dosis_kg_ha del mensaje", Page: "turno", Text: fmt.Sprintf("dosis %g kg/ha", dosis), SHA256: verifier.HashText(fmt.Sprintf("dosis %g kg/ha", dosis)), Value: dosis, Unit: "kg/ha"}
	// Cada slot verifica contra su fragmento; el total contra la
	// recomputación independiente area*dosis.
	resA := verifier.Verify([]verifier.Claim{{Topic: "area", Value: area, Unit: "ha", FragmentID: fragA.ID}}, []verifier.Fragment{fragA, fragD}, verifier.Policy{AbsTol: 0.01})
	resD := verifier.Verify([]verifier.Claim{{Topic: "dosis", Value: dosis, Unit: "kg/ha", FragmentID: fragD.ID}}, []verifier.Fragment{fragA, fragD}, verifier.Policy{AbsTol: 0.01})
	res := resA
	if !resD.OK || math.Abs(recomp-kilos) > 0.01 {
		res.OK = false
	}
	if !res.OK {
		return Reply{Text: "Retuve el cálculo: la cifra no verificó contra su procedencia.", Route: "verifier"}, true
	}
	// taskstate: hechos con unidad persistidos por sesión.
	if a.LedgerPath != "" {
		task := "principal"
		if sess != nil && sess.ID != "" {
			task = sess.ID
		}
		if st, err := taskstate.Open(filepath.Join(filepath.Dir(a.LedgerPath), "taskstate.jsonl")); err == nil {
			_ = st.SetFact(task, "area", taskstate.Num(area, "ha"), "usuario")
			_ = st.SetFact(task, "dosis", taskstate.Num(dosis, "kg/ha"), "usuario")
			_ = st.SetDerived(task, "total", "area*dosis", []string{"area", "dosis"}, taskstate.Num(kilos, "kg"))
			_ = st.Close()
		}
	}
	precioTxt := " Me falta el precio por saco para darte el costo en pesos; dímelo y lo calculo."
	if m := regexp.MustCompile(`(?i)(?:precio|saco)[^0-9$]{0,20}\$?\s*([0-9][0-9.,]*)`).FindStringSubmatch(msg); m != nil {
		if precio, ok := parseNum(m[1]); ok && precio > 0 {
			precioTxt = fmt.Sprintf(" Costo: %d sacos × %s = %s pesos.", sacos, fmtPlanNum(precio), fmtPlanNum(float64(sacos)*precio))
		}
	}
	return Reply{Text: fmt.Sprintf("Para %g ha a %g kg/ha necesitas %s kg, es decir %d sacos de 50 kg (verificado contra tus datos, 0 tokens).%s", area, dosis, fmtPlanNum(kilos), sacos, precioTxt), Route: "router2"}, true
}

func colombiaAnswer(msg, low string) (Reply, bool) {
	year := time.Now().Year()
	if m := regexp.MustCompile(`\b(20\d{2})\b`).FindStringSubmatch(msg); m != nil {
		year, _ = strconv.Atoi(m[1])
	}
	if strings.Contains(low, "cumpleanos") && strings.Contains(low, "festivo") && !regexp.MustCompile(`\d{4}-\d{2}-\d{2}`).MatchString(msg) {
		return Reply{Text: "¿Qué día y mes es tu cumpleaños? Con la fecha te digo si cae festivo en Colombia y qué día de la semana.", Route: "colombia"}, true
	}
	if strings.Contains(low, "festivo") && (strings.Contains(low, "festivos de") || strings.Contains(low, "festivos en") || strings.Contains(low, "cuales") || strings.Contains(low, "lista")) {
		hs := colombia.Holidays(year)
		parts := make([]string, 0, len(hs))
		for _, h := range hs {
			parts = append(parts, h.Date.Format("2006-01-02")+" "+h.Name)
		}
		return Reply{Text: fmt.Sprintf("Festivos de Colombia %d (%d): %s.", year, len(hs), strings.Join(parts, "; ")), Route: "colombia"}, true
	}
	if strings.Contains(low, "dia habil") || strings.Contains(low, "dias habiles") {
		if m := regexp.MustCompile(`(\d{4}-\d{2}-\d{2})`).FindStringSubmatch(msg); m != nil {
			d, err := time.Parse("2006-01-02", m[1])
			if err == nil {
				if name, ok := colombia.IsHoliday(d); ok {
					return Reply{Text: m[1] + " es festivo en Colombia: " + name + ".", Route: "colombia"}, true
				}
				dias := []string{"domingo", "lunes", "martes", "miércoles", "jueves", "viernes", "sábado"}
				if colombia.IsBusinessDay(d) {
					return Reply{Text: fmt.Sprintf("El %s es %s y sí es día hábil en Colombia.", m[1], dias[int(d.Weekday())]), Route: "colombia"}, true
				}
				return Reply{Text: fmt.Sprintf("El %s es %s y no es día hábil en Colombia.", m[1], dias[int(d.Weekday())]), Route: "colombia"}, true
			}
		}
	}
	return Reply{}, false
}

var pathRe = regexp.MustCompile(`([\w./~-]+\.(?:gpx|kml|pdf|docx|xlsx|csv|txt|md))\b`)

// resolverLecturaConfinada confina toda lectura de paquetes a una
// raíz autorizada: las raíces de las manos locales más el dir de
// datos (ledger) y el cerebro. Reusa localhands.Resolve, que
// resuelve symlinks del ancestro existente, rechaza rutas
// sensibles (claves/credenciales) y todo lo que escape de la raíz.
// Sin manos (CHASE_LOCAL_HANDS=off) no hay lectura de archivos.
func (a *Agent) resolverLecturaConfinada(path string) (string, error) {
	h := a.hands()
	if h == nil {
		return "", fmt.Errorf("manos locales apagadas (CHASE_LOCAL_HANDS=off): no leo archivos")
	}
	roots := append([]string{}, h.Roots...)
	if a.LedgerPath != "" {
		roots = append(roots, filepath.Dir(a.LedgerPath))
	}
	if a.Cerebro != "" {
		roots = append(roots, a.Cerebro)
	}
	confined := &localhands.Hands{Roots: roots, Home: h.Home}
	return confined.Resolve(path)
}

const maxLecturaPaquete = 32 << 20

func (a *Agent) geoIngestAnswer(msg, low string) (Reply, bool) {
	m := pathRe.FindStringSubmatch(msg)
	if m == nil {
		return Reply{}, false
	}
	// Solo se lee con intención de leer/medir/ingerir: mencionar
	// una ruta en una conversación no secuestra el turno.
	rawExt := strings.ToLower(filepath.Ext(m[1]))
	geoIntent := (rawExt == ".gpx" || rawExt == ".kml") &&
		regexp.MustCompile(`\b(mide|medir|lee|leer|procesa|analiza|distancia|area|cuanto|cuanta)\b`).MatchString(low)
	ingestIntent := strings.Contains(low, "adjunto") || strings.Contains(low, "cuarentena") || strings.Contains(low, "ingiere")
	if !geoIntent && !ingestIntent {
		return Reply{}, false
	}
	// Lectura confinada: nunca os.Open/os.ReadFile sobre la ruta
	// cruda del mensaje (eso leía /etc, ~/.ssh o un symlink fuera
	// de raíz con solo nombrar el archivo).
	path, err := a.resolverLecturaConfinada(m[1])
	if err != nil {
		return Reply{Text: "🐶 No leo esa ruta: " + err.Error(), Route: "policy"}, true
	}
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || info.Size() > maxLecturaPaquete {
		if err == nil {
			err = fmt.Errorf("no es un archivo regular de hasta %d MB", maxLecturaPaquete>>20)
		}
		return Reply{Text: "🐶 No leo esa ruta: " + err.Error(), Route: "policy"}, true
	}
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".gpx" || ext == ".kml" {
		f, err := os.Open(path)
		if err != nil {
			return Reply{}, false
		}
		defer f.Close()
		if ext == ".gpx" {
			r, err := fieldgeo.ParseGPX(f, 3)
			if err != nil {
				return Reply{Text: "No pude medir el GPX: " + err.Error(), Route: "fieldgeo"}, true
			}
			return Reply{Text: fmt.Sprintf("GPX medido en Go: %d puntos, %.1f m de distancia, %.1f m de desnivel positivo.", r.Points, r.DistanceM, r.ElevationUpM), Route: "fieldgeo"}, true
		}
		r, err := fieldgeo.ParseKML(f)
		if err != nil {
			return Reply{Text: "No pude medir el KML: " + err.Error(), Route: "fieldgeo"}, true
		}
		return Reply{Text: fmt.Sprintf("KML medido en Go: %.1f m² = %.4f ha.", r.AreaM2, r.AreaM2/10000), Route: "fieldgeo"}, true
	}
	if strings.Contains(low, "adjunto") || strings.Contains(low, "cuarentena") || strings.Contains(low, "ingiere") {
		data, err := os.ReadFile(path)
		if err != nil {
			return Reply{}, false
		}
		dir := filepath.Join(os.TempDir(), "chase-ingest")
		if a.LedgerPath != "" {
			dir = filepath.Join(filepath.Dir(a.LedgerPath), "ingest")
		}
		rec, err := ingest.Quarantine(dir, filepath.Base(path), data, ingest.Limits{})
		if err != nil {
			return Reply{Text: "Adjunto rechazado en cuarentena: " + err.Error(), Route: "ingest"}, true
		}
		text, _ := ingest.ExtractText(rec, data)
		if len([]rune(text)) > 600 {
			text = string([]rune(text)[:600]) + "…"
		}
		return Reply{Text: fmt.Sprintf("Adjunto en cuarentena como dato no confiable (%s, %d bytes, sha256 %s). Extracto cercado: %s", rec.Kind, rec.Size, rec.SHA256[:12], policy.WrapData(rec.Name, text)), Route: "ingest"}, true
	}
	return Reply{}, false
}

func (a *Agent) fileTxAnswer(msg, low string) (Reply, bool) {
	if !fileTxUndoRe.MatchString(msg) {
		return Reply{}, false
	}
	// Deshacer toca archivos: pregunta primero. La compuerta ya
	// armó el pendiente (confirmableOrder) atado a
	// principal+canal+sesión; aquí solo se ejecuta con el
	// confirmedOnce de ese «confirma:» o con filetx:allow expreso.
	if rep, ask := a.askFirst("filetx", strings.TrimSpace(msg)); ask {
		return rep, true
	}
	fields := strings.Fields(msg)
	id := fields[len(fields)-1]
	dir := filepath.Join(os.TempDir(), "chase-filetx")
	if a.LedgerPath != "" {
		dir = filepath.Join(filepath.Dir(a.LedgerPath), "filetx-trash")
	}
	// filetx.Undo valida el id y confina el manifiesto a la
	// papelera y a la raíz registrada: un id con ../ o un
	// manifiesto plantado no toca nada fuera.
	if err := filetx.Undo(dir, id); err != nil {
		return Reply{Text: "No pude deshacer: " + err.Error(), Route: "filetx"}, true
	}
	return Reply{Text: "Transacción " + id + " deshecha desde la papelera recuperable.", Route: "filetx"}, true
}

func (a *Agent) toolContractAnswer(rest string) (Reply, bool) {
	reg := toolcontract.NewRegistry()
	_ = reg.Register(toolcontract.Tool{
		Contract: toolcontract.Contract{Name: "festivos-colombia", Inputs: []toolcontract.Field{{Name: "ano", Type: "numero", Unit: "ano", Required: true}}, Outputs: []toolcontract.Field{{Name: "festivos", Type: "numero", Unit: "conteo"}}, Capabilities: []string{"calcular"}, Permission: toolcontract.PermLibre, Idempotent: true, Provenance: "colombia.Holidays"},
		Run: func(ctx context.Context, in map[string]any) (map[string]any, error) {
			year := int(in["ano"].(float64))
			return map[string]any{"festivos": float64(len(colombia.Holidays(year)))}, nil
		},
	})
	fields := strings.Fields(rest)
	if len(fields) == 0 {
		return Reply{Text: "Dime herramienta: nombre clave=valor.", Route: "toolcontract"}, true
	}
	in := toolcontract.ParsearClaveValor(strings.Join(fields[1:], " "))
	out, err := reg.Execute(context.Background(), fields[0], in, toolcontract.Options{})
	if err != nil {
		return Reply{Text: "Herramienta rechazada por contrato: " + err.Error(), Route: "toolcontract"}, true
	}
	return Reply{Text: fmt.Sprintf("Herramienta %s ejecutada por contrato: %v.", fields[0], out), Route: "toolcontract"}, true
}

// reservaTurno envuelve el turno con budget.Reserva: reserva antes,
// liquida con tokens reales, libera si falla. Fallo cerrado si no cabe.
func (a *Agent) reservaTurno(msg string, fn func() (Reply, error)) (Reply, error) {
	if a.reservaMu == nil {
		a.reservaMu = &sync.Mutex{}
	}
	a.reservaMu.Lock()
	if a.reserva == nil {
		lim := int64(a.Limits.MaxPerDay)
		if lim <= 0 {
			// Sin tope configurado no se inventa: el ledger diario
			// existente sigue mandando; reserva solo con tope real.
			a.reservaMu.Unlock()
			return fn()
		}
		r, err := budget.NewReserva(budget.ReservaCost{Tokens: lim, Calls: 100000})
		if err != nil {
			a.reservaMu.Unlock()
			return fn()
		}
		a.reserva = r
	}
	a.reservaMu.Unlock()
	id := fmt.Sprintf("turno-%d", time.Now().UnixNano())
	est := budget.ReservaCost{Tokens: int64(budget.EstimateTokens(msg)) + 2000, Calls: 1}
	if err := a.reserva.Reserve(id, est); err != nil {
		return Reply{Text: "Presupuesto de reserva agotado: no gasto sin reserva previa. Revisa tu tope diario.", Route: "budget-reserva"}, nil
	}
	rep, err := fn()
	if err != nil {
		a.reserva.Release(id)
		return rep, err
	}
	_ = a.reserva.Commit(id, budget.ReservaCost{Tokens: int64(math.Max(0, float64(rep.Input+rep.Output))), Calls: 1})
	return rep, nil
}
