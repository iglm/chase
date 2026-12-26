package tools

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// DefaultBatchWorkers returns a conservative worker pool size suitable
// for humble devices (at least 1, at most 4, bounded by GOMAXPROCS).
func DefaultBatchWorkers() int {
	return AdaptiveBatchWorkers(0, runtime.GOMAXPROCS(0))
}

// AdaptiveBatchWorkers chooses a bounded worker pool size from host RAM
// (in MiB; 0 = unknown) and CPU count:
//   - humble/Termux (< 4 GiB RAM): 1-2 workers
//   - standard (4-15 GiB RAM or unknown): up to 4 workers
//   - capable (>= 16 GiB RAM and >= 8 CPUs): up to 8 workers
func AdaptiveBatchWorkers(ramMiB, cpus int) int {
	if cpus < 1 {
		cpus = 1
	}
	capW := 4
	if ramMiB > 0 && ramMiB < 4096 {
		capW = 2
	} else if ramMiB >= 16384 && cpus >= 8 {
		capW = 8
	}
	if cpus < capW {
		return cpus
	}
	return capW
}

// BatchJob describes one independent local 0-token tool call to run
// inside RunBatch. If Run is nil, TryIn(Input, AllowedRoot) is used.
type BatchJob struct {
	Name        string
	Input       string
	AllowedRoot string
	Run         func(ctx context.Context) (string, bool, error)
}

// BatchResult holds the outcome of a single BatchJob at its original index.
type BatchResult struct {
	Index    int
	Name     string
	Output   string
	OK       bool
	Err      error
	Duration time.Duration
}

// RunBatch executes independent local jobs concurrently in a bounded
// worker pool. Results are returned in the exact same order as jobs.
// Every job is guarded with recover() so a single panic cannot crash
// the worker or the process, and cancellation via ctx stops pending jobs
// cleanly without leaking goroutines.
func RunBatch(ctx context.Context, jobs []BatchJob, maxWorkers int) []BatchResult {
	if len(jobs) == 0 {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if maxWorkers <= 0 {
		maxWorkers = DefaultBatchWorkers()
	}
	if maxWorkers > 4 {
		maxWorkers = 4
	}
	if maxWorkers > len(jobs) {
		maxWorkers = len(jobs)
	}

	results := make([]BatchResult, len(jobs))
	if maxWorkers == 1 || len(jobs) == 1 {
		for i, job := range jobs {
			results[i] = execBatchJob(ctx, i, job)
		}
		return results
	}

	work := make(chan int, len(jobs))
	for i := range jobs {
		work <- i
	}
	close(work)

	var wg sync.WaitGroup
	wg.Add(maxWorkers)
	for w := 0; w < maxWorkers; w++ {
		go func() {
			defer wg.Done()
			for idx := range work {
				results[idx] = execBatchJob(ctx, idx, jobs[idx])
			}
		}()
	}
	wg.Wait()
	return results
}

func execBatchJob(ctx context.Context, idx int, job BatchJob) (res BatchResult) {
	start := time.Now()
	res.Index = idx
	res.Name = job.Name
	defer func() {
		res.Duration = time.Since(start)
		if r := recover(); r != nil {
			res.OK = false
			res.Output = ""
			res.Err = fmt.Errorf("pánico recuperado en tarea %q: %v", job.Name, r)
		}
	}()

	if err := ctx.Err(); err != nil {
		res.Err = err
		return res
	}
	if job.Run != nil {
		out, ok, err := job.Run(ctx)
		res.Output = out
		res.OK = ok
		res.Err = err
		return res
	}
	out, ok := TryIn(job.Input, job.AllowedRoot)
	res.Output = out
	res.OK = ok
	return res
}
