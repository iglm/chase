package memory

// Banco recall@k (frente 4): la memoria se mide, no se presume.
// Un caso es una consulta tal como la haría el dueño (paráfrasis,
// sin acentos, con sinónimos) y el fragmento que debe aparecer
// entre los primeros k. EvaluarRecall devuelve la fracción de
// aciertos y los casos fallidos con nombre, para que una caída
// de recall se vea en el test y no en producción.

import "strings"

// CasoRecall es una consulta del banco con su fragmento esperado.
// Esperado se busca como subcadena (sin acentos ni mayúsculas) en
// el texto de los snippets devueltos; Path, si viene, exige
// además esa ruta exacta.
type CasoRecall struct {
	Consulta string
	Esperado string
	Path     string
}

// ResultadoRecall resume una corrida del banco.
type ResultadoRecall struct {
	K        int
	Total    int
	Aciertos int
	Recall   float64  // Aciertos/Total en [0,1]
	Fallos   []string // consultas que no trajeron lo esperado en top-k
}

// EvaluarRecall corre el banco contra Search (primera mano; la
// cuarentena nunca cuenta como recuerdo). maxBytes amplio para
// medir ranking, no presupuesto.
func EvaluarRecall(s *Store, casos []CasoRecall, k int) ResultadoRecall {
	if k <= 0 {
		k = 5
	}
	res := ResultadoRecall{K: k, Total: len(casos)}
	for _, c := range casos {
		got := s.Search(c.Consulta, 100000)
		if len(got) > k {
			got = got[:k]
		}
		ok := false
		for _, sn := range got {
			if c.Path != "" && sn.Path != c.Path {
				continue
			}
			if strings.Contains(foldRecall(sn.Text), foldRecall(c.Esperado)) {
				ok = true
				break
			}
		}
		if ok {
			res.Aciertos++
		} else {
			res.Fallos = append(res.Fallos, c.Consulta)
		}
	}
	if res.Total > 0 {
		res.Recall = float64(res.Aciertos) / float64(res.Total)
	}
	return res
}

func foldRecall(s string) string {
	return accentFold.Replace(strings.ToLower(s))
}
