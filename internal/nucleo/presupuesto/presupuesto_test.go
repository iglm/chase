package presupuesto

import "testing"

func TestCacheTechoDuroYLRU(t *testing.T) {
	c := NuevaCache(100)
	for i := 0; i < 50; i++ {
		c.Poner(string(rune('a'+i%26))+string(rune('0'+i/26)), make([]byte, 30))
		if c.Usado() > 100 {
			t.Fatalf("techo roto: %d", c.Usado())
		}
	}
	c.Poner("enorme", make([]byte, 101))
	if _, ok := c.Obtener("enorme"); ok {
		t.Fatal("valor > techo no debe cachearse")
	}
	c.Vaciar()
	if c.Usado() != 0 {
		t.Fatal("vaciar")
	}
}

func TestVerificarPresupuesto(t *testing.T) {
	buena := Medicion{AntesArranque: 100 << 20, TrasArranque: 100<<20 + 100<<10,
		TrasPrimeraConsulta: 108 << 20, UnaSesion: 108 << 20, DiezSesiones: 109 << 20, CacheBytes: 4 << 20}
	if v := Declarado.Verificar(buena); len(v) != 0 {
		t.Fatalf("debía pasar: %v", v)
	}
	mala := buena
	mala.TrasArranque = 140 << 20
	mala.DiezSesiones = 200 << 20
	mala.CacheBytes = 64 << 20
	if v := Declarado.Verificar(mala); len(v) < 3 {
		t.Fatalf("debía fallar en 3: %v", v)
	}
}
