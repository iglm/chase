package agent

// /api es el selector de proveedor (Lucas, 2026-12-19: «/api
// pida proveedor luego API pero dé lista proveedores»): lista
// numerada, elegir con el número, clave solo por ruta segura.
// /conectar y /cli (Lucas, 2026-12-17): conectar Chase a una
// plataforma multi-agente no puede exigir buscar el token en el
// servidor a mano. El dueño dice /api y Chase genera el token si
// no existe (persistente en su chase.env, 0600), arranca la API
// si no corre y responde el bloque listo para copiar en el
// formulario. /cli responde el comando listo. Solo dueño: los
// canales con aprobados no-dueños (Telegram) compuertas esto con
// IsConnectCommand; el token nunca entra al historial de sesión
// ni a logs (AnswerInSession guarda un resumen redactado).

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"strings"

	"github.com/iglm/chase/internal/envfile"
)

// connectCommand normaliza "/conectar", "/cli" exactos. /api ya
// no es esto: es el selector de proveedor (proveedor_answer.go).
func connectCommand(msg string) string {
	low := strings.ToLower(strings.TrimSpace(msg))
	if i := strings.Index(low, "@"); i > 0 && !strings.Contains(low, " ") {
		low = low[:i]
	}
	switch low {
	case "/conectar", "/conectar-api":
		return "api"
	case "/cli":
		return "cli"
	}
	return ""
}

// IsConnectCommand reports whether msg is /api or /cli
// (consequential: /api reveals the agent API token and starts a
// server). Channels with approved non-owners gate this to the
// owner, exactly like the local-model install.
func IsConnectCommand(msg string) bool { return connectCommand(msg) != "" }

// detectReachableIP picks the address another device of the
// owner can reach: Tailscale (100.64.0.0/10) first, then LAN
// private, then loopback. Injectable for tests.
var detectReachableIP = func() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "127.0.0.1"
	}
	lan := ""
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		ip := ipnet.IP.To4()
		if ip == nil || ip.IsLoopback() {
			continue
		}
		if ip[0] == 100 && ip[1] >= 64 && ip[1] <= 127 {
			return ip.String() // Tailscale
		}
		if ip.IsPrivate() && lan == "" {
			lan = ip.String()
		}
	}
	if lan != "" {
		return lan
	}
	return "127.0.0.1"
}

// readEnvValue reads one KEY from a chase.env without loading it
// into the process (the token may exist on disk from a previous
// /api while this process started before it was written).
func readEnvValue(path, key string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, ln := range strings.Split(string(b), "\n") {
		t := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ln), "export "))
		if k, v, ok := strings.Cut(t, "="); ok && strings.TrimSpace(k) == key {
			return strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	return ""
}

// ensureAgentAPIToken returns the persistent token and listen
// address, generating and persisting what is missing (0600 via
// envfile.Set). Existing env/config always wins: /api never
// rotates a token the platform already uses.
func ensureAgentAPIToken() (token, addr string, err error) {
	path := envfile.LoadedPath()
	token = strings.TrimSpace(os.Getenv("CHASE_AGENT_API_TOKEN"))
	if token == "" {
		token = readEnvValue(path, "CHASE_AGENT_API_TOKEN")
	}
	if token == "" {
		b := make([]byte, 24)
		if _, err := rand.Read(b); err != nil {
			return "", "", err
		}
		token = hex.EncodeToString(b)
		if err := envfile.Set(path, "CHASE_AGENT_API_TOKEN", token); err != nil {
			return "", "", err
		}
	}
	_ = os.Setenv("CHASE_AGENT_API_TOKEN", token)
	addr = strings.TrimSpace(os.Getenv("CHASE_API_ADDR"))
	if addr == "" {
		addr = readEnvValue(path, "CHASE_API_ADDR")
	}
	if addr == "" {
		addr = net.JoinHostPort(detectReachableIP(), "18787")
		if err := envfile.Set(path, "CHASE_API_ADDR", addr); err != nil {
			return "", "", err
		}
	}
	_ = os.Setenv("CHASE_API_ADDR", addr)
	return token, addr, nil
}

