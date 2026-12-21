// Paquete dns: capacidad 95, consultas DNS (subconjunto de dnspython sobre
// net.Resolver). Sin DNSSEC, sin AXFR, sin tipos exóticos: declarado.
package dns

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"
)

// Consultor resuelve nombres; Servidor opcional "host:puerto" UDP propio
// (p. ej. el del proveedor o uno local de prueba).
type Consultor struct {
	Servidor string
	// Transporte "udp" (defecto) o "tcp" (respaldo ante respuestas truncadas
	// o redes que bloquean UDP).
	Transporte string
	Timeout    time.Duration
}

func (c *Consultor) resolver() *net.Resolver {
	if c.Servidor == "" {
		return net.DefaultResolver
	}
	servidor := c.Servidor
	if !strings.Contains(servidor, ":") {
		servidor += ":53"
	}
	return &net.Resolver{
		PreferGo: true,
		// Debe devolver un PacketConn: si devuelve un Conn común, el
		// resolvedor de Go habla DNS sobre TCP con prefijo de longitud.
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			if c.Transporte == "tcp" {
				var d net.Dialer
				return d.DialContext(ctx, "tcp", servidor)
			}
			udpAddr, err := net.ResolveUDPAddr("udp", servidor)
			if err != nil {
				return nil, err
			}
			return net.DialUDP("udp", nil, udpAddr)
		},
	}
}

func (c *Consultor) ctx(ctx context.Context) (context.Context, context.CancelFunc) {
	t := c.Timeout
	if t <= 0 {
		t = 5 * time.Second
	}
	return context.WithTimeout(ctx, t)
}

// Direcciones A+AAAA.
func (c *Consultor) Direcciones(ctx context.Context, nombre string) ([]net.IP, error) {
	ctx, cancel := c.ctx(ctx)
	defer cancel()
	return c.resolver().LookupIP(ctx, "ip", nombre)
}

// A solo IPv4, AAAA solo IPv6.
func (c *Consultor) A(ctx context.Context, nombre string) ([]net.IP, error) {
	ctx, cancel := c.ctx(ctx)
	defer cancel()
	return c.resolver().LookupIP(ctx, "ip4", nombre)
}
func (c *Consultor) AAAA(ctx context.Context, nombre string) ([]net.IP, error) {
	ctx, cancel := c.ctx(ctx)
	defer cancel()
	return c.resolver().LookupIP(ctx, "ip6", nombre)
}

func (c *Consultor) CNAME(ctx context.Context, nombre string) (string, error) {
	ctx, cancel := c.ctx(ctx)
	defer cancel()
	return c.resolver().LookupCNAME(ctx, nombre)
}

func (c *Consultor) MX(ctx context.Context, nombre string) ([]*net.MX, error) {
	ctx, cancel := c.ctx(ctx)
	defer cancel()
	return c.resolver().LookupMX(ctx, nombre)
}

func (c *Consultor) TXT(ctx context.Context, nombre string) ([]string, error) {
	ctx, cancel := c.ctx(ctx)
	defer cancel()
	return c.resolver().LookupTXT(ctx, nombre)
}

func (c *Consultor) NS(ctx context.Context, nombre string) ([]*net.NS, error) {
	ctx, cancel := c.ctx(ctx)
	defer cancel()
	return c.resolver().LookupNS(ctx, nombre)
}

// SRV devuelve el CNAME del servicio y los registros ordenados por prioridad.
func (c *Consultor) SRV(ctx context.Context, servicio, proto, nombre string) (string, []*net.SRV, error) {
	ctx, cancel := c.ctx(ctx)
	defer cancel()
	return c.resolver().LookupSRV(ctx, servicio, proto, nombre)
}

// Inverso es la consulta PTR de una IP.
func (c *Consultor) Inverso(ctx context.Context, ip string) ([]string, error) {
	ctx, cancel := c.ctx(ctx)
	defer cancel()
	return c.resolver().LookupAddr(ctx, ip)
}

// Consultar unifica por tipo ("A","AAAA","CNAME","MX","TXT","NS","PTR")
// y devuelve líneas legibles, para diagnóstico rápido.
func (c *Consultor) Consultar(ctx context.Context, tipo, nombre string) ([]string, error) {
	switch strings.ToUpper(tipo) {
	case "A":
		ips, err := c.A(ctx, nombre)
		return ipsTexto(ips), err
	case "AAAA":
		ips, err := c.AAAA(ctx, nombre)
		return ipsTexto(ips), err
	case "CNAME":
		s, err := c.CNAME(ctx, nombre)
		if err != nil {
			return nil, err
		}
		return []string{s}, nil
	case "MX":
		mxs, err := c.MX(ctx, nombre)
		var out []string
		for _, m := range mxs {
			out = append(out, fmt.Sprintf("%d %s", m.Pref, m.Host))
		}
		return out, err
	case "TXT":
		return c.TXT(ctx, nombre)
	case "NS":
		nss, err := c.NS(ctx, nombre)
		var out []string
		for _, n := range nss {
			out = append(out, n.Host)
		}
		return out, err
	case "PTR":
		return c.Inverso(ctx, nombre)
	default:
		return nil, fmt.Errorf("dns: tipo %q no soportado (A, AAAA, CNAME, MX, TXT, NS, PTR, SRV)", tipo)
	}
}

func ipsTexto(ips []net.IP) []string {
	out := make([]string, len(ips))
	for i, ip := range ips {
		out[i] = ip.String()
	}
	return out
}
