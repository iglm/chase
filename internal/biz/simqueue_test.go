package biz

import (
	"math"
	"testing"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func assertMMcClose(t *testing.T, got, want MMcResult, tol float64) {
	t.Helper()
	if got.ArrivalRate != want.ArrivalRate {
		t.Errorf("ArrivalRate = %v, want %v", got.ArrivalRate, want.ArrivalRate)
	}
	if got.ServiceRate != want.ServiceRate {
		t.Errorf("ServiceRate = %v, want %v", got.ServiceRate, want.ServiceRate)
	}
	if got.Servers != want.Servers {
		t.Errorf("Servers = %d, want %d", got.Servers, want.Servers)
	}
	if !almostEqual(got.Rho, want.Rho, tol) {
		t.Errorf("Rho = %.12f, want %.12f", got.Rho, want.Rho)
	}
	if !almostEqual(got.WaitProb, want.WaitProb, tol) {
		t.Errorf("WaitProb = %.12f, want %.12f", got.WaitProb, want.WaitProb)
	}
	if !almostEqual(got.Lq, want.Lq, tol) {
		t.Errorf("Lq = %.12f, want %.12f", got.Lq, want.Lq)
	}
	if !almostEqual(got.Ls, want.Ls, tol) {
		t.Errorf("Ls = %.12f, want %.12f", got.Ls, want.Ls)
	}
	if !almostEqual(got.Wq, want.Wq, tol) {
		t.Errorf("Wq = %.12f, want %.12f", got.Wq, want.Wq)
	}
	if !almostEqual(got.Ws, want.Ws, tol) {
		t.Errorf("Ws = %.12f, want %.12f", got.Ws, want.Ws)
	}
}

func TestAnalyzeMMc_MM1Analytical(t *testing.T) {
	const tol = 1e-12

	tests := []struct {
		name string
		want MMcResult
	}{
		{
			name: "rho_0.5",
			want: MMcResult{
				ArrivalRate: 2,
				ServiceRate: 4,
				Servers:     1,
				Rho:         0.5,
				WaitProb:    0.5,
				Lq:          0.5,
				Ls:          1.0,
				Wq:          0.25,
				Ws:          0.5,
			},
		},
		{
			name: "rho_0.8",
			want: MMcResult{
				ArrivalRate: 8,
				ServiceRate: 10,
				Servers:     1,
				Rho:         0.8,
				WaitProb:    0.8,
				Lq:          3.2,
				Ls:          4.0,
				Wq:          0.4,
				Ws:          0.5,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := AnalyzeMMc(tc.want.ArrivalRate, tc.want.ServiceRate, tc.want.Servers)
			if err != nil {
				t.Fatalf("AnalyzeMMc error inesperado: %v", err)
			}
			assertMMcClose(t, got, tc.want, tol)
		})
	}
}

func TestAnalyzeMMc_MM2Analytical(t *testing.T) {
	const tol = 1e-12

	tests := []struct {
		name string
		want MMcResult
	}{
		{
			name: "lambda_3_mu_2_c_2",
			want: MMcResult{
				ArrivalRate: 3,
				ServiceRate: 2,
				Servers:     2,
				Rho:         0.75,
				WaitProb:    9.0 / 14.0,
				Lq:          27.0 / 14.0,
				Ls:          24.0 / 7.0,
				Wq:          9.0 / 14.0,
				Ws:          8.0 / 7.0,
			},
		},
		{
			name: "lambda_1_mu_1_c_2",
			want: MMcResult{
				ArrivalRate: 1,
				ServiceRate: 1,
				Servers:     2,
				Rho:         0.5,
				WaitProb:    1.0 / 3.0,
				Lq:          1.0 / 3.0,
				Ls:          4.0 / 3.0,
				Wq:          1.0 / 3.0,
				Ws:          4.0 / 3.0,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := AnalyzeMMc(tc.want.ArrivalRate, tc.want.ServiceRate, tc.want.Servers)
			if err != nil {
				t.Fatalf("AnalyzeMMc error inesperado: %v", err)
			}
			assertMMcClose(t, got, tc.want, tol)

			// Ley de Little: Ls = λ * Ws, Lq = λ * Wq
			if !almostEqual(got.Ls, got.ArrivalRate*got.Ws, tol) {
				t.Errorf("Ley de Little violada: Ls=%v != λ*Ws=%v", got.Ls, got.ArrivalRate*got.Ws)
			}
			if !almostEqual(got.Lq, got.ArrivalRate*got.Wq, tol) {
				t.Errorf("Ley de Little violada: Lq=%v != λ*Wq=%v", got.Lq, got.ArrivalRate*got.Wq)
			}
		})
	}
}

func TestAnalyzeMMc_ZeroArrivalRate(t *testing.T) {
	got, err := AnalyzeMMc(0, 5, 3)
	if err != nil {
		t.Fatalf("AnalyzeMMc(0, 5, 3) error inesperado: %v", err)
	}
	want := MMcResult{
		ArrivalRate: 0,
		ServiceRate: 5,
		Servers:     3,
		Rho:         0,
		WaitProb:    0,
		Lq:          0,
		Ls:          0,
		Wq:          0,
		Ws:          0.2,
	}
	assertMMcClose(t, got, want, 1e-12)
}

func TestAnalyzeMMc_RejectsUnstableAndInvalid(t *testing.T) {
	cases := []struct {
		name        string
		arrivalRate float64
		serviceRate float64
		servers     int
	}{
		{"mm1_rho_1", 5, 5, 1},
		{"mm1_rho_gt_1", 6, 5, 1},
		{"mm2_rho_1", 10, 5, 2},
		{"mm2_rho_gt_1", 10.1, 5, 2},
		{"neg_arrival", -1, 5, 1},
		{"nan_arrival", math.NaN(), 5, 1},
		{"inf_arrival", math.Inf(1), 5, 1},
		{"zero_service", 1, 0, 1},
		{"neg_service", 1, -2, 1},
		{"nan_service", 1, math.NaN(), 1},
		{"inf_service", 1, math.Inf(1), 1},
		{"zero_servers", 1, 5, 0},
		{"neg_servers", 1, 5, -2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := AnalyzeMMc(tc.arrivalRate, tc.serviceRate, tc.servers); err == nil {
				t.Errorf("esperaba error para (%v, %v, %d), obtuve nil", tc.arrivalRate, tc.serviceRate, tc.servers)
			}
		})
	}
}

