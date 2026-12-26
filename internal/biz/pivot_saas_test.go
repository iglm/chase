package biz

import (
	"math"
	"reflect"
	"testing"
)

func TestPivotTable(t *testing.T) {
	tbl := Table{
		Headers: []string{"region", "quarter", "sales"},
		Rows: [][]string{
			{"North", "Q1", "100"},
			{"North", "Q1", "50"},
			{"North", "Q2", "200"},
			{"South", "Q1", "80"},
			{"South", "Q3", "120"},
			{"East", "Q2", ""},
		},
	}

	t.Run("sum", func(t *testing.T) {
		got, err := PivotTable(tbl, "region", "quarter", "sales", AggSum)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := Table{
			Headers: []string{"region", "Q1", "Q2", "Q3"},
			Rows: [][]string{
				{"North", "150", "200", ""},
				{"South", "80", "", "120"},
				{"East", "", "", ""},
			},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("avg", func(t *testing.T) {
		got, err := PivotTable(tbl, "region", "quarter", "sales", AggAvg)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Rows[0][1] != "75" {
			t.Fatalf("North/Q1 avg = %q, want %q", got.Rows[0][1], "75")
		}
		if got.Rows[0][2] != "200" {
			t.Fatalf("North/Q2 avg = %q, want %q", got.Rows[0][2], "200")
		}
		if got.Rows[0][3] != "" {
			t.Fatalf("North/Q3 avg = %q, want empty", got.Rows[0][3])
		}
	})

	t.Run("min and max", func(t *testing.T) {
		minTbl, err := PivotTable(tbl, "region", "quarter", "sales", AggMin)
		if err != nil {
			t.Fatalf("min error: %v", err)
		}
		if minTbl.Rows[0][1] != "50" {
			t.Fatalf("North/Q1 min = %q, want %q", minTbl.Rows[0][1], "50")
		}
		maxTbl, err := PivotTable(tbl, "region", "quarter", "sales", AggMax)
		if err != nil {
			t.Fatalf("max error: %v", err)
		}
		if maxTbl.Rows[0][1] != "100" {
			t.Fatalf("North/Q1 max = %q, want %q", maxTbl.Rows[0][1], "100")
		}
	})

	t.Run("count column ignores empty", func(t *testing.T) {
		got, err := PivotTable(tbl, "region", "quarter", "sales", AggCount)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := Table{
			Headers: []string{"region", "Q1", "Q2", "Q3"},
			Rows: [][]string{
				{"North", "2", "1", "0"},
				{"South", "1", "0", "1"},
				{"East", "0", "0", "0"},
			},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got %+v, want %+v", got, want)
		}
	})

	t.Run("count star counts all rows", func(t *testing.T) {
		got, err := PivotTable(tbl, "region", "quarter", "*", AggCount)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Rows[2][2] != "1" {
			t.Fatalf("East/Q2 count(*) = %q, want %q", got.Rows[2][2], "1")
		}
	})

	t.Run("count empty valCol counts all rows", func(t *testing.T) {
		got, err := PivotTable(tbl, "region", "quarter", "", AggCount)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Rows[2][2] != "1" {
			t.Fatalf("East/Q2 count('') = %q, want %q", got.Rows[2][2], "1")
		}
	})

	t.Run("case insensitive headers and normalized agg", func(t *testing.T) {
		got, err := PivotTable(tbl, "REGION", "Quarter", "Sales", AggFunc(" SUM "))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Headers[0] != "region" || got.Rows[0][1] != "150" {
			t.Fatalf("unexpected result: %+v", got)
		}
	})

	t.Run("empty table", func(t *testing.T) {
		empty := Table{Headers: []string{"r", "c", "v"}}
		got, err := PivotTable(empty, "r", "c", "v", AggSum)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !reflect.DeepEqual(got.Headers, []string{"r"}) || len(got.Rows) != 0 {
			t.Fatalf("unexpected empty pivot: %+v", got)
		}
	})

	t.Run("errors", func(t *testing.T) {
		if _, err := PivotTable(tbl, "missing", "quarter", "sales", AggSum); err == nil {
			t.Error("expected error for missing rowCol")
		}
		if _, err := PivotTable(tbl, "region", "missing", "sales", AggSum); err == nil {
			t.Error("expected error for missing colCol")
		}
		if _, err := PivotTable(tbl, "region", "quarter", "missing", AggSum); err == nil {
			t.Error("expected error for missing valCol")
		}
		if _, err := PivotTable(tbl, "region", "quarter", "sales", AggFunc("median")); err == nil {
			t.Error("expected error for unsupported agg")
		}
		bad := Table{
			Headers: []string{"r", "c", "v"},
			Rows:    [][]string{{"A", "X", "not-a-number"}},
		}
		if _, err := PivotTable(bad, "r", "c", "v", AggSum); err == nil {
			t.Error("expected error for invalid numeric value")
		}
	})
}

func TestSaaSRetention(t *testing.T) {
	almostEqual := func(a, b float64) bool {
		return math.Abs(a-b) < 1e-9
	}

	t.Run("typical expansion", func(t *testing.T) {
		got, err := SaaSRetention(10000, 2500, 500, 1000)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !almostEqual(got.NRR, 110) {
			t.Errorf("NRR = %v, want 110", got.NRR)
		}
		if !almostEqual(got.GRR, 85) {
			t.Errorf("GRR = %v, want 85", got.GRR)
		}
		if !almostEqual(got.ChurnRate, 10) {
			t.Errorf("ChurnRate = %v, want 10", got.ChurnRate)
		}
	})

	t.Run("flat retention", func(t *testing.T) {
		got, err := SaaSRetention(5000, 0, 0, 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.NRR != 100 || got.GRR != 100 || got.ChurnRate != 0 {
			t.Fatalf("got %+v, want NRR=100 GRR=100 ChurnRate=0", got)
		}
	})

	t.Run("grr clamped at zero", func(t *testing.T) {
		got, err := SaaSRetention(100, 20, 60, 50)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.GRR != 0 {
			t.Errorf("GRR = %v, want 0", got.GRR)
		}
		if !almostEqual(got.NRR, 10) {
			t.Errorf("NRR = %v, want 10", got.NRR)
		}
		if !almostEqual(got.ChurnRate, 50) {
			t.Errorf("ChurnRate = %v, want 50", got.ChurnRate)
		}
	})

	t.Run("errors", func(t *testing.T) {
		cases := []struct {
			name                              string
			start, expansion, contraction, ch float64
		}{
			{"zero start", 0, 0, 0, 0},
			{"negative start", -100, 0, 0, 0},
			{"negative expansion", 100, -1, 0, 0},
			{"negative contraction", 100, 0, -1, 0},
			{"negative churn", 100, 0, 0, -1},
			{"nan start", math.NaN(), 0, 0, 0},
			{"inf churn", 100, 0, 0, math.Inf(1)},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := SaaSRetention(tc.start, tc.expansion, tc.contraction, tc.ch); err == nil {
					t.Errorf("expected error for %s", tc.name)
				}
			})
		}
	})
}
