package monitoreo

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fixtureProc(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write := func(name, content string) {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("meminfo", "MemTotal:       16384000 kB\nMemFree:         1024000 kB\nMemAvailable:    8192000 kB\nBuffers:          512000 kB\nCached:          2048000 kB\nSwapTotal:       2097152 kB\nSwapFree:        2097152 kB\n")
	write("stat", "cpu  1000 0 500 8000 200 0 100 0 0 0\ncpu0 500 0 250 4000 100 0 50 0 0 0\ncpu1 500 0 250 4000 100 0 50 0 0 0\nbtime 1766000000\n")
	write("loadavg", "0.52 0.58 0.59 2/1234 5678\n")
	write("uptime", "123456.78 987654.32\n")
	write("net/dev", "Inter-| Receive | Transmit\n face |bytes packets errs drop fifo frame compressed multicast|bytes packets\n  eth0: 1000000 5000 0 0 0 0 0 0 2000000 6000 0 0 0 0 0 0\n    lo: 50000 400 0 0 0 0 0 0 50000 400 0 0 0 0 0 0\n")
	// pid 42: nombre con espacios y paréntesis
	write("42/stat", "42 (chase (worker)) S 1 42 42 0 -1 4194304 100 0 0 0 300 100 0 0 20 0 4 0 5000 10000000 2500 18446744073709551615 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0\n")
	write("42/status", "Name:\tchase\nVmRSS:\t   10240 kB\n")
	write("7/stat", "7 (init) S 0 7 7 0 -1 4194304 10 0 0 0 10 5 0 0 20 0 1 0 100 5000000 500 18446744073709551615 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0\n")
	return root
}

func TestSnapshotFixture(t *testing.T) {
	r := &Reader{Root: fixtureProc(t)}
	s, err := r.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if s.Memory.Total != 16384000*1024 {
		t.Fatalf("memoria total: %d", s.Memory.Total)
	}
	if pct := s.Memory.UsedPercent(); pct != 50.0 {
		t.Fatalf("memoria %%: %v", pct)
	}
	if len(s.CPUs) != 2 || s.CPU.Idle != 8000 {
		t.Fatalf("cpu: %+v", s.CPU)
	}
	if s.Load.One != 0.52 || s.Uptime != 123456*time.Second+780*time.Millisecond {
		t.Fatalf("carga/uptime: %v %v", s.Load, s.Uptime)
	}
	if len(s.Processes) != 2 {
		t.Fatalf("procesos: %+v", s.Processes)
	}
	var chase *Process
	for i := range s.Processes {
		if s.Processes[i].PID == 42 {
			chase = &s.Processes[i]
		}
	}
	if chase == nil || chase.Name != "chase (worker)" || chase.Threads != 4 || chase.RSSBytes != 10240*1024 {
		t.Fatalf("proceso 42: %+v", chase)
	}
	if len(s.Net) != 2 || s.Net[0].Name != "eth0" || s.Net[0].BytesSent != 2000000 {
		t.Fatalf("red: %+v", s.Net)
	}
}

func TestPercentBetweenYDisco(t *testing.T) {
	before := CPUTime{User: 100, System: 100, Idle: 800}
	after := CPUTime{User: 300, System: 200, Idle: 1500}
	// total pasa de 1000 a 2000; ocupado de 200 a 500 -> 30%
	if pct := PercentBetween(before, after); pct != 30.0 {
		t.Fatalf("cpu%%: %v", pct)
	}
	d, err := DiskUsage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if d.Total == 0 || d.Free > d.Total {
		t.Fatalf("disco: %+v", d)
	}
}

func TestProcReal(t *testing.T) {
	if _, err := os.Stat("/proc/meminfo"); err != nil {
		t.Skip("sin /proc real")
	}
	s, err := New().Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if s.Memory.Total == 0 || len(s.Processes) == 0 {
		t.Fatalf("snapshot real vacío: %+v", s.Memory)
	}
}
