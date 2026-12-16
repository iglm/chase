package agent

// Trabajo de campo genérico (0 tokens, local):
//   estado de campo en /ruta · cruce de campo en /ruta
//   programacion de visitas en /ruta · viaticos en /ruta
//   pendientes de campo en /ruta · seguimientos vencidos en /ruta
//   finca 1000000001 en /ruta · busca finca <nombre> en /ruta
// Sin ruta usa CHASE_FIELDWORK_DIR. Los datos de trabajo
// viven solo en la carpeta autorizada del dueño:
// nada se sube, nada va al modelo, el código manda sobre el nombre.

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/iglm/chase/internal/fieldwork"
)

var farmCodeRe = regexp.MustCompile(`\b\d{10}\b`)

func (a *Agent) fieldworkAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	trigger := strings.Contains(low, "estado de campo") || strings.Contains(low, "cruce de campo") ||
		strings.Contains(low, "registro de fincas") || strings.Contains(low, "viatico") ||
		strings.Contains(low, "programacion de visitas") || strings.Contains(low, "visitas programadas") ||
		strings.Contains(low, "pendientes de campo") || strings.Contains(low, "seguimientos vencidos") ||
		strings.Contains(low, "trabajo de campo") || strings.HasPrefix(low, "finca ") ||
		strings.HasPrefix(low, "busca finca ")
	if !trigger {
		return Reply{}, false
	}
	root := ola1Path(msg)
	if root == "" {
		root = os.Getenv("CHASE_FIELDWORK_DIR")
	}
	if root == "" {
		return det("🌱 Trabajo de campo (0 tokens): dime la carpeta autorizada con tus Excel/CSV, por ejemplo «estado de campo en /ruta/trabajo», «programación de visitas en /ruta», «viáticos en /ruta» o «finca 1000000001 en /ruta». También puedes fijar CHASE_FIELDWORK_DIR. No leo ninguna carpeta que no me indiques y nada sale de tu equipo.", "fieldwork")
	}
	ds, err := fieldwork.Load(root)
	if err != nil {
		return det("🌱 No pude leer la carpeta de campo "+root+": "+shortErr(err), "fieldwork")
	}
	var b strings.Builder
	switch {
	case strings.Contains(low, "viatico"):
		days := ds.Allowances()
		n, km, money, rated := fieldwork.AllowanceTotals(days)
		fmt.Fprintf(&b, "🧾 Viáticos (0 tokens): %d días pagables, %.0f km", n, km)
		if rated {
			fmt.Fprintf(&b, ", $%.0f según tu valor día configurado", money)
		} else {
			b.WriteString(". Sin valor día configurado no invento dinero: fija valor_dia en viaticos.json o CHASE_VIATICOS_DIA")
		}
		b.WriteString("\n")
		for _, d := range days {
			kmTxt := fmt.Sprintf("%.0f km", d.Km)
			if d.KmIsEstimate {
				kmTxt += " (estimado por lugar, corrige el que no cuadre)"
			}
			if d.KmMissing {
				kmTxt = "km sin dato (dime la ruta real)"
			}
			fmt.Fprintf(&b, "- %s · %s · %d visitas S · %s", d.Date.Format("2006-01-02"), d.Place, d.Visits, kmTxt)
			if d.Special != "" {
				fmt.Fprintf(&b, " · especial: %s", d.Special)
			}
			b.WriteString("\n")
		}
		b.WriteString("Tabla para pegar en tu plantilla (tu Excel original no se toca):\n")
		b.WriteString(fieldwork.AllowancesCSV(days))
	case strings.Contains(low, "programacion") || strings.Contains(low, "visitas"):
		visits := ds.Visits()
		s := fieldwork.SummarizeVisits(visits)
		fmt.Fprintf(&b, "🗓 Programación de visitas (0 tokens): %d programadas, %d realizadas (S), %d no realizadas (N), %d sin marcar. Área renovada en realizadas: %.2f ha.\n",
			s.Total, s.Done, s.NotDone, s.Unmarked, s.AreaDone)
		objs := make([]string, 0, len(s.ByObjective))
		for o := range s.ByObjective {
			objs = append(objs, o)
		}
		sort.Strings(objs)
		for _, o := range objs {
			fmt.Fprintf(&b, "- %s: %d\n", o, s.ByObjective[o])
		}
		if s.Unmarked > 0 {
			b.WriteString("Sin marcar no lo adivino: dime cuáles se hicieron y te propongo la marca S/N sin tocar tu Excel macro.\n")
		}
	case strings.Contains(low, "pendientes") || strings.Contains(low, "seguimientos"):
		fu := ds.FollowUps(time.Now())
		fmt.Fprintf(&b, "⏰ Seguimientos de entrega vencidos (%d, 0 tokens):\n", len(fu))
		for i, f := range fu {
			if i >= 40 {
				fmt.Fprintf(&b, "… y %d más.\n", len(fu)-40)
				break
			}
			fmt.Fprintf(&b, "- %s %s entregado %s, seguimiento venció %s (hace %d días) [%s]\n",
				f.Code, f.Material, f.Delivered.Format("2006-01-02"), f.Due.Format("2006-01-02"), f.DaysOver, f.Source)
		}
		pend := ds.Pending()
		fmt.Fprintf(&b, "📦 Pendientes en compromisos/entregas (%d):\n", len(pend))
		for i, p := range pend {
			if i >= 40 {
				fmt.Fprintf(&b, "… y %d más.\n", len(pend)-40)
				break
			}
			fmt.Fprintf(&b, "- %s %s: %.0f [%s]\n", p.Code, p.What, p.Qty, p.Source)
		}
	case strings.HasPrefix(low, "busca finca "):
		term := strings.TrimSpace(msg[len("busca finca "):])
		if p := ola1Path(msg); p != "" {
			term = strings.TrimSpace(strings.Replace(term, "en "+p, "", 1))
		}
		codes := ds.Search(term)
		fmt.Fprintf(&b, "🔎 «%s»: %d código(s) (el código manda, el nombre puede estar viejo en el operativo): %s\n",
			term, len(codes), strings.Join(codes, ", "))
		for i, c := range codes {
			if i >= 3 {
				break
			}
			for _, line := range ds.Farm(c).Lines {
				b.WriteString("- " + line + "\n")
			}
		}
	case farmCodeRe.MatchString(msg):
		code := farmCodeRe.FindString(msg)
		hit := ds.Farm(code)
		fmt.Fprintf(&b, "🌱 Finca %s (%d registros cruzados por código, 0 tokens):\n", code, len(hit.Lines))
		for i, line := range hit.Lines {
			if i >= 60 {
				fmt.Fprintf(&b, "… y %d más.\n", len(hit.Lines)-60)
				break
			}
			b.WriteString("- " + line + "\n")
		}
	default: // estado / cruce de campo
		s := ds.Summary()
		fmt.Fprintf(&b, "🌱 Estado de campo (0 tokens): %d tablas, %d filas, %d fincas, %d lotes, %.2f ha en café.\n",
			s.Tables, s.Rows, s.Farms, s.Lots, s.AreaCoffee)
		kinds := make([]string, 0, len(s.ByKind))
		for k := range s.ByKind {
			kinds = append(kinds, string(k))
		}
		sort.Strings(kinds)
		for _, k := range kinds {
			fmt.Fprintf(&b, "- %s: %d tabla(s)\n", k, s.ByKind[fieldwork.Kind(k)])
		}
		orphans := ds.Orphans()
		fmt.Fprintf(&b, "Códigos huérfanos (en operativos, no en el registro): %d. No creo fincas por nombre; revísalos por código.\n", len(orphans))
		for i, o := range orphans {
			if i >= 20 {
				break
			}
			fmt.Fprintf(&b, "- %s en %s (%s, %d filas)\n", o.Code, o.Source, o.Kind, o.Rows)
		}
		mm := ds.NameMismatches()
		fmt.Fprintf(&b, "Nombres distintos para el mismo código: %d (manda el código; el nombre vigente es el del registro).\n", len(mm))
		for i, m := range mm {
			if i >= 20 {
				break
			}
			fmt.Fprintf(&b, "- %s registro «%s» vs «%s» en %s\n", m.Code, m.Registry, m.Other, m.Source)
		}
		for _, note := range s.Notes {
			b.WriteString("Nota: " + note + "\n")
		}
	}
	return det(strings.TrimRight(b.String(), "\n"), "fieldwork")
}
