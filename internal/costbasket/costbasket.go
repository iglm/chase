// Package costbasket measures cost per successful task on a fixed basket.
package costbasket

import "sort"

type Result struct {
	Task    string
	Success bool
	Tokens  int
	Millis  int64
}

type Report struct {
	Tasks, Successes  int
	FailureRate       float64
	CostPerSuccess    float64 // tokens including failures and retries
	P50Millis, P95Millis int64
}

func Measure(results []Result) Report {
	var r Report
	r.Tasks = len(results)
	total := 0
	var lat []int64
	for _, x := range results {
		total += x.Tokens
		lat = append(lat, x.Millis)
		if x.Success {
			r.Successes++
		}
	}
	if r.Tasks > 0 {
		r.FailureRate = float64(r.Tasks-r.Successes) / float64(r.Tasks)
	}
	if r.Successes > 0 {
		r.CostPerSuccess = float64(total) / float64(r.Successes)
	}
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	if len(lat) > 0 {
		r.P50Millis = lat[len(lat)/2]
		r.P95Millis = lat[min(len(lat)-1, len(lat)*95/100)]
	}
	return r
}

// Basket is the fixed task set compared across versions.
var Basket = []string{"calculo-compuesto", "documento-cifra", "excel-total", "seguimiento", "busqueda-actual", "integridad-rechazo", "offline-autoprueba", "conversacion-natural"}
