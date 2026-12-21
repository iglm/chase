// Package skillcatalog: catálogo seleccionable de skills de Chase,
// inspirado en el index.json de google/skills (Apache-2.0): el
// catálogo se consulta bajo demanda y solo la skill elegida se
// carga, para no pagar contexto por skills que no se usan.
package skillcatalog

import (
	_ "embed"
	"encoding/json"
	"sort"
	"strings"
)

//go:embed index.json
var indexJSON []byte

type Skill struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	Category      string `json:"category"`
	RequiresCloud string `json:"requires_cloud"`
	Entrypoint    string `json:"entrypoint"`
}

type Index struct {
	Generator string  `json:"generator"`
	Skills    []Skill `json:"skills"`
}

func Load() (Index, error) {
	var idx Index
	err := json.Unmarshal(indexJSON, &idx)
	sort.Slice(idx.Skills, func(i, j int) bool { return idx.Skills[i].Name < idx.Skills[j].Name })
	return idx, err
}

// Search filtra por términos (todos deben aparecer), sin cargar
// ninguna skill: solo nombre y descripción del catálogo.
func Search(idx Index, query string) []Skill {
	terms := strings.Fields(strings.ToLower(query))
	var out []Skill
	for _, s := range idx.Skills {
		hay := strings.ToLower(s.Name + " " + s.Description + " " + s.Category)
		ok := true
		for _, t := range terms {
			if !strings.Contains(hay, t) {
				ok = false
			}
		}
		if ok {
			out = append(out, s)
		}
	}
	return out
}

// LocalOnly devuelve las skills que no exigen nube: el núcleo de
// Chase funciona sin Google Cloud ni ninguna cuenta.
func LocalOnly(idx Index) []Skill {
	var out []Skill
	for _, s := range idx.Skills {
		if s.RequiresCloud == "no" {
			out = append(out, s)
		}
	}
	return out
}
