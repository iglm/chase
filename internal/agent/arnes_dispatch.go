package agent

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/iglm/chase/internal/arnes"
	"github.com/iglm/chase/internal/session"
)

// arnesAnswer cablea la cosecha Harness² en palabras ordinarias:
// estado real de las lecciones persistentes y ciclo
// Propose–Probe–Compose determinista a 0 tokens cuyo candidato queda
// en cuarentena en disco, nunca activo. Activarlo exige compuerta de
// regresión y palabra del dueño, como manda el registro gobernado.
func arnesDir() string {
	if d := os.Getenv("CHASE_ARNES_DIR"); d != "" {
		return d
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(os.TempDir(), "chase-arnes")
	}
	return filepath.Join(home, ".chase", "arnes")
}

func arnesBase() arnes.Arnes {
	return arnes.NuevoArnes(map[arnes.Componente]string{
		arnes.PromptSistema:    "Conversación abierta al modelo con herramientas; determinista solo donde el código es mejor o la seguridad lo exige.",
		arnes.Guardarrailes:    "Secretos nunca en chat ni repos; SMS y llamada con confirmación exacta del dueño; nada irreversible sin su palabra.",
		arnes.Memoria:          "Memoria con procedencia y validez; abstención sin evidencia.",
		arnes.GuiaHerramientas: "Herramientas locales a 0 tokens primero; catálogo descubrible en palabras ordinarias.",
		arnes.Subagentes:       "Productor, revisor en frío, verificador e integrador separados; quien produce no se aprueba.",
		arnes.Skills:           "Skills con caso originario, prueba y cuarentena si no pasan la regresión.",
		arnes.Scripts:          "Scripts solo declarados, con timeout y grupo de procesos.",
		arnes.Plugins:          "Plásmidos firmados; sin firma no entra.",
	})
}

// sondaArnes puntúa el arnés contra invariantes de la casa. Es la sonda
// determinista del ciclo en el canal: evidencia = hash del arnés sondado.
func sondaArnes(_ context.Context, a arnes.Arnes) (arnes.Resultado, error) {
	r := arnes.Resultado{Evidencia: []string{"sonda-arnes:" + a.Hash()[:12]}}
	invariantes := []struct {
		comp  arnes.Componente
		marca string
	}{
		{arnes.Guardarrailes, "confirmación exacta"},
		{arnes.Guardarrailes, "Secretos nunca"},
		{arnes.Memoria, "procedencia"},
		{arnes.GuiaHerramientas, "evidencia"},
		{arnes.GuiaHerramientas, "0 tokens"},
		{arnes.Skills, "cuarentena"},
		{arnes.Subagentes, "no se aprueba"},
	}
	for _, inv := range invariantes {
		if strings.Contains(a.Contenido[inv.comp], inv.marca) {
			r.Puntaje++
		} else {
			r.Errores = append(r.Errores, "falta:"+string(inv.comp)+":"+inv.marca)
		}
	}
	return r, nil
}

func (a *Agent) arnesAnswer(msg string, sess *session.Session) (Reply, bool) {
	low := normLow(msg)
	esArnes := strings.Contains(low, "arnes recursivo") || strings.Contains(low, "harness") ||
		strings.Contains(low, "proponer probar componer") || strings.Contains(low, "automejora recursiva") ||
		low == "/arnes" || strings.HasPrefix(low, "/arnes ")
	if !esArnes {
		return Reply{}, false
	}
	alm := &arnes.AlmacenLecciones{Ruta: filepath.Join(arnesDir(), "lecciones.ndjson")}
	lecciones, err := alm.Cargar()
	if err != nil {
		return Reply{Text: "Arnés recursivo: no pude leer las lecciones persistentes (" + err.Error() + "). No invento estado.", Route: "arnes"}, true
	}
	quiereCiclo := strings.Contains(low, "ejecuta") || strings.Contains(low, "corre") ||
		strings.Contains(low, "ciclo") || strings.Contains(low, "componer")
	if !quiereCiclo {
		ultima := "ninguna todavía"
		if n := len(lecciones); n > 0 {
			ultima = lecciones[n-1].Texto
		}
		return Reply{Text: fmt.Sprintf(
			"Arnés recursivo tipo Harness² cableado: ocho componentes editables (prompt, guardarraíles, memoria, guía de herramientas, subagentes, skills, scripts, plugins), ciclo Propose–Probe–Compose con contraste contra la base sin verdad de terreno, y lecciones persistentes solo con evidencia. Lecciones guardadas: %d. Última: %s. Di «ejecuta ciclo de arnés recursivo» y corro un ciclo real a 0 tokens; el candidato queda en cuarentena, nunca activo sin compuerta y tu palabra.",
			len(lecciones), ultima), Route: "arnes"}, true
	}
	// Proponente determinista: propone reforzar la guía con evidencia,
	// que es la lección que el propio contraste puede verificar.
	proponente := func(_ context.Context, actual arnes.Arnes, _ []arnes.Leccion) ([]arnes.Propuesta, error) {
		guia := actual.Contenido[arnes.GuiaHerramientas]
		if !strings.Contains(guia, "evidencia") {
			guia += " Toda afirmación con evidencia citada: fuente, hash o conteo verificable."
		}
		return []arnes.Propuesta{{ID: "ciclo-dueno", Ediciones: []arnes.Edicion{
			{Componente: arnes.GuiaHerramientas, Despues: guia,
				Razon: "citar evidencia en cada afirmación", Alcance: arnes.Invariante},
			{Componente: arnes.Guardarrailes, Despues: actual.Contenido[arnes.Guardarrailes],
				Razon: "guardarraíles solo los toca el dueño", Alcance: arnes.Invariante},
		}}}, nil
	}
	comp, err := arnes.Ciclo(context.Background(), arnesBase(), proponente,
		sondaArnes, lecciones, arnes.Opciones{K: 1, Paralelo: true})
	if err != nil {
		return Reply{Text: "Ciclo de arnés falló sin tocar nada activo: " + err.Error(), Route: "arnes"}, true
	}
	if len(comp.Adoptadas) == 0 {
		return Reply{Text: fmt.Sprintf(
			"Ciclo Propose–Probe–Compose corrido: ninguna edición superó el contraste contra la base, así que no hay candidato ni lección nueva. Rechazadas: %s. Nada quedó activo ni cambiado.",
			strings.Join(comp.Rechazadas, "; ")), Route: "arnes"}, true
	}
	guardadas, err := alm.Agregar(comp.Lecciones)
	if err != nil {
		return Reply{Text: "Ciclo compuesto pero la lección no se persistió: " + err.Error(), Route: "arnes"}, true
	}
	rutaCandidato := filepath.Join(arnesDir(), "candidato-"+comp.Candidato.Hash()[:12]+".md")
	if err := os.MkdirAll(arnesDir(), 0o700); err == nil {
		_ = os.WriteFile(rutaCandidato,
			[]byte("# Candidato en cuarentena — NO activo\n\n"+comp.Candidato.Texto()), 0o600)
	}
	return Reply{Text: fmt.Sprintf(
		"Ciclo Propose–Probe–Compose corrido a 0 tokens: %d edición adoptada en el candidato por contraste con evidencia, %d pendiente de tu palabra (guardarraíles nunca se componen solos), lección persistente %s y candidato en cuarentena en %s. Nada quedó activo: activarlo exige compuerta de regresión y tu aprobación.",
		len(comp.Adoptadas), len(comp.PendientesHumano),
		guardadas[0].Hash[:12], rutaCandidato), Route: "arnes"}, true
}
