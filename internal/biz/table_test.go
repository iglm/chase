package biz

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestParseTableCSV(t *testing.T) {
	csvData := "Región,Producto,Monto\nNorte,Café,1.250,50\nSur,Té\n"
	// Nota: con coma como separador, 1.250,50 sin comillas se parte en dos campos.
	// Usamos punto y coma para probar valores decimales y relleno de filas cortas.
	semi := "Región;Producto;Monto\nNorte;Café;$1.250,50\nSur;Té\n"
	tbl, err := ParseTableCSV(strings.NewReader(semi))
	if err != nil {
		t.Fatalf("ParseTableCSV error inesperado: %v", err)
	}
	wantHeaders := []string{"Región", "Producto", "Monto"}
	if !reflect.DeepEqual(tbl.Headers, wantHeaders) {
		t.Fatalf("headers = %v, quiero %v", tbl.Headers, wantHeaders)
	}
	wantRows := [][]string{
		{"Norte", "Café", "$1.250,50"},
		{"Sur", "Té", ""},
	}
	if !reflect.DeepEqual(tbl.Rows, wantRows) {
		t.Fatalf("rows = %v, quiero %v", tbl.Rows, wantRows)
	}

	if got := tbl.ColumnIndex("region"); got != 0 {
		t.Fatalf("ColumnIndex(region) = %d, quiero 0", got)
	}
	if got := tbl.ColumnIndex("MONTO"); got != 2 {
		t.Fatalf("ColumnIndex(MONTO) = %d, quiero 2", got)
	}
	if got := tbl.ColumnIndex("no_existe"); got != -1 {
		t.Fatalf("ColumnIndex(no_existe) = %d, quiero -1", got)
	}

	if _, err := ParseTableCSV(strings.NewReader("   ")); err == nil {
		t.Fatalf("esperaba error para CSV vacío")
	}
	if _, err := ParseTableCSV(strings.NewReader("A,,C\n1,2,3\n")); err == nil {
		t.Fatalf("esperaba error para encabezado vacío")
	}
	_ = csvData
}

func TestGroupByMultiColumnAndAllAggs(t *testing.T) {
	tbl := Table{
		Headers: []string{"region", "categoria", "monto", "nota"},
		Rows: [][]string{
			{"Norte", "A", "10", "ok"},
			{"Norte", "A", "20", ""},
			{"Norte", "A", "30", "vip"},
			{"Norte", "B", "9.500", "ok"},
			{"Sur", "A", "", ""},
		},
	}

	got, err := tbl.GroupBy(
		[]string{"region", "categoria"},
		[]Agg{
			{Column: "monto", Func: AggSum},
			{Column: "monto", Func: AggAvg},
			{Column: "monto", Func: AggMin},
			{Column: "monto", Func: AggMax},
			{Column: "*", Func: AggCount, Alias: "filas"},
			{Column: "nota", Func: AggCount, Alias: "notas"},
		},
	)
	if err != nil {
		t.Fatalf("GroupBy error inesperado: %v", err)
	}

	wantHeaders := []string{"region", "categoria", "sum_monto", "avg_monto", "min_monto", "max_monto", "filas", "notas"}
	if !reflect.DeepEqual(got.Headers, wantHeaders) {
		t.Fatalf("headers = %v, quiero %v", got.Headers, wantHeaders)
	}
	wantRows := [][]string{
		{"Norte", "A", "60", "20", "10", "30", "3", "2"},
		{"Norte", "B", "9500", "9500", "9500", "9500", "1", "1"},
		{"Sur", "A", "", "", "", "", "1", "0"},
	}
	if !reflect.DeepEqual(got.Rows, wantRows) {
		t.Fatalf("rows = %v, quiero %v", got.Rows, wantRows)
	}
}

