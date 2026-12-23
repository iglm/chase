// Package cosechap1 reúne cosechas P1 seguras del informe de
// estrellas 2026-12-23, reimplementadas en Go puro: catálogo de
// tienda (CasaOS/rustyard), grafo de memoria (graphiti), validador
// de skills (google/skills, CLI-Anything), decisiones tipadas locales
// (laya), selector de modelo local (LiteRT) y briefing concurrente
// con goroutines (muse4ai/tuios).
package cosechap1

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// --- Tienda sencilla de aplicaciones ---
type App struct {
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
	Licencia    string `json:"licencia"`
}

func CatalogoSeguro(apps []App) []App {
	var out []App
	for _, a := range apps {
		switch a.Licencia {
		case "MIT", "Apache-2.0", "BSD-3-Clause", "CC0-1.0":
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Nombre < out[j].Nombre })
	return out
}

// --- Grafo de conocimiento temporal sobre memoria ---
type Relacion struct{ Desde, Tipo, Hasta, Fecha string }

func Vecinos(relaciones []Relacion, nodo string) []Relacion {
	var out []Relacion
	for _, r := range relaciones {
		if r.Desde == nodo || r.Hasta == nodo {
			out = append(out, r)
		}
	}
	return out
}

// --- Validador de skills ---
func ValidarSkill(nombre, descripcion, licencia string) error {
	if strings.TrimSpace(nombre) == "" || strings.TrimSpace(descripcion) == "" {
		return fmt.Errorf("skill sin nombre o descripción")
	}
	switch licencia {
	case "MIT", "Apache-2.0", "BSD-3-Clause", "CC0-1.0":
		return nil
	}
	return fmt.Errorf("licencia no cosechable: %s", licencia)
}

// --- Decisiones tipadas locales (sin gastar modelo grande) ---
func DecisionSiNo(puntaje float64, umbral float64) bool { return puntaje >= umbral }

func Elegir(opciones map[string]float64) string {
	mejor, valor := "", -1e18
	for k, v := range opciones {
		if v > valor {
			mejor, valor = k, v
		}
	}
	return mejor
}

// --- Selector de modelo local según equipo ---
func ModeloLocal(ramGB int) string {
	switch {
	case ramGB >= 12:
		return "Qwen 2.5 3B o Phi-4 mini cuantizado"
	case ramGB >= 8:
		return "Llama 3.2 3B cuantizado"
	case ramGB >= 4:
		return "Gemma 3 1B cuantizado"
	default:
		return "solo herramientas locales, sin modelo"
	}
}

// --- Briefing concurrente con goroutines seguras ---
func Briefing(fuentes map[string]func() string) map[string]string {
	out := make(map[string]string, len(fuentes))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for nombre, fn := range fuentes {
		wg.Add(1)
		go func(nombre string, fn func() string) {
			defer wg.Done()
			texto := fn()
			mu.Lock()
			out[nombre] = texto
			mu.Unlock()
		}(nombre, fn)
	}
	wg.Wait()
	return out
}
