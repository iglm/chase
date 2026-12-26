package trading

import (
	"math"
	"testing"
)

func TestBootstrapDrawdownValidation(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		returns []float64
		runs    int
	}{
		{name: "empty returns", returns: nil, runs: 100},
		{name: "zero runs", returns: []float64{0.01, -0.01}, runs: 0},
		{name: "negative runs", returns: []float64{0.01, -0.01}, runs: -5},
		{name: "nan return", returns: []float64{0.01, math.NaN()}, runs: 10},
		{name: "inf return", returns: []float64{math.Inf(1), 0.01}, runs: 10},
		{name: "return below -1", returns: []float64{0.01, -1.01}, runs: 10},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := BootstrapDrawdown(tc.returns, tc.runs, 42); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestBootstrapDrawdownDeterministic(t *testing.T) {
	t.Parallel()

	returns := []float64{0.05, -0.03, 0.02, -0.06, 0.04, 0.01, -0.02, 0.03}
	a, err := BootstrapDrawdown(returns, 500, 12345)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	b, err := BootstrapDrawdown(returns, 500, 12345)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a != b {
		t.Fatalf("expected deterministic identical results: got %+v vs %+v", a, b)
	}
	if a.Runs != 500 || a.Seed != 12345 {
		t.Fatalf("unexpected metadata: %+v", a)
	}
	if !(0 <= a.MedianDD && a.MedianDD <= a.P95DD && a.P95DD <= a.WorstDD && a.WorstDD <= 1) {
		t.Fatalf("expected 0 <= MedianDD <= P95DD <= WorstDD <= 1, got %+v", a)
	}
}

func TestBootstrapDrawdownKnownCases(t *testing.T) {
	t.Parallel()

	t.Run("all positive returns have zero drawdown", func(t *testing.T) {
		t.Parallel()
		res, err := BootstrapDrawdown([]float64{0.01, 0.02, 0.05}, 200, 7)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.MedianDD != 0 || res.P95DD != 0 || res.WorstDD != 0 {
			t.Fatalf("expected zero drawdown for all-positive returns, got %+v", res)
		}
	})

	t.Run("constant negative return has exact compounded drawdown", func(t *testing.T) {
		t.Parallel()
		res, err := BootstrapDrawdown([]float64{-0.10, -0.10, -0.10}, 100, 99)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := 1.0 - math.Pow(0.90, 3)
		for name, got := range map[string]float64{
			"MedianDD": res.MedianDD,
			"P95DD":    res.P95DD,
			"WorstDD":  res.WorstDD,
		} {
			if math.Abs(got-want) > 1e-12 {
				t.Fatalf("%s = %.15f, want %.15f", name, got, want)
			}
		}
	})

	t.Run("total loss return allowed and yields 1.0 drawdown", func(t *testing.T) {
		t.Parallel()
		res, err := BootstrapDrawdown([]float64{-1.0}, 50, 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.MedianDD != 1 || res.P95DD != 1 || res.WorstDD != 1 {
			t.Fatalf("expected 1.0 drawdown for -1.0 return, got %+v", res)
		}
	})
}

func TestBootstrapDrawdownDoesNotMutateInput(t *testing.T) {
	t.Parallel()

	input := []float64{0.04, -0.02, 0.01, -0.05}
	orig := append([]float64(nil), input...)

	if _, err := BootstrapDrawdown(input, 100, 77); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i := range input {
		if input[i] != orig[i] {
			t.Fatalf("input mutated at index %d: got %v, want %v", i, input[i], orig[i])
		}
	}
}
