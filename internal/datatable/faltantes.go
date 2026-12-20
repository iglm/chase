package datatable

// Faltantes portados del paquete tabla de la oleada 1 (0.28): era
// lo único que datatable no traía. El resto de tabla (lectura
// CSV/JSON, filtrar/ordenar/agrupar/pivotar/cruzar, describir una
// columna) ya vivía aquí con reglas colombianas y límites, así
// que tabla no entra como segundo motor: se descarta por
// duplicado y solo se porta esto, adaptado a Value/KindNull.
// Todas las operaciones devuelven tabla nueva; la original no
// se toca.

import "fmt"

// ContarFaltantes devuelve, por columna, cuántos valores faltan
// (KindNull), en orden de columna.
func (t *Table) ContarFaltantes() map[string]int {
	conteo := make(map[string]int, len(t.Columns))
	for j, c := range t.Columns {
		n := 0
		for _, fila := range t.Rows {
			if j < len(fila) && fila[j].Kind == KindNull {
				n++
			}
		}
		conteo[c.Name] = n
	}
	return conteo
}

// TieneFaltantes indica si una columna tiene algún valor faltante.
func (t *Table) TieneFaltantes(columna string) (bool, error) {
	idx, err := t.ColumnIndex(columna)
	if err != nil {
		return false, err
	}
	for _, fila := range t.Rows {
		if fila[idx].Kind == KindNull {
			return true, nil
		}
	}
	return false, nil
}

// Rellenar devuelve una tabla donde los faltantes de la columna
// se reemplazan por el valor dado (que no puede ser faltante).
func (t *Table) Rellenar(columna string, valor Value) (*Table, error) {
	idx, err := t.ColumnIndex(columna)
	if err != nil {
		return nil, err
	}
	if valor.Kind == KindNull {
		return nil, fmt.Errorf("%w: el valor de relleno no puede ser faltante", ErrInvalid)
	}
	copia := t.Clone()
	for i := range copia.Rows {
		if copia.Rows[i][idx].Kind == KindNull {
			copia.Rows[i][idx] = valor
		}
	}
	copia.recomputeKinds()
	return copia, nil
}

// RellenarConMedia rellena los faltantes de una columna numérica
// con la media de sus valores presentes.
func (t *Table) RellenarConMedia(columna string) (*Table, error) {
	vals, _, _, err := t.numericColumn(columna)
	if err != nil {
		return nil, err
	}
	if len(vals) == 0 {
		return nil, fmt.Errorf("%w: la columna %q no tiene valores para calcular la media", ErrNoData, columna)
	}
	suma := 0.0
	for _, v := range vals {
		suma += v
	}
	return t.Rellenar(columna, Number(suma/float64(len(vals))))
}

// DescartarFaltantes devuelve las filas sin faltantes en las
// columnas indicadas; sin columnas, descarta cualquier fila con
// algún faltante.
func (t *Table) DescartarFaltantes(columnas ...string) (*Table, error) {
	if err := t.check(); err != nil {
		return nil, err
	}
	var cols []int
	if len(columnas) == 0 {
		for j := range t.Columns {
			cols = append(cols, j)
		}
	} else {
		for _, c := range columnas {
			idx, err := t.ColumnIndex(c)
			if err != nil {
				return nil, err
			}
			cols = append(cols, idx)
		}
	}
	copia := t.Clone()
	copia.Rows = nil
	for _, fila := range t.Rows {
		completa := true
		for _, j := range cols {
			if fila[j].Kind == KindNull {
				completa = false
				break
			}
		}
		if completa {
			copia.Rows = append(copia.Rows, append([]Value(nil), fila...))
		}
	}
	copia.recomputeKinds()
	return copia, nil
}

// DescribirColumnas resume cada columna numérica en orden de
// columna (la Describir de tabla; Describe ya resumía una sola).
// Las columnas sin valores numéricos se omiten, no se inventan.
func (t *Table) DescribirColumnas() []*Stats {
	var out []*Stats
	for _, c := range t.Columns {
		if st, err := t.Describe(c.Name); err == nil {
			out = append(out, st)
		}
	}
	return out
}
