package connectors

// Tailscale: estado y dispositivos de la red del dueño. Ruta
// principal: el CLI local `tailscale status --json` si el
// programa está instalado y conectado en esta máquina (cero
// configuración). Ruta alterna: API oficial de Tailscale con
// clave del dueño, para donde no hay CLI (Android). Solo lectura:
// nunca sube/baja la conexión ni cambia ajustes.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"sort"
	"strings"
)

// Runner ejecuta un programa local sin shell; inyectable en pruebas.
type Runner func(ctx context.Context, name string, args ...string) ([]byte, error)

func execRunner(ctx context.Context, name string, args ...string) ([]byte, error) {
	path := lookPath(name)
	if path == "" {
		return nil, fmt.Errorf("%s no está instalado en esta máquina", name)
	}
	return exec.CommandContext(ctx, path, args...).Output()
}

// TailscaleConfig: CLI local o API oficial.
type TailscaleConfig struct {
	APIKey  string // CHASE_TAILSCALE_API_KEY; nunca se imprime
	Tailnet string // CHASE_TAILSCALE_TAILNET
	Run     Runner
	HTTP    *http.Client
	APIBase string // pruebas; vacío = https://api.tailscale.com
	// PreferAPI salta el CLI local (pruebas y máquinas donde el
	// CLI existe pero el dueño quiere la vista de la API).
	PreferAPI bool
}

func TailscaleFromEnv() TailscaleConfig {
	return TailscaleConfig{
		APIKey:  mcEnv("CHASE_TAILSCALE_API_KEY"),
		Tailnet: mcEnv("CHASE_TAILSCALE_TAILNET"),
	}
}

func (c TailscaleConfig) hasCLI() bool { return lookPath("tailscale") != "" }
func (c TailscaleConfig) hasAPI() bool { return c.APIKey != "" && c.Tailnet != "" }

func (c TailscaleConfig) Configured() bool { return c.hasCLI() || c.hasAPI() }

func (c TailscaleConfig) estado() string {
	switch {
	case c.hasCLI():
		return "CLI local detectado: dime «estado de tailscale»"
	case c.hasAPI():
		return "API oficial configurada para tu tailnet (solo lectura)"
	case c.APIKey != "" || c.Tailnet != "":
		return "falta CHASE_TAILSCALE_API_KEY o CHASE_TAILSCALE_TAILNET en chase.env"
	default:
		return "instala Tailscale en esta máquina, o CHASE_TAILSCALE_API_KEY + CHASE_TAILSCALE_TAILNET"
	}
}

type tsDevice struct {
	Name   string
	IPs    []string
	Online bool
	OS     string
}

func formatTailscale(backend, self string, devs []tsDevice) string {
	var b strings.Builder
	fmt.Fprintf(&b, "🛜 Tailscale: %s", backend)
	if self != "" {
		fmt.Fprintf(&b, " · esta máquina: %s", self)
	}
	if len(devs) == 0 {
		b.WriteString("\nSin otros dispositivos visibles.")
		return b.String()
	}
	sort.Slice(devs, func(i, j int) bool { return devs[i].Name < devs[j].Name })
	fmt.Fprintf(&b, "\nDispositivos (%d):", len(devs))
	for _, d := range devs {
		estado := "en línea"
		if !d.Online {
			estado = "desconectado"
		}
		fmt.Fprintf(&b, "\n- %s · %s · %s", d.Name, strings.Join(d.IPs, ", "), estado)
		if d.OS != "" {
			fmt.Fprintf(&b, " · %s", d.OS)
		}
	}
	return b.String()
}

// Status devuelve el estado legible de Tailscale. 0 tokens.
func (c TailscaleConfig) Status(ctx context.Context) (string, error) {
	if !c.PreferAPI && (c.hasCLI() || c.Run != nil) {
		if s, err := c.statusCLI(ctx); err == nil {
			return s, nil
		} else if !c.hasAPI() {
			return "", err
		}
	}
	if c.hasAPI() {
		return c.statusAPI(ctx)
	}
	return "", fmt.Errorf("Tailscale sin conectar: %s", c.estado())
}

func (c TailscaleConfig) statusCLI(ctx context.Context) (string, error) {
	run := c.Run
	if run == nil {
		run = execRunner
	}
	out, err := run(ctx, "tailscale", "status", "--json")
	if err != nil {
		return "", fmt.Errorf("tailscale local no respondió (¿está conectado?): %w", err)
	}
	var st struct {
		BackendState string `json:"BackendState"`
		Self         struct {
			HostName     string   `json:"HostName"`
			DNSName      string   `json:"DNSName"`
			TailscaleIPs []string `json:"TailscaleIPs"`
			Online       bool     `json:"Online"`
			OS           string   `json:"OS"`
		} `json:"Self"`
		Peer map[string]struct {
			HostName     string   `json:"HostName"`
			DNSName      string   `json:"DNSName"`
			TailscaleIPs []string `json:"TailscaleIPs"`
			Online       bool     `json:"Online"`
			OS           string   `json:"OS"`
		} `json:"Peer"`
	}
	if err := json.Unmarshal(out, &st); err != nil {
		return "", fmt.Errorf("estado de tailscale ilegible: %w", err)
	}
	backend := st.BackendState
	if backend == "Running" {
		backend = "conectado"
	}
	self := st.Self.HostName
	if len(st.Self.TailscaleIPs) > 0 {
		self += " (" + strings.Join(st.Self.TailscaleIPs, ", ") + ")"
	}
	var devs []tsDevice
	for _, p := range st.Peer {
		name := p.HostName
		if name == "" {
			name = strings.TrimSuffix(p.DNSName, ".")
		}
		devs = append(devs, tsDevice{Name: name, IPs: p.TailscaleIPs, Online: p.Online, OS: p.OS})
	}
	return formatTailscale(backend, self, devs), nil
}

func (c TailscaleConfig) statusAPI(ctx context.Context) (string, error) {
	base := c.APIBase
	if base == "" {
		base = "https://api.tailscale.com"
	}
	u := base + "/api/v2/tailnet/" + url.PathEscape(c.Tailnet) + "/devices"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(c.APIKey, "")
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: mailCloudTimeout}
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("no pude hablar con la API de Tailscale: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("la API de Tailscale respondió %s (¿clave o tailnet?)", resp.Status)
	}
	var payload struct {
		Devices []struct {
			Name      string   `json:"name"`
			Hostname  string   `json:"hostname"`
			Addresses []string `json:"addresses"`
			OS        string   `json:"os"`
			LastSeen  string   `json:"lastSeen"`
		} `json:"devices"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", fmt.Errorf("respuesta de Tailscale ilegible: %w", err)
	}
	var devs []tsDevice
	for _, d := range payload.Devices {
		name := d.Hostname
		if name == "" {
			name = d.Name
		}
		// La API no da "en línea" directo: lastSeen reciente se
		// declara como visto, sin inventar presencia.
		devs = append(devs, tsDevice{Name: name, IPs: d.Addresses, Online: d.LastSeen != "", OS: d.OS})
	}
	return formatTailscale("API oficial (solo lectura)", "", devs), nil
}