func TestAnalyzeMMc_LargeServerCountStable(t *testing.T) {
	// c=300 desbordaría float64 con cálculo ingenuo de factorial (171! = +Inf).
	got, err := AnalyzeMMc(270, 1, 300)
	if err != nil {
		t.Fatalf("AnalyzeMMc error inesperado para c=300: %v", err)
	}
	if !almostEqual(got.Rho, 0.9, 1e-12) {
		t.Errorf("Rho = %.12f, want 0.9", got.Rho)
	}
	if math.IsNaN(got.WaitProb) || math.IsInf(got.WaitProb, 0) || got.WaitProb <= 0 || got.WaitProb >= 1 {
		t.Errorf("WaitProb fuera de rango (0, 1): %v", got.WaitProb)
	}
	if !almostEqual(got.Ls, got.ArrivalRate*got.Ws, 1e-9) {
		t.Errorf("Ley de Little violada para c=300: Ls=%v != λ*Ws=%v", got.Ls, got.ArrivalRate*got.Ws)
	}
	if !almostEqual(got.Lq, got.ArrivalRate*got.Wq, 1e-9) {
		t.Errorf("Ley de Little violada para c=300: Lq=%v != λ*Wq=%v", got.Lq, got.ArrivalRate*got.Wq)
	}
}
