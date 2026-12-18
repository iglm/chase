package fuentes

import (
	"fmt"
	"regexp"
	"time"
)

type Evidencia struct {
	Valor, Fuente string
	Fecha         time.Time
}

func (e Evidencia) Cita() string {
	return fmt.Sprintf("%s (fuente: %s, %s)", e.Valor, e.Fuente, e.Fecha.Format("2006-01-02"))
}

var doiRe = regexp.MustCompile(`^10\.\d{4,9}/\S+$`)

func DOIValido(s string) bool { return doiRe.MatchString(s) }

type Cache struct {
	datos map[string]Evidencia
	TTL   time.Duration
}

func NuevaCache(ttl time.Duration) *Cache      { return &Cache{map[string]Evidencia{}, ttl} }
func (c *Cache) Guardar(k string, e Evidencia) { c.datos[k] = e }
func (c *Cache) Leer(k string) (Evidencia, bool) {
	e, ok := c.datos[k]
	if !ok || time.Since(e.Fecha) > c.TTL {
		return Evidencia{}, false
	}
	return e, true
}
