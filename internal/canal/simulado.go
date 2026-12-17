package canal

// Canal simulado (frente 3): reproduce en proceso, sin red, la
// semántica que Telegram y WhatsApp aplican antes y después del
// agente — allowlist antes de gastar un token, dedup por id de
// mensaje (replay), reenviado cercado como dato no confiable,
// sesión por remitente y troceo de la respuesta al límite del
// canal. Sirve para correr la batería de paridad y para probar
// esos frenos sin cuentas reales; no sustituye la prueba viva de
// cada canal, que la matriz declara como tal.

import (
	"fmt"
	"strings"
	"sync"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/voice"
)

// Mensaje es un entrante del canal simulado.
type Mensaje struct {
	ID        string
	De        string
	Texto     string
	Reenviado bool
}

// Simulado es el canal de prueba con estado propio y seguro para
// uso concurrente (la batería y el race detector lo ejercitan).
type Simulado struct {
	agente     *agent.Agent
	permitidos map[string]bool
	maxTrozo   int

	mu       sync.Mutex
	vistos   map[string]bool
	enviados []string
	seq      int
}

// NuevoSimulado crea el canal. permitidos vacío = nadie entra
// (falla cerrado, como los canales reales sin allowlist).
// maxTrozo <= 0 usa 4096, el límite clásico de Telegram.
func NuevoSimulado(a *agent.Agent, permitidos []string, maxTrozo int) *Simulado {
	if maxTrozo <= 0 {
		maxTrozo = 4096
	}
	p := map[string]bool{}
	for _, id := range permitidos {
		p[id] = true
	}
	return &Simulado{agente: a, permitidos: p, maxTrozo: maxTrozo,
		vistos: map[string]bool{}}
}

// Recibir aplica los frenos del canal y devuelve los trozos que
// se enviarían al remitente. Fuera de allowlist o repetido:
// silencio (sin trozos, sin error, sin gastar tokens), igual que
// Telegram/WhatsApp ignoran al extraño y el replay.
func (s *Simulado) Recibir(m Mensaje) ([]string, error) {
	s.mu.Lock()
	permitido := s.permitidos[m.De]
	s.mu.Unlock()
	if !permitido {
		return nil, nil
	}
	s.mu.Lock()
	if m.ID != "" {
		if s.vistos[m.ID] {
			s.mu.Unlock()
			return nil, nil
		}
		s.vistos[m.ID] = true
	}
	s.mu.Unlock()

	texto := strings.TrimSpace(m.Texto)
	if texto == "" {
		return nil, nil
	}
	if m.Reenviado {
		texto = "Resume esto que me reenviaron:\n" +
			voice.FrameUntrusted(voice.SourceForwarded, "canal simulado", texto)
	}
	rep, err := s.agente.CloneForParallelChat().
		AnswerInSession("simulado:"+m.De, texto, false)
	if err != nil {
		return nil, err
	}
	trozos := Trocear(rep.Text, s.maxTrozo)
	s.mu.Lock()
	s.enviados = append(s.enviados, trozos...)
	s.mu.Unlock()
	return trozos, nil
}

// EnviarParidad adapta el canal a la batería: la sesión pedida es
// el remitente, así el hilo y el aislamiento se prueban igual que
// en API/CLI. Une los trozos como los leería la persona.
func (s *Simulado) EnviarParidad(sesion, mensaje string) (string, error) {
	s.mu.Lock()
	s.seq++
	id := fmt.Sprintf("paridad-%d", s.seq)
	s.permitidos[sesion] = true // la batería entra como dueño simulado
	s.mu.Unlock()
	trozos, err := s.Recibir(Mensaje{ID: id, De: sesion, Texto: mensaje})
	return strings.Join(trozos, "\n"), err
}

// Enviados devuelve copia de todo lo que el canal habría mandado.
func (s *Simulado) Enviados() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.enviados...)
}

// Trocear parte por runas sin romper UTF-8, prefiriendo cortar
// en el último salto de línea o espacio dentro del límite.
func Trocear(texto string, max int) []string {
	if max <= 0 {
		max = 4096
	}
	var out []string
	for len([]rune(texto)) > max {
		r := []rune(texto)
		cut := max
		for i := max - 1; i > max/2; i-- {
			if r[i] == '\n' || r[i] == ' ' {
				cut = i
				break
			}
		}
		out = append(out, strings.TrimSpace(string(r[:cut])))
		texto = strings.TrimSpace(string(r[cut:]))
	}
	if strings.TrimSpace(texto) != "" {
		out = append(out, texto)
	}
	return out
}
