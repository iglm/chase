package concurrencia

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMapOrdenYTecho(t *testing.T) {
	var enVuelo, pico atomic.Int64
	elementos := make([]int, 50)
	for i := range elementos {
		elementos[i] = i
	}
	out := Map(context.Background(), elementos, Opciones{Trabajadores: 4},
		func(ctx context.Context, e int) (int, error) {
			actual := enVuelo.Add(1)
			for {
				p := pico.Load()
				if actual <= p || pico.CompareAndSwap(p, actual) {
					break
				}
			}
			time.Sleep(time.Duration(50-e) * 100 * time.Microsecond)
			enVuelo.Add(-1)
			return e * 2, nil
		})
	if pico.Load() > 4 {
		t.Fatalf("pico de concurrencia %d supera el techo 4", pico.Load())
	}
	for i, r := range out {
		if r.Err != nil || r.Valor != i*2 || r.Indice != i {
			t.Fatalf("resultado %d = %+v, esperaba valor %d en orden", i, r, i*2)
		}
	}
}

func TestMapCancelacionDeclaraTodo(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	elementos := make([]int, 20)
	for i := range elementos {
		elementos[i] = i
	}
	var arrancados atomic.Int64
	done := make(chan []Resultado[int], 1)
	go func() {
		done <- Map(ctx, elementos, Opciones{Trabajadores: 2},
			func(ctx context.Context, e int) (int, error) {
				arrancados.Add(1)
				<-ctx.Done()
				return 0, ctx.Err()
			})
	}()
	for arrancados.Load() < 2 {
		time.Sleep(time.Millisecond)
	}
	cancel()
	select {
	case out := <-done:
		if len(out) != 20 {
			t.Fatalf("resultados = %d, esperaba 20 declarados", len(out))
		}
		for i, r := range out {
			if r.Err == nil {
				t.Fatalf("elemento %d sin error tras cancelar: %+v", i, r)
			}
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Map no volvió tras la cancelación: goroutine colgada")
	}
}

func TestMapPanicoAislado(t *testing.T) {
	out := Map(context.Background(), []int{1, 2, 3}, Opciones{Trabajadores: 3},
		func(ctx context.Context, e int) (int, error) {
			if e == 2 {
				panic("boom")
			}
			return e, nil
		})
	if out[0].Valor != 1 || out[2].Valor != 3 {
		t.Fatalf("los hermanos del pánico debían completar: %+v", out)
	}
	if out[1].Err == nil {
		t.Fatalf("el pánico debía ser error clasificado: %+v", out[1])
	}
}

func TestMapPlazoPorElementoYHuerfanoContado(t *testing.T) {
	antes := Huerfanos()
	soltar := make(chan struct{})
	out := Map(context.Background(), []int{1}, Opciones{
		Trabajadores: 1, PlazoPorElemento: 30 * time.Millisecond},
		func(ctx context.Context, e int) (int, error) {
			<-soltar // ignora el ctx a propósito: huérfano real
			return e, nil
		})
	if !errors.Is(out[0].Err, context.DeadlineExceeded) {
		t.Fatalf("esperaba DeadlineExceeded declarado, llegó %+v", out[0])
	}
	limite := time.Now().Add(2 * time.Second)
	for Huerfanos() != antes+1 {
		if time.Now().After(limite) {
			t.Fatalf("huérfano no contado: antes=%d ahora=%d", antes, Huerfanos())
		}
		time.Sleep(time.Millisecond)
	}
	close(soltar)
	for Huerfanos() != antes {
		if time.Now().After(limite) {
			t.Fatalf("huérfano no descontado al salir: %d", Huerfanos())
		}
		time.Sleep(time.Millisecond)
	}
}

func TestMapCancelarAlPrimerError(t *testing.T) {
	out := Map(context.Background(), []int{1, 2, 3, 4, 5},
		Opciones{Trabajadores: 1, CancelarAlPrimerError: true},
		func(ctx context.Context, e int) (int, error) {
			if e == 1 {
				return 0, fmt.Errorf("fallo duro")
			}
			return e, nil
		})
	if out[0].Err == nil {
		t.Fatal("el primer elemento debía fallar")
	}
	for i := 1; i < len(out); i++ {
		if out[i].Err == nil {
			t.Fatalf("elemento %d corrió tras el primer error: %+v", i, out[i])
		}
	}
}

// La barrera es el corazón del arreglo de execParalelo: la lectura
// declarada ANTES de la escritura debe observar el estado anterior,
// y la de DESPUÉS debe observar la escritura. Con la semántica
// actual de Chase (escrituras primero, lecturas después) la primera
// lectura vería el estado ya escrito: orden observable roto.
func TestLoteBarreraRespetaOrdenDeclarado(t *testing.T) {
	var mu sync.Mutex
	estado := 0
	type op struct {
		nombre    string
		escritura bool
	}
	ops := []op{
		{"leer-antes", false},
		{"leer-antes-2", false},
		{"escribir", true},
		{"leer-despues", false},
	}
	out := Lote(context.Background(), ops, Opciones{Trabajadores: 4},
		func(o op) bool { return o.escritura },
		func(ctx context.Context, o op) (int, error) {
			mu.Lock()
			defer mu.Unlock()
			if o.escritura {
				estado = 99
			}
			return estado, nil
		})
	esperado := []int{0, 0, 99, 99}
	for i, r := range out {
		if r.Err != nil || r.Valor != esperado[i] {
			t.Fatalf("op %d (%s) = %+v, esperaba %d", i, ops[i].nombre, r, esperado[i])
		}
	}
}

func TestCupoGlobalAcotaYEscuchaCancelacion(t *testing.T) {
	cupo := NuevoCupo(2)
	ctx := context.Background()
	lib1, err := cupo.Adquirir(ctx)
	if err != nil {
		t.Fatal(err)
	}
	lib2, err := cupo.Adquirir(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if cupo.EnUso() != 2 {
		t.Fatalf("EnUso = %d, esperaba 2", cupo.EnUso())
	}
	ctxCorto, cancel := context.WithTimeout(ctx, 30*time.Millisecond)
	defer cancel()
	if _, err := cupo.Adquirir(ctxCorto); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("esperar cupo debía vencer por plazo, llegó %v", err)
	}
	lib1()
	lib1() // idempotente: no libera dos veces
	if cupo.EnUso() != 1 {
		t.Fatalf("EnUso tras liberar = %d, esperaba 1", cupo.EnUso())
	}
	lib3, err := cupo.Adquirir(ctx)
	if err != nil {
		t.Fatal(err)
	}
	lib2()
	lib3()
}

func TestVueloUnicoDeduplicaEnVuelo(t *testing.T) {
	var vuelo VueloUnico[int]
	var ejecuciones atomic.Int64
	var wg sync.WaitGroup
	resultados := make([]int, 16)
	for i := range resultados {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			v, err := vuelo.Hacer(context.Background(), "catalogo",
				func(ctx context.Context) (int, error) {
					ejecuciones.Add(1)
					time.Sleep(30 * time.Millisecond)
					return 42, nil
				})
			if err != nil {
				t.Errorf("esperante %d: %v", i, err)
			}
			resultados[i] = v
		}(i)
	}
	wg.Wait()
	if ejecuciones.Load() != 1 {
		t.Fatalf("ejecuciones = %d, esperaba 1 para 16 llamadas idénticas", ejecuciones.Load())
	}
	for i, v := range resultados {
		if v != 42 {
			t.Fatalf("esperante %d recibió %d, esperaba 42", i, v)
		}
	}
	// La clave se libera: la siguiente llamada vuelve a ejecutar.
	if _, err := vuelo.Hacer(context.Background(), "catalogo",
		func(ctx context.Context) (int, error) {
			ejecuciones.Add(1)
			return 43, nil
		}); err != nil {
		t.Fatal(err)
	}
	if ejecuciones.Load() != 2 {
		t.Fatalf("tras terminar el vuelo debía re-ejecutar: %d", ejecuciones.Load())
	}
}

