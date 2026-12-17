package desktopbackend

import (
	"fmt"
	"sort"
	"sync"
)

// Perfil de uso (D43): personal, finca o trabajo, con tono, modelo,
// presupuesto, conectores y permisos propios.
type Perfil struct {
	Nombre      string   `json:"nombre"`
	Tono        string   `json:"tono"`
	Modelo      string   `json:"modelo"`
	Presupuesto float64  `json:"presupuesto"`
	Conectores  []string `json:"conectores"`
	Permisos    []string `json:"permisos"`
}

// Perfiles gestiona perfiles con datos aislados por perfil: un dato guardado
// en «finca» no se lee desde «personal» (prueba D43).
type Perfiles struct {
	mu       sync.Mutex
	perfiles map[string]Perfil
	activo   string
	datos    map[string]map[string]string // perfil -> clave -> valor
}

func NuevosPerfiles() *Perfiles {
	p := &Perfiles{perfiles: map[string]Perfil{}, datos: map[string]map[string]string{}}
	for _, nombre := range []string{"personal", "finca", "trabajo"} {
		p.perfiles[nombre] = Perfil{Nombre: nombre}
		p.datos[nombre] = map[string]string{}
	}
	p.activo = "personal"
	return p
}

func (p *Perfiles) Definir(perfil Perfil) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.perfiles[perfil.Nombre] = perfil
	if p.datos[perfil.Nombre] == nil {
		p.datos[perfil.Nombre] = map[string]string{}
	}
}

// Cambiar activa un perfil existente.
func (p *Perfiles) Cambiar(nombre string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, ok := p.perfiles[nombre]; !ok {
		return fmt.Errorf("perfil inexistente: %s", nombre)
	}
	p.activo = nombre
	return nil
}

// Activo devuelve el perfil activo.
func (p *Perfiles) Activo() Perfil {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.perfiles[p.activo]
}

// Indicador es el distintivo visible del perfil en la UI (D43).
func (p *Perfiles) Indicador() string {
	a := p.Activo()
	return fmt.Sprintf("[perfil: %s · modelo %s]", a.Nombre, a.Modelo)
}

// GuardarDato guarda en el ámbito del perfil activo.
func (p *Perfiles) GuardarDato(clave, valor string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.datos[p.activo][clave] = valor
}

// LeerDato lee solo del ámbito del perfil activo (aislamiento).
func (p *Perfiles) LeerDato(clave string) (string, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	v, ok := p.datos[p.activo][clave]
	return v, ok
}

// Permitido comprueba el permiso en el perfil activo.
func (p *Perfiles) Permitido(permiso string) bool {
	for _, x := range p.Activo().Permisos {
		if x == permiso {
			return true
		}
	}
	return false
}

// Nombres lista los perfiles.
func (p *Perfiles) Nombres() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]string, 0, len(p.perfiles))
	for n := range p.perfiles {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
