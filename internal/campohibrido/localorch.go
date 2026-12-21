package campohibrido

// Orquestador local tool-calling tolerante: modelos pequeños
// devuelven texto libre en vez de JSON estructurado; este parser
// rescata la llamada sin duplicar el loop existente (el loop de
// Chase ejecuta; aquí solo se interpreta). Adaptador HTTP para
// endpoints locales y decorador de telemetría sin bloquear.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type Llamada struct {
	Herramienta string            `json:"tool"`
	Args        map[string]string `json:"args"`
}

var reLlamada = regexp.MustCompile(`(?is)\{\s*"(?:tool|herramienta|name)"\s*:\s*"([^"]+)"(?:\s*,\s*"(?:args|arguments|parametros)"\s*:\s*(\{.*?\}))?\s*\}`)

// ParsearLlamada tolera fences, texto alrededor y args como
// objeto JSON de strings o valores simples.
func ParsearLlamada(texto string) (Llamada, bool) {
	texto = strings.ReplaceAll(texto, "```json", "```")
	m := reLlamada.FindStringSubmatch(texto)
	if m == nil {
		return Llamada{}, false
	}
	ll := Llamada{Herramienta: strings.TrimSpace(m[1]), Args: map[string]string{}}
	if m[2] != "" {
		var crudo map[string]any
		if json.Unmarshal([]byte(m[2]), &crudo) == nil {
			for k, v := range crudo {
				ll.Args[k] = fmt.Sprint(v)
			}
		}
	}
	return ll, ll.Herramienta != ""
}

// OrdenRouter genérico sobre el catálogo vivo completo de
// proveedores (Lucas, 2026-12-21): local primero y luego el
// catálogo vivo en su orden, sin dos nombres fijos. El fallback
// existente ya rota por catálogo; aquí solo la preferencia.
func OrdenRouter(catalogoVivo []string) []string {
	out := []string{"local"}
	for _, p := range catalogoVivo {
		if p != "" && p != "local" {
			out = append(out, p)
		}
	}
	return out
}

// AdaptadorHTTP llama un endpoint local OpenAI-compatible con
// timeout corto; nunca sale de loopback si la URL es local.
type AdaptadorHTTP struct {
	BaseURL string
	Modelo  string
	Cliente *http.Client
}

func (a AdaptadorHTTP) Preguntar(ctx context.Context, prompt string) (string, error) {
	cliente := a.Cliente
	if cliente == nil {
		cliente = &http.Client{Timeout: 60 * time.Second}
	}
	cuerpo, _ := json.Marshal(map[string]any{
		"model":    a.Modelo,
		"messages": []map[string]string{{"role": "user", "content": prompt}},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimRight(a.BaseURL, "/")+"/chat/completions", bytes.NewReader(cuerpo))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := cliente.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("localorch HTTP %d", resp.StatusCode)
	}
	var out struct {
		Choices []struct {
			Message struct{ Content string } `json:"message"`
		} `json:"choices"`
	}
	if json.Unmarshal(raw, &out) != nil || len(out.Choices) == 0 {
		return "", fmt.Errorf("localorch: respuesta sin choices")
	}
	return out.Choices[0].Message.Content, nil
}

// ConTelemetria decora una llamada registrando latencia sin
// bloquear (la telemetría descarta si el búfer está lleno).
func ConTelemetria(t *Telemetria, session, provider, ruta string, fn func() (string, error)) (string, error) {
	inicio := time.Now()
	out, err := fn()
	if t != nil {
		t.Registrar(Muestra{Session: session, Provider: provider, Ruta: ruta,
			Latencia: time.Since(inicio).Milliseconds()})
	}
	return out, err
}

// ProfileRouter: perfil por tarea. Charla y captura van local;
// razonamiento pesado y documentos largos van a nube GPU cuando
// hay señal; sin señal todo degrada a local/campo.
func ProfileRouter(tarea string, s Senales) Ruta {
	t := strings.ToLower(tarea)
	pesada := strings.Contains(t, "analiza") || strings.Contains(t, "documento largo") ||
		strings.Contains(t, "razona") || strings.Contains(t, "informe completo")
	if pesada && s.EnLinea && s.NubeOK {
		return RutaNube
	}
	return Decidir(s)
}

// PerfilHardware: de celular viejo a alta gama, auto-tune por
// RAM. Go zero-token siempre; modelo diminuto offline en gama
// baja, nube GPU como refuerzo en alta gama con señal.
func PerfilHardware(ramGB float64) string {
	switch {
	case ramGB <= 0:
		return "desconocido: zero-token y cola, modelo solo si se detecta RAM"
	case ramGB < 3:
		return "viejo: Go zero-token + modelo diminuto offline, compactación agresiva, energía primero"
	case ramGB < 6:
		return "medio: modelo local pequeño, híbrido con nube al reconectar"
	default:
		return "alta gama: modelo local capaz + nube GPU para lo pesado, perfilado auto-tune"
	}
}

// HWProfile aditivo con disco: no toca lo existente, solo
// declara el perfil completo RAM+disco para auto-tune.
type HWProfile struct {
	RAMGB    float64
	DiscoGB  float64
	Perfil   string
	Compacta bool
}

func NuevoHWProfile(ramGB, discoGB float64) HWProfile {
	return HWProfile{RAMGB: ramGB, DiscoGB: discoGB,
		Perfil: PerfilHardware(ramGB), Compacta: ramGB < 6 || discoGB < 8}
}

// DoctorHardware contrasta con el doctor existente: aquí solo
// rutas, colas y proveedores genéricos del catálogo vivo.
func DoctorHardware(ramGB, discoGB float64, catalogoVivo []string, pendientes, aprobaciones int) string {
	p := NuevoHWProfile(ramGB, discoGB)
	return fmt.Sprintf("Doctor campo 🐶: %s; disco %.0f GB, compactación=%v; rutas %v; cola offline %d, aprobaciones %d; proveedores del catálogo vivo: %d",
		p.Perfil, discoGB, p.Compacta, OrdenRouter(catalogoVivo), pendientes, aprobaciones, len(catalogoVivo))
}