func TestVueloUnicoEsperanteSeVaSinTumbarElVuelo(t *testing.T) {
	var vuelo VueloUnico[int]
	soltar := make(chan struct{})
	lider := make(chan error, 1)
	go func() {
		_, err := vuelo.Hacer(context.Background(), "descarga",
			func(ctx context.Context) (int, error) {
				<-soltar
				return 7, nil
			})
		lider <- err
	}()
	time.Sleep(20 * time.Millisecond) // el líder ya está en vuelo
	ctxCorto, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if _, err := vuelo.Hacer(ctxCorto, "descarga",
		func(ctx context.Context) (int, error) { return 0, nil }); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("el esperante impaciente debía irse por plazo, llegó %v", err)
	}
	close(soltar)
	if err := <-lider; err != nil {
		t.Fatalf("el líder no debía caer por el esperante: %v", err)
	}
}

// --- Endurecimientos de la adopción carril B (M-450) ---

func TestContextoNilNoTumba(t *testing.T) {
	// Un ctx nil de turno fuera de turno se trata como fondo en
	// las cuatro piezas, no como pánico del proceso.
	out := Map(nil, []int{1, 2}, Opciones{},
		func(ctx context.Context, e int) (int, error) { return e + 1, nil })
	if out[0].Valor != 2 || out[1].Valor != 3 {
		t.Fatalf("Map con ctx nil: %+v", out)
	}
	lote := Lote(nil, []int{1}, Opciones{}, nil,
		func(ctx context.Context, e int) (int, error) { return e, nil })
	if lote[0].Valor != 1 || lote[0].Err != nil {
		t.Fatalf("Lote con ctx y predicado nil: %+v", lote)
	}
	liberar, err := NuevoCupo(1).Adquirir(nil)
	if err != nil {
		t.Fatalf("Cupo con ctx nil: %v", err)
	}
	liberar()
	var vuelo VueloUnico[int]
	v, err := vuelo.Hacer(nil, "k",
		func(ctx context.Context) (int, error) { return 5, nil })
	if err != nil || v != 5 {
		t.Fatalf("VueloUnico con ctx nil: %d %v", v, err)
	}
	if got := Map[int, int](context.Background(), nil, Opciones{},
		func(ctx context.Context, e int) (int, error) { return e, nil }); len(got) != 0 {
		t.Fatalf("Map vacío debe dar vacío: %+v", got)
	}
}

