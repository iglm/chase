// Package presupuesto declara y verifica el presupuesto de regresión RAM
// de la oleada 5 (cruce con el plan RAM jcode). Nada residente al arrancar:
// el índice RAG se carga perezoso solo al consultar y se descarga tras idle;
// las sesiones comparten inmutables y la caché tiene techo en bytes.
package presupuesto

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// Presupuesto es la compuerta de cierre que mide el integrador en binario real.
type Presupuesto struct {
	// ArranqueMaxBytes: crecimiento RSS/heap permitido solo por abrir el
	// almacén (sin consultar). Debe ser ~0: índice en disco, carga perezosa.
	ArranqueMaxBytes int64
	// PrimeraConsultaMaxBytes: crecimiento al cargar directorio del índice
	// y postings de los términos consultados (no el corpus entero).
	PrimeraConsultaMaxBytes int64
	// PorSesionExtraMaxBytes: coste marginal de cada sesión adicional
	// (1 vs 10 sesiones); comparten inmutables, solo estado ligero propio.
	PorSesionExtraMaxBytes int64
	// CacheTechoBytes: techo duro de la caché acotada de postings/documentos.
	CacheTechoBytes int64
	// IdleDescarga: tras este idle sin consultas el índice se descarga.
	IdleDescarga time.Duration
}

// Declarado es el presupuesto vigente de la oleada 5.
var Declarado = Presupuesto{
	ArranqueMaxBytes:        1 << 20,  // 1 MiB
	PrimeraConsultaMaxBytes: 16 << 20, // 16 MiB
	PorSesionExtraMaxBytes:  256 << 10,
	CacheTechoBytes:         8 << 20, // 8 MiB por índice compartido
	IdleDescarga:            5 * time.Minute,
}

// Medicion es una foto antes/después tomada por el integrador en binario real.
type Medicion struct {
	AntesArranque, TrasArranque int64
	TrasPrimeraConsulta         int64
	UnaSesion, DiezSesiones     int64
	CacheBytes                  int64
}

// Verificar devuelve las violaciones del presupuesto (vacío = pasa).
func (p Presupuesto) Verificar(m Medicion) []string {
	var v []string
	if d := m.TrasArranque - m.AntesArranque; d > p.ArranqueMaxBytes {
		v = append(v, fmt.Sprintf("arranque +%d B > %d B (índice residente al arrancar)", d, p.ArranqueMaxBytes))
	}
	if d := m.TrasPrimeraConsulta - m.TrasArranque; d > p.PrimeraConsultaMaxBytes {
		v = append(v, fmt.Sprintf("primera consulta +%d B > %d B", d, p.PrimeraConsultaMaxBytes))
	}
	if m.DiezSesiones > 0 && m.UnaSesion > 0 {
		if por := (m.DiezSesiones - m.UnaSesion) / 9; por > p.PorSesionExtraMaxBytes {
			v = append(v, fmt.Sprintf("por sesión extra %d B > %d B (inmutables no compartidos)", por, p.PorSesionExtraMaxBytes))
		}
	}
	if m.CacheBytes > p.CacheTechoBytes {
		v = append(v, fmt.Sprintf("caché %d B > techo %d B", m.CacheBytes, p.CacheTechoBytes))
	}
	return v
}

// HeapAlloc devuelve el heap vivo actual (para medición en proceso).
func HeapAlloc() int64 {
	runtime.GC()
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	return int64(ms.HeapAlloc)
}

// CacheAcotada es una caché LRU con techo duro en bytes declarados.
type CacheAcotada struct {
	mu    sync.Mutex
	techo int64
	usado int64
	orden []string
	datos map[string][]byte
}

// NuevaCache crea la caché; techo<=0 usa el declarado.
func NuevaCache(techo int64) *CacheAcotada {
	if techo <= 0 {
		techo = Declarado.CacheTechoBytes
	}
	return &CacheAcotada{techo: techo, datos: map[string][]byte{}}
}

// Poner guarda una copia; si el valor supera el techo no se cachea.
// Expulsa LRU hasta caber. Nunca supera el techo.
func (c *CacheAcotada) Poner(clave string, valor []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if int64(len(valor)) > c.techo {
		return
	}
	if viejo, ok := c.datos[clave]; ok {
		c.usado -= int64(len(viejo))
		c.quitarOrden(clave)
	}
	for c.usado+int64(len(valor)) > c.techo && len(c.orden) > 0 {
		k := c.orden[0]
		c.usado -= int64(len(c.datos[k]))
		delete(c.datos, k)
		c.orden = c.orden[1:]
	}
	cp := append([]byte(nil), valor...)
	c.datos[clave] = cp
	c.usado += int64(len(cp))
	c.orden = append(c.orden, clave)
}

// Obtener devuelve copia y marca uso reciente.
func (c *CacheAcotada) Obtener(clave string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.datos[clave]
	if !ok {
		return nil, false
	}
	c.quitarOrden(clave)
	c.orden = append(c.orden, clave)
	return append([]byte(nil), v...), true
}

func (c *CacheAcotada) quitarOrden(clave string) {
	for i, k := range c.orden {
		if k == clave {
			c.orden = append(c.orden[:i], c.orden[i+1:]...)
			return
		}
	}
}

// Usado y Techo exponen el estado para la compuerta.
func (c *CacheAcotada) Usado() int64 { c.mu.Lock(); defer c.mu.Unlock(); return c.usado }
func (c *CacheAcotada) Techo() int64 { return c.techo }

// Vaciar descarga todo (idle).
func (c *CacheAcotada) Vaciar() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.datos = map[string][]byte{}
	c.orden = nil
	c.usado = 0
}
