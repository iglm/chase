package tools

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

// IsPublicHostAllowed resuelve el host y bloquea cualquier IP privada, loopback, link-local o multicast (anti-SSRF).
func IsPublicHostAllowed(ctx context.Context, host string) error {
	h := TrimURLPunctuation(host)
	if parsedHost, _, err := net.SplitHostPort(host); err == nil {
		h = parsedHost
	}
	low := strings.ToLower(strings.TrimSpace(h))
	if low == "" || low == "localhost" || strings.HasSuffix(low, ".local") || strings.HasSuffix(low, ".internal") {
		return errors.New("bloqueado por política anti-SSRF: host local no permitido")
	}

	if ip, err := netip.ParseAddr(h); err == nil {
		if !isPublicAddr(ip) {
			return fmt.Errorf("bloqueado por política anti-SSRF: IP no pública (%s)", ip.String())
		}
		return nil
	}

	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", h)
	if err != nil {
		return fmt.Errorf("error resolviendo DNS para %s: %w", h, err)
	}
	if len(ips) == 0 {
		return fmt.Errorf("sin registros DNS para %s", h)
	}
	for _, ip := range ips {
		if !isPublicAddr(ip) {
			return fmt.Errorf("bloqueado por política anti-SSRF: %s resuelve a IP no pública (%s)", h, ip.String())
		}
	}
	return nil
}

func isPublicAddr(ip netip.Addr) bool {
	ip = ip.Unmap()
	return ip.IsValid() &&
		!ip.IsPrivate() &&
		!ip.IsLoopback() &&
		!ip.IsLinkLocalUnicast() &&
		!ip.IsLinkLocalMulticast() &&
		!ip.IsMulticast() &&
		!ip.IsUnspecified()
}

func CheckEndpointSafe(ctx context.Context, rawURL string) (string, error) {
	u, err := url.Parse(TrimURLPunctuation(rawURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", errors.New("URL inválida: debe iniciar con http:// o https://")
	}
	if err := IsPublicHostAllowed(ctx, u.Host); err != nil {
		return "", err
	}

	client := &http.Client{
		Timeout: 8 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("demasiadas redirecciones (>5)")
			}
			return IsPublicHostAllowed(req.Context(), req.URL.Host)
		},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, u.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Chase-Agent-HealthCheck/1.0")

	start := time.Now()
	resp, err := client.Do(req)
	elapsed := time.Since(start)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	sslInfo := "sin TLS (HTTP)"
	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		cert := resp.TLS.PeerCertificates[0]
		daysLeft := int(time.Until(cert.NotAfter).Hours() / 24)
		sslInfo = fmt.Sprintf("válido hasta %s (%d días restantes)", cert.NotAfter.Format("2006-01-02"), daysLeft)
	}

	return fmt.Sprintf("Resultado — Diagnóstico de endpoint (%s)\n• Estado HTTP: %s | Latencia: %dms\n• Content-Type: %s | SSL/TLS: %s",
		resp.Request.URL.String(), resp.Status, elapsed.Milliseconds(),
		resp.Header.Get("Content-Type"), sslInfo), nil
}

func RunNetCheck(input string) (string, bool) {
	low := strings.ToLower(strings.TrimSpace(input))
	if (!strings.Contains(low, "estado") && !strings.Contains(low, "ssl") && !strings.Contains(low, "diagnostico") && !strings.Contains(low, "diagnóstico")) ||
		!strings.Contains(low, "http") {
		return "", false
	}
	u := TrimURLPunctuation(reURL.FindString(input))
	if u == "" {
		return "Indica una URL pública http:// o https://.", true
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	res, err := CheckEndpointSafe(ctx, u)
	if err != nil {
		return "Diagnóstico detenido: " + err.Error(), true
	}
	return res, true
}
