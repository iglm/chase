package agent

// «Prueba cada modelo» EJECUTA pruebas reales, nunca devuelve la
// lista como si eso fuera probar (bug Lucas 2026-12-18: devolvió
// la lista y la misión quedó eterna en la filita puesto 1).
// Cada modelo de chat del catálogo vivo recibe una llamada real
// mínima con plazo por modelo y plazo total: compatible solo si
// respondió el token exacto. Siempre hay mensaje final con
// probados X/Y, compatibles, incompatibles con motivo y no
// probados declarados si el plazo total corta.

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/iglm/chase/internal/model"
)

func esProbarModelos(low string) bool {
	if !strings.Contains(low, "modelo") {
		return false
	}
	return contieneAlguna(low,
		"prueba cada", "prueba todos", "prueba los modelos", "probar cada",
		"probar todos", "probar los modelos", "pruebalos", "pruébalos",
		"testea cada", "testea los modelos", "verifica cada modelo",
		"verifica los modelos", "que modelos son compatibles",
		"qué modelos son compatibles", "modelos compatibles",
		"prueba de modelos", "probar modelos", "prueba modelos")
}

func (a *Agent) probarModelosAnswer(msg string) (Reply, bool) {
	low := normLow(msg)
	if !esProbarModelos(low) {
		return Reply{}, false
	}
	det := func(s string) (Reply, bool) { return Reply{Text: s, Route: "probar-modelos"}, true }
	if a.Client == nil || !a.Client.Available() {
		return det("No hay API con clave configurada 🐶, así que no puedo probar modelos de verdad. Corre «chase setup» y repítemelo: los pruebo uno por uno con llamada real, no te devuelvo una lista.")
	}
	models, err := a.Client.ListModels(context.Background())
	if err != nil {
		return det("No pude leer el catálogo de tu API para probarlos 🐶: " + err.Error() + "\nNo te devuelvo una lista inventada; cuando la API responda, repítemelo y ejecuto las pruebas.")
	}
	var chat []model.ModelInfo
	for _, m := range models {
		if model.IsChatModel(m) {
			chat = append(chat, m)
		}
	}
	if len(chat) == 0 {
		return det(fmt.Sprintf("Tu API lista %d modelos pero ninguno de chat probables 🐶. Nada que probar; no invento compatibilidad.", len(models)))
	}
	// Plazos duros: por modelo y total. La tarea siempre termina.
	perModel := 20 * time.Second
	total := 240 * time.Second
	if v := os.Getenv("CHASE_PROBE_TOTAL_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			total = time.Duration(n) * time.Second
		}
	}
	deadline := time.Now().Add(total)
	results := make([]model.ProbeResult, len(chat))
	done := make([]bool, len(chat))
	sem := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, m := range chat {
		if time.Now().After(deadline) {
			break
		}
		wg.Add(1)
		go func(i int, id string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if time.Now().After(deadline) {
				return
			}
			results[i] = a.Client.ProbeModel(id, perModel)
			done[i] = true
		}(i, m.ID)
	}
	wg.Wait()

	var ok, bad []model.ProbeResult
	untested := 0
	inTok, outTok := 0, 0
	for i := range chat {
		if !done[i] {
			untested++
			continue
		}
		inTok += results[i].InTokens
		outTok += results[i].OutTokens
		if results[i].Compatible {
			ok = append(ok, results[i])
		} else {
			bad = append(bad, results[i])
		}
	}
	sort.Slice(ok, func(i, j int) bool { return ok[i].Latency < ok[j].Latency })
	var b strings.Builder
	fmt.Fprintf(&b, "🧪 Prueba real de modelos terminada 🐶: probé %d de %d modelos de chat de tu API, cada uno con una llamada real mínima (token exacto %s), no una lista.\n", len(ok)+len(bad), len(chat), model.ProbeToken)
	fmt.Fprintf(&b, "✅ Compatibles: %d\n", len(ok))
	for _, r := range ok {
		fmt.Fprintf(&b, "- %s · %.1fs · %d+%d tokens\n", r.Model, r.Latency.Seconds(), r.InTokens, r.OutTokens)
	}
	fmt.Fprintf(&b, "❌ No compatibles: %d\n", len(bad))
	for _, r := range bad {
		fmt.Fprintf(&b, "- %s · %s\n", r.Model, r.Reason)
	}
	if untested > 0 {
		fmt.Fprintf(&b, "⏱️ No probados por plazo total (%s): %d. Dime «prueba los modelos» otra vez y sigo con esos; no los doy por compatibles ni por fallados.\n", total, untested)
	}
	if len(ok) > 0 {
		fmt.Fprintf(&b, "El compatible más rápido fue %s (%.1fs). Diario actual: %s. Si quieres, dime «cambia el modelo a %s» y lo dejo puesto.", ok[0].Model, ok[0].Latency.Seconds(), a.Client.Cheap, ok[0].Model)
	}
	rep, _ := det(b.String())
	rep.Input, rep.Output = inTok, outTok
	return rep, true
}