// publicAPIURL returns CHASE_PUBLIC_API_URL (env or chase.env):
// the public HTTPS address a phone outside the private network
// can actually reach. When set it wins over any Tailscale/LAN IP
// from the start — a private 100.x address never arrives from
// mobile data.
func publicAPIURL() string {
	u := strings.TrimSpace(os.Getenv("CHASE_PUBLIC_API_URL"))
	if u == "" {
		u = readEnvValue(envfile.LoadedPath(), "CHASE_PUBLIC_API_URL")
	}
	u = strings.TrimRight(u, "/")
	if u != "" && !strings.HasSuffix(u, "/v1") {
		u += "/v1"
	}
	return u
}

// baseURLFor turns a listen addr into the copy-ready Base URL:
// CHASE_PUBLIC_API_URL first, else wildcard hosts become the
// reachable IP.
func baseURLFor(addr string) string {
	if u := publicAPIURL(); u != "" {
		return u
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return "http://" + addr + "/v1"
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = detectReachableIP()
	}
	return "http://" + net.JoinHostPort(host, port) + "/v1"
}

// loopbackAPIWarning warns, in the /api answer itself, when the
// API ended up on loopback: only this same computer can reach
// it, and loopback without auth means any local process could
// call it — the API key is what keeps it the owner's. Empty
// when a public URL or a reachable (Tailscale/LAN) address is
// what the platform will actually use.
func loopbackAPIWarning(addr string) string {
	if publicAPIURL() != "" {
		return ""
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	host = strings.Trim(strings.ToLower(strings.TrimSpace(host)), "[]")
	ip := net.ParseIP(host)
	if host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return ""
	}
	return "\n\n⚠️ Ojo: esa dirección es loopback (" + host + "), así que solo responde desde este mismo equipo; una plataforma en otro equipo o el celular no la alcanza. " +
		"Y nunca la expongas fuera de loopback sin auth: sin la API key, cualquiera que la alcance podría hablar conmigo como tú. " +
		"Si la plataforma corre en otro equipo, conéctalos por Tailscale o define CHASE_PUBLIC_API_URL y dime /conectar otra vez."
}

func (a *Agent) connectAnswer(msg string) (Reply, bool) {
	switch connectCommand(msg) {
	case "cli":
		return det("Listo 🐶, por CLI me conectas así, sin configurar nada. En la plataforma elige «Local CLI» y copia cada campo por separado:\n\n"+
			"Display name: Chase\n"+
			"Command: chase\n"+
			"Arguments: agent\n"+
			"Working directory: (vacío)\n\n"+
			"Ojo: no escribas «chase agent» junto en Command; el comando y el argumento van en campos separados. Luego toca Save agent.\n\n"+
			"Ese proceso queda vivo hablando JSON por línea: entra {\"message\":\"hola\"} y sale {\"reply\":\"...\"}, con hilo entre turnos.\n"+
			"One-shot, una pregunta y sale: chase \"tu mensaje\"\n\n"+
			"Si la plataforma corre en otro equipo, usa /conectar.", "cli-connect")
	case "api":
		token, addr, err := ensureAgentAPIToken()
		if err != nil {
			return det("No pude preparar tu API 🐶: "+shortErr(err)+". Revisa que tu carpeta de configuración sea escribible y dime /conectar otra vez.", "api-connect")
		}
		estado := "ya estaba corriendo"
		if a.StartAgentAPI != nil {
			already, err := a.StartAgentAPI(token, addr)
			if err != nil {
				return det(fmt.Sprintf("Tu token quedó guardado 🐶, pero no pude arrancar la API en %s: %s. Si ese puerto lo ocupa otro programa, dime /conectar otra vez tras liberarlo.", addr, shortErr(err)), "api-connect")
			}
			if !already {
				estado = "la acabo de arrancar"
			}
		} else {
			estado = "token listo; arráncala con «chase api» en este equipo"
		}
		return det("Listo 🐶, tu API "+estado+". Copia esto en la plataforma (pestaña OpenAI API):\n\n"+
			"Display name: Chase\n"+
			"Base URL: "+baseURLFor(addr)+"\n"+
			"API key: "+token+"\n"+
			"Model name: chase\n"+
			"Supports Vision: sin marcar\n\n"+
			"Luego toca Fetch Models, elige chase, Save agent y Done. Yo escalo solo al nivel fuerte cuando la tarea lo exige.\n"+
			"Esa API key es solo tuya: no la compartas ni la subas a GitHub."+
			loopbackAPIWarning(addr), "api-connect")
	}
	return Reply{}, false
}
