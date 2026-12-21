// Package permisos: permisos por herramienta y auditoría. Leer correo
// sin enviar, preparar sin publicar: cada herramienta declara su clase
// (lectura/escritura/externa/destructiva) y cada decisión queda auditada
// con cadena de hashes (tamper-evident).
package permisos

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"
)

// Clase de una herramienta.
type Clase string

const (
	Lectura     Clase = "lectura"
	Escritura   Clase = "escritura"   // local reversible
	Externa     Clase = "externa"     // sale de la máquina: enviar/publicar
	Destructiva Clase = "destructiva" // borrado irreversible, pagos, claves
)

// Politica: qué clases puede usar cada rol; denegación explícita gana.
type Politica struct {
	PorRol           map[string]map[Clase]bool
	Denegadas        map[string]bool // herramienta -> denegada siempre
	HerramientaClase map[string]Clase
}

// Decision auditada.
type Decision struct {
	Cuando      time.Time
	Usuario     string
	Rol         string
	Herramienta string
	Clase       Clase
	Permitida   bool
	Motivo      string
	HashPrevio  string
	Hash        string
}

// Auditor con cadena de hashes.
type Auditor struct {
	mu       sync.Mutex
	politica Politica
	registro []Decision
	Reloj    func() time.Time
}

func NuevoAuditor(p Politica) *Auditor {
	if p.PorRol == nil {
		p.PorRol = map[string]map[Clase]bool{}
	}
	if p.Denegadas == nil {
		p.Denegadas = map[string]bool{}
	}
	if p.HerramientaClase == nil {
		p.HerramientaClase = map[string]Clase{}
	}
	return &Auditor{politica: p, Reloj: time.Now}
}

// PoliticaPorDefecto: lector solo lee; editor lee/escribe local;
// dueno todo salvo lo denegado explícito. Externa/destructiva exigen dueño.
func PoliticaPorDefecto() Politica {
	return Politica{PorRol: map[string]map[Clase]bool{
		"lector": {Lectura: true},
		"editor": {Lectura: true, Escritura: true},
		"dueno":  {Lectura: true, Escritura: true, Externa: true, Destructiva: true},
	}}
}

// RegistrarHerramienta declara la clase de una herramienta.
func (a *Auditor) RegistrarHerramienta(nombre string, clase Clase) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.politica.HerramientaClase[nombre] = clase
}

// Autorizar decide y audita. Herramienta no registrada = denegada
// (fail-closed). La decisión queda en la cadena aunque se deniegue.
func (a *Auditor) Autorizar(usuario, rol, herramienta string) Decision {
	a.mu.Lock()
	defer a.mu.Unlock()
	clase, registrada := a.politica.HerramientaClase[herramienta]
	d := Decision{Cuando: a.Reloj(), Usuario: usuario, Rol: rol,
		Herramienta: herramienta, Clase: clase}
	switch {
	case !registrada:
		d.Motivo = "herramienta no registrada (fail-closed)"
	case a.politica.Denegadas[herramienta]:
		d.Motivo = "denegada explícitamente"
	case !a.politica.PorRol[rol][clase]:
		d.Motivo = fmt.Sprintf("rol %s no puede clase %s", rol, clase)
	default:
		d.Permitida = true
		d.Motivo = "permitida por política"
	}
	if n := len(a.registro); n > 0 {
		d.HashPrevio = a.registro[n-1].Hash
	}
	suma := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%s|%s|%s|%v|%s",
		d.HashPrevio, d.Cuando.Format(time.RFC3339Nano), usuario, rol, herramienta, d.Permitida, d.Motivo)))
	d.Hash = hex.EncodeToString(suma[:])
	a.registro = append(a.registro, d)
	return d
}

// Registro devuelve copia de la auditoría.
func (a *Auditor) Registro() []Decision {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]Decision(nil), a.registro...)
}

// VerificarCadena comprueba que nadie reescribió la auditoría.
func VerificarCadena(registro []Decision) bool {
	previo := ""
	for _, d := range registro {
		if d.HashPrevio != previo {
			return false
		}
		suma := sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%s|%s|%s|%v|%s",
			d.HashPrevio, d.Cuando.Format(time.RFC3339Nano), d.Usuario, d.Rol, d.Herramienta, d.Permitida, d.Motivo)))
		if hex.EncodeToString(suma[:]) != d.Hash {
			return false
		}
		previo = d.Hash
	}
	return true
}
