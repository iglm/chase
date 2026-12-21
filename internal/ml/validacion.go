package ml

import "sort"

// Validación cruzada (capacidad 39). Pliegues deterministas con semilla;
// sin barajar, pliegues contiguos como KFold(shuffle=False) de sklearn.

// Pliegue es una partición entrenamiento/prueba por índices.
type Pliegue struct {
	Entrenamiento []int
	Prueba        []int
}

func plieguesDesdeOrden(orden []int, k int) []Pliegue {
	n := len(orden)
	pliegues := make([]Pliegue, k)
	base, resto := n/k, n%k
	inicio := 0
	for f := 0; f < k; f++ {
		tam := base
		if f < resto {
			tam++
		}
		prueba := append([]int(nil), orden[inicio:inicio+tam]...)
		enPrueba := make([]bool, n)
		for _, i := range prueba {
			enPrueba[i] = true
		}
		var ent []int
		for i := 0; i < n; i++ {
			if !enPrueba[i] {
				ent = append(ent, i)
			}
		}
		sort.Ints(prueba)
		pliegues[f] = Pliegue{Entrenamiento: ent, Prueba: prueba}
		inicio += tam
	}
	return pliegues
}

// KFold reparte n índices en k pliegues; barajar con semilla si se pide.
func KFold(n, k int, barajar bool, semilla int64) ([]Pliegue, error) {
	if k < 2 || k > n {
		return nil, errf("k=%d fuera de [2,%d]", k, n)
	}
	orden := make([]int, n)
	for i := range orden {
		orden[i] = i
	}
	if barajar {
		nuevoRNG(semilla).shuffle(orden)
	}
	return plieguesDesdeOrden(orden, k), nil
}

// KFoldEstratificado conserva la proporción de clases por pliegue:
// baraja dentro de cada clase (en orden de clase) y reparte por turno.
func KFoldEstratificado(y []int, k int, barajar bool, semilla int64) ([]Pliegue, error) {
	n := len(y)
	if k < 2 || k > n {
		return nil, errf("k=%d fuera de [2,%d]", k, n)
	}
	cs, _ := clases(y)
	r := nuevoRNG(semilla)
	pruebas := make([][]int, k)
	for _, c := range cs {
		var idx []int
		for i, v := range y {
			if v == c {
				idx = append(idx, i)
			}
		}
		if len(idx) < k {
			return nil, errf("clase %d con %d muestras, menos que k=%d", c, len(idx), k)
		}
		if barajar {
			r.shuffle(idx)
		}
		for t, i := range idx {
			pruebas[t%k] = append(pruebas[t%k], i)
		}
	}
	pliegues := make([]Pliegue, k)
	for f := 0; f < k; f++ {
		enPrueba := make([]bool, n)
		for _, i := range pruebas[f] {
			enPrueba[i] = true
		}
		var ent []int
		for i := 0; i < n; i++ {
			if !enPrueba[i] {
				ent = append(ent, i)
			}
		}
		prueba := append([]int(nil), pruebas[f]...)
		sort.Ints(prueba)
		pliegues[f] = Pliegue{Entrenamiento: ent, Prueba: prueba}
	}
	return pliegues, nil
}

// PuntuadorCV evalúa un pliegue: entrena con idxEntrenamiento y devuelve
// la métrica en idxPrueba. El paquete no impone modelo ni métrica.
type PuntuadorCV func(idxEntrenamiento, idxPrueba []int) (float64, error)

// ValidacionCruzada aplica el puntuador a cada pliegue.
func ValidacionCruzada(pliegues []Pliegue, puntuar PuntuadorCV) ([]float64, error) {
	if len(pliegues) == 0 || puntuar == nil {
		return nil, errf("sin pliegues o sin puntuador")
	}
	out := make([]float64, len(pliegues))
	for i, p := range pliegues {
		v, err := puntuar(p.Entrenamiento, p.Prueba)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// DivisionEntrenamientoPrueba: fracción de prueba barajada con semilla,
// estratificada si y no es nil.
func DivisionEntrenamientoPrueba(n int, fraccionPrueba float64, y []int, semilla int64) (ent, prueba []int, err error) {
	if n < 2 || fraccionPrueba <= 0 || fraccionPrueba >= 1 {
		return nil, nil, errf("n o fracción inválidos")
	}
	r := nuevoRNG(semilla)
	enPrueba := make([]bool, n)
	if y == nil {
		orden := make([]int, n)
		for i := range orden {
			orden[i] = i
		}
		r.shuffle(orden)
		nt := int(fraccionPrueba*float64(n) + 0.5)
		if nt < 1 {
			nt = 1
		}
		if nt > n-1 {
			nt = n - 1
		}
		for _, i := range orden[:nt] {
			enPrueba[i] = true
		}
	} else {
		if len(y) != n {
			return nil, nil, errf("y no coincide con n")
		}
		cs, _ := clases(y)
		for _, c := range cs {
			var idx []int
			for i, v := range y {
				if v == c {
					idx = append(idx, i)
				}
			}
			r.shuffle(idx)
			nt := int(fraccionPrueba*float64(len(idx)) + 0.5)
			if len(idx) > 1 {
				if nt < 1 {
					nt = 1
				}
				if nt > len(idx)-1 {
					nt = len(idx) - 1
				}
			} else {
				nt = 0
			}
			for _, i := range idx[:nt] {
				enPrueba[i] = true
			}
		}
	}
	for i := 0; i < n; i++ {
		if enPrueba[i] {
			prueba = append(prueba, i)
		} else {
			ent = append(ent, i)
		}
	}
	return ent, prueba, nil
}