func TestGroupByGlobalAndKeyCollisionSafety(t *testing.T) {
	tbl := Table{
		Headers: []string{"k1", "k2", "v"},
		Rows: [][]string{
			{"a:1", "b", "10"},
			{"a", "1;b", "20"},
			{"a:1", "b", "5"},
		},
	}

	global, err := tbl.GroupBy(nil, []Agg{
		{Column: "", Func: AggCount},
		{Column: "v", Func: AggSum},
	})
	if err != nil {
		t.Fatalf("GroupBy global error: %v", err)
	}
	wantGlobal := [][]string{{"3", "35"}}
	if !reflect.DeepEqual(global.Rows, wantGlobal) {
		t.Fatalf("global rows = %v, quiero %v", global.Rows, wantGlobal)
	}

	byKeys, err := tbl.GroupBy([]string{"k1", "k2"}, []Agg{{Column: "v", Func: AggSum}})
	if err != nil {
		t.Fatalf("GroupBy keys error: %v", err)
	}
	wantByKeys := [][]string{
		{"a:1", "b", "15"},
		{"a", "1;b", "20"},
	}
	if !reflect.DeepEqual(byKeys.Rows, wantByKeys) {
		t.Fatalf("keyed rows = %v, quiero %v", byKeys.Rows, wantByKeys)
	}

	emptyTbl := Table{Headers: []string{"k1", "v"}}
	emptyRes, err := emptyTbl.GroupBy([]string{"k1"}, []Agg{{Column: "v", Func: AggSum}})
	if err != nil {
		t.Fatalf("GroupBy empty error: %v", err)
	}
	if len(emptyRes.Rows) != 0 {
		t.Fatalf("esperaba 0 filas, obtuve %v", emptyRes.Rows)
	}
}

func TestGroupByErrors(t *testing.T) {
	tbl := Table{
		Headers: []string{"cat", "val"},
		Rows:    [][]string{{"A", "no-num"}},
	}
	if _, err := tbl.GroupBy(nil, nil); err == nil {
		t.Fatalf("esperaba error sin groupCols ni aggs")
	}
	if _, err := tbl.GroupBy([]string{"missing"}, []Agg{{Func: AggCount}}); err == nil {
		t.Fatalf("esperaba error por columna de agrupación inexistente")
	}
	if _, err := tbl.GroupBy([]string{"cat"}, []Agg{{Column: "missing", Func: AggSum}}); err == nil {
		t.Fatalf("esperaba error por columna de agregación inexistente")
	}
	if _, err := tbl.GroupBy([]string{"cat"}, []Agg{{Column: "val", Func: AggFunc("median")}}); err == nil {
		t.Fatalf("esperaba error por función no soportada")
	}
	if _, err := tbl.GroupBy([]string{"cat"}, []Agg{{Column: "val", Func: AggSum}}); err == nil {
		t.Fatalf("esperaba error por valor numérico inválido")
	}
}

func TestInnerJoinAndLeftJoin(t *testing.T) {
	orders := Table{
		Headers: []string{"order_id", "customer_id", "name"},
		Rows: [][]string{
			{"1", "C1", "Pedido 1"},
			{"2", "C1", "Pedido 2"},
			{"3", "C2", "Pedido 3"},
			{"4", "C9", "Sin cliente"},
		},
	}
	customers := Table{
		Headers: []string{"id", "name", "tier"},
		Rows: [][]string{
			{"C1", "Ana", "gold"},
			{"C2", "Luis", "silver"},
			{"C2", "Luis Dup", "vip"},
		},
	}

	inner, err := orders.InnerJoin(customers, "customer_id", "id")
	if err != nil {
		t.Fatalf("InnerJoin error: %v", err)
	}
	wantHeaders := []string{"order_id", "customer_id", "name", "name_right", "tier"}
	if !reflect.DeepEqual(inner.Headers, wantHeaders) {
		t.Fatalf("inner headers = %v, quiero %v", inner.Headers, wantHeaders)
	}
	wantInner := [][]string{
		{"1", "C1", "Pedido 1", "Ana", "gold"},
		{"2", "C1", "Pedido 2", "Ana", "gold"},
		{"3", "C2", "Pedido 3", "Luis", "silver"},
		{"3", "C2", "Pedido 3", "Luis Dup", "vip"},
	}
	if !reflect.DeepEqual(inner.Rows, wantInner) {
		t.Fatalf("inner rows = %v, quiero %v", inner.Rows, wantInner)
	}

	left, err := orders.LeftJoin(customers, "customer_id", "id")
	if err != nil {
		t.Fatalf("LeftJoin error: %v", err)
	}
	wantLeft := append(wantInner, []string{"4", "C9", "Sin cliente", "", ""})
	if !reflect.DeepEqual(left.Rows, wantLeft) {
		t.Fatalf("left rows = %v, quiero %v", left.Rows, wantLeft)
	}

	if _, err := orders.InnerJoin(customers, "nope", "id"); err == nil {
		t.Fatalf("esperaba error por clave izquierda inexistente")
	}
	if _, err := orders.LeftJoin(customers, "customer_id", "nope"); err == nil {
		t.Fatalf("esperaba error por clave derecha inexistente")
	}
}

