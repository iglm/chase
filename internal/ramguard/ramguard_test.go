package ramguard

import (
	"runtime/debug"
	"strings"
	"testing"
)

func TestSoftLimitGenerosoSinCastigo64MiB(t *testing.T) {
	cases := map[int64]int64{
		0:     FloorMiB, // desconocida: suelo generoso
		1024:  FloorMiB, // 1 GiB: suelo, nunca 64 MiB
		2048:  FloorMiB,
		4096:  FloorMiB,
		8192:  1024, // 8 GiB -> 1 GiB (tabla 0.30: pico heap ~320 MB)
		16384: CapMiB,
		65536: CapMiB,
	}
	for total, want := range cases {
		if got := SoftLimitMiB(total); got != want {
			t.Fatalf("SoftLimitMiB(%d)=%d, quiero %d", total, got, want)
		}
		if SoftLimitMiB(total) < 512 {
			t.Fatalf("límite propio por debajo del suelo generoso para %d MiB", total)
		}
	}
}

func TestParseMeminfo(t *testing.T) {
	if got := ParseMeminfoTotalMiB("MemTotal:        8190780 kB\nMemFree: 1 kB\n"); got != 8190780/1024 {
		t.Fatalf("meminfo=%d", got)
	}
	if got := ParseMeminfoTotalMiB("sin datos"); got != 0 {
		t.Fatalf("meminfo vacío=%d", got)
	}
}

func TestApplySoftLimitRespetaDueno(t *testing.T) {
	defer debug.SetMemoryLimit(-1)
	env := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}
	if _, applied := ApplySoftLimit(env(map[string]string{"GOMEMLIMIT": "64MiB"})); applied {
		t.Fatal("GOMEMLIMIT del dueño debe mandar: no tocar")
	}
	if _, applied := ApplySoftLimit(env(map[string]string{"CHASE_RAM_OFF": "1"})); applied {
		t.Fatal("CHASE_RAM_OFF debe apagar el límite propio")
	}
	if lim, applied := ApplySoftLimit(env(map[string]string{"CHASE_RAM_LIMIT_MIB": "768"})); !applied || lim != 768 {
		t.Fatalf("valor explícito del dueño: lim=%d applied=%v", lim, applied)
	}
	if _, applied := ApplySoftLimit(env(map[string]string{"CHASE_RAM_LIMIT_MIB": "basura"})); applied {
		t.Fatal("valor explícito inválido: no tocar nada")
	}
	if lim, applied := ApplySoftLimit(env(map[string]string{})); !applied || lim < FloorMiB {
		t.Fatalf("sin env: lim=%d applied=%v", lim, applied)
	}
}

func TestInputCapYReadCappedDeclarado(t *testing.T) {
	env := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}
	if got := InputCapBytes(env(nil)); got != DefaultMaxInputMiB<<20 {
		t.Fatalf("cap defecto=%d", got)
	}
	if got := InputCapBytes(env(map[string]string{"CHASE_MAX_INPUT_MIB": "9999"})); got != 128<<20 {
		t.Fatalf("cap debe acotarse a 128 MiB: %d", got)
	}
	data, truncated, err := ReadCapped(strings.NewReader(strings.Repeat("a", 100)), 10)
	if err != nil || !truncated || len(data) != 10 {
		t.Fatalf("ReadCapped: len=%d truncated=%v err=%v", len(data), truncated, err)
	}
	data, truncated, err = ReadCapped(strings.NewReader("hola"), 10)
	if err != nil || truncated || string(data) != "hola" {
		t.Fatalf("ReadCapped corto: %q %v %v", data, truncated, err)
	}
}

func TestCapRunesCabezaColaDeclarado(t *testing.T) {
	s := strings.Repeat("á", 100) + "FIN"
	out := CapRunes(s, 20, "")
	if !strings.Contains(out, "recortado por techo de memoria") || !strings.HasSuffix(out, "FIN") {
		t.Fatalf("corte no declarado o sin cola: %q", out)
	}
	if got := CapRunes("corto", 20, ""); got != "corto" {
		t.Fatalf("corto tocado: %q", got)
	}
}

func TestShouldReleaseBrazoAllocMedido(t *testing.T) {
	const mib = 1 << 20
	cases := []struct {
		idle, alloc, threshold uint64
		want                   bool
		why                    string
	}{
		{2 * mib, 7 * mib, HeavyPeakThreshold, false, "reposo medido: alloc ~7 MiB"},
		{4 * mib, 8 * mib, HeavyPeakThreshold, false, "turno barato medido: alloc ~8 MiB"},
		{40 * mib, 124 * mib, HeavyPeakThreshold, true, "tabla 100k medida: alloc 124 MiB, idle bajo el umbral (CI 3b331d7)"},
		{60 * mib, 30 * mib, HeavyPeakThreshold, true, "idle sobre el umbral tras GC"},
		{10 * mib, 70 * mib, HeavyPeakThreshold, false, "turno mediano: sin GC forzado"},
		{2 * mib, 60 * mib, IdleThreshold, true, "hibernación: alloc sobre 16+32 MiB"},
		{2 * mib, 20 * mib, IdleThreshold, false, "hibernación tranquila"},
	}
	for _, c := range cases {
		if got := shouldRelease(c.idle, c.alloc, c.threshold); got != c.want {
			t.Fatalf("shouldRelease(idle=%dMiB alloc=%dMiB thr=%dMiB)=%v, quiero %v (%s)",
				c.idle/mib, c.alloc/mib, c.threshold/mib, got, c.want, c.why)
		}
	}
}

func TestReleaseRateLimited(t *testing.T) {
	lastRelease.Store(0)
	if !ReleaseNow(false) {
		t.Fatal("primera liberación debe correr")
	}
	if ReleaseNow(false) {
		t.Fatal("segunda liberación inmediata debe esperar (rate limit)")
	}
	if !ReleaseNow(true) {
		t.Fatal("force debe correr")
	}
	if ReleaseIfHeapIdleAbove(1 << 62) {
		t.Fatal("umbral imposible no debe liberar")
	}
}
