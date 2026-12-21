package localmodel

import (
	"errors"
	"sync"
	"testing"
)

// Arranque perezoso 0.38: una sola vez en éxito, serializado
// entre llamadas concurrentes, y un fallo no queda cacheado.
func TestEnsureEnginesLazyUnaVezYReintento(t *testing.T) {
	lazyMu.Lock()
	lazyDone, primaryDone, reserveDone = false, false, false
	lazyMu.Unlock()
	defer func() {
		lazyMu.Lock()
		lazyDone, primaryDone, reserveDone = false, false, false
		lazyMu.Unlock()
	}()
	origP, origR := startPrimaryFn, startReserveFn
	defer func() { startPrimaryFn, startReserveFn = origP, origR }()

	var mu sync.Mutex
	llamadas := 0
	fallar := true
	startPrimaryFn = func() (func(), error) {
		mu.Lock()
		defer mu.Unlock()
		llamadas++
		if fallar {
			return nil, errors.New("motor no listo")
		}
		return nil, nil
	}
	startReserveFn = func() (func(), error) { return nil, nil }

	if _, err := EnsureEnginesFromEnv(); err == nil {
		t.Fatal("el fallo debió declararse")
	}
	if EnginesStarted() {
		t.Fatal("un fallo no debe marcar el arranque como hecho")
	}
	mu.Lock()
	fallar = false
	mu.Unlock()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = EnsureEnginesFromEnv()
		}()
	}
	wg.Wait()
	if !EnginesStarted() {
		t.Fatal("tras el éxito el gate debió quedar cerrado")
	}
	mu.Lock()
	defer mu.Unlock()
	if llamadas != 2 {
		t.Fatalf("startPrimary llamado %d veces, quiero 2 (fallo + éxito único)", llamadas)
	}
}
