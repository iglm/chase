package fastfind

import (
	"context"
	"fmt"
	"math"
	"sort"
	"time"
)

// BenchOptions controls the measurer. The defaults follow
// hyperfine's method: warmup runs that do not count, enough
// repetitions for the total measured time to mean something,
// and variation reported instead of a single lucky number.
type BenchOptions struct {
	Warmup   int           // uncounted runs first (default 1)
	MinRuns  int           // minimum counted runs (default 5)
	MaxRuns  int           // hard cap (default 50)
	MinTotal time.Duration // keep running until this much measured time (default 300ms)
}

// BenchResult is one measured operation.
type BenchResult struct {
	Name     string
	Runs     int
	Mean     time.Duration
	Median   time.Duration
	StdDev   time.Duration
	Min      time.Duration
	Max      time.Duration
	Outliers int
	Samples  []time.Duration
}

// Measure runs fn with warmup and repetitions and reports
// mean, median, standard deviation and outliers. It only ever
// measures Chase's own safe operations: no shell, no arbitrary
// commands, which is the part of hyperfine that does not fit
// an agent on the owner's phone.
func Measure(ctx context.Context, name string, opts BenchOptions, fn func() error) (BenchResult, error) {
	if opts.Warmup < 0 {
		opts.Warmup = 0
	}
	if opts.MinRuns <= 0 {
		opts.MinRuns = 5
	}
	if opts.MaxRuns <= 0 {
		opts.MaxRuns = 50
	}
	if opts.MinTotal <= 0 {
		opts.MinTotal = 300 * time.Millisecond
	}
	for i := 0; i < opts.Warmup; i++ {
		if err := fn(); err != nil {
			return BenchResult{}, fmt.Errorf("calentamiento de %s: %w", name, err)
		}
	}
	var samples []time.Duration
	var total time.Duration
	for len(samples) < opts.MaxRuns {
		if err := ctx.Err(); err != nil {
			return BenchResult{}, err
		}
		t0 := time.Now()
		if err := fn(); err != nil {
			return BenchResult{}, fmt.Errorf("medición de %s: %w", name, err)
		}
		d := time.Since(t0)
		samples = append(samples, d)
		total += d
		if len(samples) >= opts.MinRuns && total >= opts.MinTotal {
			break
		}
	}
	return summarise(name, samples), nil
}

func summarise(name string, samples []time.Duration) BenchResult {
	sorted := append([]time.Duration{}, samples...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	n := len(sorted)
	var sum float64
	for _, s := range sorted {
		sum += float64(s)
	}
	mean := sum / float64(n)
	var variance float64
	for _, s := range sorted {
		diff := float64(s) - mean
		variance += diff * diff
	}
	variance /= float64(n)
	median := sorted[n/2]
	if n%2 == 0 {
		median = (sorted[n/2-1] + sorted[n/2]) / 2
	}
	// Outliers by the 1.5*IQR fence, like hyperfine reports.
	outliers := 0
	if n >= 4 {
		q1 := sorted[n/4]
		q3 := sorted[(3*n)/4]
		iqr := float64(q3 - q1)
		lo := float64(q1) - 1.5*iqr
		hi := float64(q3) + 1.5*iqr
		for _, s := range sorted {
			if float64(s) < lo || float64(s) > hi {
				outliers++
			}
		}
	}
	return BenchResult{
		Name: name, Runs: n,
		Mean: time.Duration(mean), Median: median,
		StdDev: time.Duration(math.Sqrt(variance)),
		Min:    sorted[0], Max: sorted[n-1],
		Outliers: outliers, Samples: samples,
	}
}

// Compare measures two operations back to back with the same
// method and returns both plus the speed ratio of medians
// (before/after: above 1 means after is faster).
func Compare(ctx context.Context, beforeName, afterName string, opts BenchOptions,
	before, after func() error) (BenchResult, BenchResult, float64, error) {
	b, err := Measure(ctx, beforeName, opts, before)
	if err != nil {
		return BenchResult{}, BenchResult{}, 0, err
	}
	a, err := Measure(ctx, afterName, opts, after)
	if err != nil {
		return b, BenchResult{}, 0, err
	}
	ratio := 0.0
	if a.Median > 0 {
		ratio = float64(b.Median) / float64(a.Median)
	}
	return b, a, ratio, nil
}