func TestLotePlazoTambienAcotaEscritura(t *testing.T) {
	// La barrera corre sola pero vigilada: una escritura que
	// ignora su plazo cierra declarada y la lectura siguiente
	// igual corre (sin CancelarAlPrimerError).
	soltar := make(chan struct{})
	defer close(soltar)
	out := Lote(context.Background(), []int{1, 2},
		Opciones{Trabajadores: 2, PlazoPorElemento: 30 * time.Millisecond},
		func(e int) bool { return e == 1 },
		func(ctx context.Context, e int) (int, error) {
			if e == 1 {
				<-soltar // ignora el ctx a propósito
			}
			return e, nil
		})
	if !errors.Is(out[0].Err, context.DeadlineExceeded) {
		t.Fatalf("escritura sin plazo vigilado: %+v", out[0])
	}
	if out[1].Err != nil || out[1].Valor != 2 {
		t.Fatalf("la lectura tras la barrera vencida debía correr: %+v", out[1])
	}
}

func TestLoteCancelarAlPrimerErrorDetieneTodo(t *testing.T) {
	var ejecutados atomic.Int64
	out := Lote(context.Background(), []int{1, 2, 3, 4},
		Opciones{Trabajadores: 1, CancelarAlPrimerError: true},
		func(e int) bool { return e == 3 },
		func(ctx context.Context, e int) (int, error) {
			ejecutados.Add(1)
			if e == 1 {
				return 0, fmt.Errorf("fallo duro")
			}
			return e, nil
		})
	if out[0].Err == nil {
		t.Fatal("el primer elemento debía fallar")
	}
	for i := 1; i < len(out); i++ {
		if out[i].Err == nil {
			t.Fatalf("elemento %d corrió tras el primer error del lote: %+v", i, out[i])
		}
	}
	if ejecutados.Load() != 1 {
		t.Fatalf("ejecutados = %d, esperaba solo el que falló", ejecutados.Load())
	}
}

func TestCupoContextoVencidoNoAdquiere(t *testing.T) {
	cupo := NuevoCupo(1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := cupo.Adquirir(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("ctx vencido con puesto libre debía rechazar, llegó %v", err)
	}
	if cupo.EnUso() != 0 {
		t.Fatalf("EnUso = %d tras rechazo, esperaba 0", cupo.EnUso())
	}
	var nulo *Cupo
	if _, err := nulo.Adquirir(context.Background()); err == nil {
		t.Fatal("cupo nil debía declarar error, no tumbar")
	}
	if nulo.EnUso() != 0 {
		t.Fatal("EnUso de cupo nil debe ser 0")
	}
}

func TestVueloUnicoPanicoDelLiderNoCuelgaEsperantes(t *testing.T) {
	var vuelo VueloUnico[int]
	soltar := make(chan struct{})
	lider := make(chan error, 1)
	go func() {
		_, err := vuelo.Hacer(context.Background(), "boom",
			func(ctx context.Context) (int, error) {
				<-soltar
				panic("caída del líder")
			})
		lider <- err
	}()
	time.Sleep(20 * time.Millisecond) // el líder ya está en vuelo
	esperante := make(chan error, 1)
	go func() {
		_, err := vuelo.Hacer(context.Background(), "boom",
			func(ctx context.Context) (int, error) { return 0, nil })
		esperante <- err
	}()
	time.Sleep(20 * time.Millisecond)
	close(soltar)
	for nombre, ch := range map[string]chan error{"líder": lider, "esperante": esperante} {
		select {
		case err := <-ch:
			if err == nil {
				t.Fatalf("%s debía recibir el pánico como error", nombre)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("%s colgado tras el pánico del líder", nombre)
		}
	}
}