func TestCohortRetentionCSVAndTable(t *testing.T) {
	// Encabezados en español y orden invertido (fecha, cliente) + filas inválidas + cruce de año.
	csvData := strings.Join([]string{
		"Fecha,Cliente",
		"2025-11-05,Ana",
		"2025-11-20,Ana", // mismo mes: no debe duplicar tamaño
		"2025-11-12,Luis",
		"15/12/2025,Ana",
		"2025-12-03,Marta",
		"2026-01-10,Ana",
		"2026-01-18,Marta",
		"fecha-mala,Pedro",
		"2026-01-01,",
	}, "\n")

	res, skipped, err := CohortRetentionCSV(strings.NewReader(csvData))
	if err != nil {
		t.Fatalf("CohortRetentionCSV error: %v", err)
	}
	if skipped != 2 {
		t.Fatalf("skipped = %d, quiero 2", skipped)
	}
	if res.MaxPeriod != 2 {
		t.Fatalf("MaxPeriod = %d, quiero 2", res.MaxPeriod)
	}
	if len(res.Rows) != 2 {
		t.Fatalf("len(Rows) = %d, quiero 2", len(res.Rows))
	}

	// Cohorte 2025-11: Ana, Luis (size=2) -> m0: 2 (100%), m1: 1 (50%), m2: 1 (50%)
	c0 := res.Rows[0]
	if c0.Cohort != "2025-11" || c0.Size != 2 || !reflect.DeepEqual(c0.Counts, []int{2, 1, 1}) {
		t.Fatalf("cohorte 0 inesperada: %+v", c0)
	}
	if math.Abs(c0.Retention[0]-100) > 1e-9 || math.Abs(c0.Retention[1]-50) > 1e-9 || math.Abs(c0.Retention[2]-50) > 1e-9 {
		t.Fatalf("retención cohorte 0 inesperada: %v", c0.Retention)
	}

	// Cohorte 2025-12: Marta (size=1) -> m0: 1 (100%), m1: 1 (100%)
	c1 := res.Rows[1]
	if c1.Cohort != "2025-12" || c1.Size != 1 || !reflect.DeepEqual(c1.Counts, []int{1, 1}) {
		t.Fatalf("cohorte 1 inesperada: %+v", c1)
	}

	asTable := res.ToTable()
	wantHeaders := []string{"cohort", "size", "m0", "m1", "m2"}
	if !reflect.DeepEqual(asTable.Headers, wantHeaders) {
		t.Fatalf("ToTable headers = %v, quiero %v", asTable.Headers, wantHeaders)
	}
	wantRows := [][]string{
		{"2025-11", "2", "100.0", "50.0", "50.0"},
		{"2025-12", "1", "100.0", "100.0", ""},
	}
	if !reflect.DeepEqual(asTable.Rows, wantRows) {
		t.Fatalf("ToTable rows = %v, quiero %v", asTable.Rows, wantRows)
	}
}

func TestCohortRetentionNoHeaderAndErrors(t *testing.T) {
	csvNoHeader := "u1,2026-01-01\nu1,2026-02-01\n"
	res, skipped, err := CohortRetentionCSV(strings.NewReader(csvNoHeader))
	if err != nil || skipped != 0 || len(res.Rows) != 1 || res.Rows[0].Cohort != "2026-01" {
		t.Fatalf("CohortRetentionCSV sin encabezado inesperado: res=%+v skipped=%d err=%v", res, skipped, err)
	}

	if _, _, err := CohortRetentionCSV(strings.NewReader("cliente,fecha\nana,bad\n")); err == nil {
		t.Fatalf("esperaba error sin filas válidas")
	}
	if _, _, err := CohortRetention(Table{Headers: []string{"a", "b"}}, "cliente", "b"); err == nil {
		t.Fatalf("esperaba error por columna cliente inexistente")
	}
	if _, _, err := CohortRetention(Table{Headers: []string{"a", "b"}}, "a", "fecha"); err == nil {
		t.Fatalf("esperaba error por columna fecha inexistente")
	}
}
