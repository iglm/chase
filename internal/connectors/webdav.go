package connectors

// Nube WebDAV solo lectura (Nextcloud, ownCloud y cualquier
// servidor WebDAV): PROPFIND para listar y GET para leer texto.
// No hay PUT, DELETE ni MKCOL en este archivo.

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// WebDAVConfig es la nube del dueño (chase.env).
type WebDAVConfig struct {
	URL  string // p. ej. https://nube.ejemplo.com/remote.php/dav/files/usuario/
	User string
	Pass string // clave de aplicación; nunca se imprime
	HTTP *http.Client
}

func WebDAVFromEnv() WebDAVConfig {
	return WebDAVConfig{
		URL:  mcEnv("CHASE_WEBDAV_URL"),
		User: mcEnv("CHASE_WEBDAV_USER"),
		Pass: mcEnv("CHASE_WEBDAV_PASSWORD"),
	}
}

func (c WebDAVConfig) Configured() bool {
	return c.URL != "" && c.User != "" && c.Pass != ""
}

func (c WebDAVConfig) estado() string {
	switch {
	case c.Configured():
		if u, err := url.Parse(c.URL); err == nil {
			return fmt.Sprintf("conectada a %s como %s (solo lectura)", u.Host, c.User)
		}
		return "configurada (solo lectura)"
	case c.URL != "":
		return "falta CHASE_WEBDAV_USER / CHASE_WEBDAV_PASSWORD en chase.env"
	default:
		return "sin conectar: CHASE_WEBDAV_URL + usuario + clave de aplicación en chase.env"
	}
}

// Item es un archivo o carpeta de la nube.
type Item struct {
	Name  string
	Dir   bool
	Size  int64
	ModAt string
}

func FormatItems(items []Item, max int) string {
	var b strings.Builder
	for i, it := range items {
		if max > 0 && i >= max {
			fmt.Fprintf(&b, "… y %d más\n", len(items)-max)
			break
		}
		if it.Dir {
			fmt.Fprintf(&b, "📁 %s/\n", it.Name)
		} else {
			fmt.Fprintf(&b, "📄 %s (%s)\n", it.Name, humanBytes(it.Size))
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

func humanBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func (c WebDAVConfig) base() (*url.URL, error) {
	u, err := url.Parse(c.URL)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("CHASE_WEBDAV_URL no es una URL válida")
	}
	if u.Scheme != "https" && !localOrTailnet(u.Hostname()) {
		return nil, fmt.Errorf("WebDAV exige https (http solo en localhost/Tailscale), no %s", u.Scheme)
	}
	if !strings.HasSuffix(u.Path, "/") {
		u.Path += "/"
	}
	return u, nil
}

func (c WebDAVConfig) client() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return &http.Client{Timeout: mailCloudTimeout}
}

type davMultistatus struct {
	Responses []struct {
		Href     string `xml:"href"`
		Propstat []struct {
			Prop struct {
				DisplayName string `xml:"displayname"`
				ContentLen  int64  `xml:"getcontentlength"`
				LastMod     string `xml:"getlastmodified"`
				Resource    struct {
					Collection *struct{} `xml:"collection"`
				} `xml:"resourcetype"`
			} `xml:"prop"`
		} `xml:"propstat"`
	} `xml:"response"`
}

// List lista una carpeta de la nube ("" = raíz). 0 tokens.
func (c WebDAVConfig) List(ctx context.Context, path string) ([]Item, error) {
	if !c.Configured() {
		return nil, fmt.Errorf("nube WebDAV sin conectar: %s", c.estado())
	}
	base, err := c.base()
	if err != nil {
		return nil, err
	}
	target := base.ResolveReference(&url.URL{Path: strings.TrimPrefix(path, "/")})
	req, err := http.NewRequestWithContext(ctx, "PROPFIND", target.String(), strings.NewReader(
		`<?xml version="1.0"?><d:propfind xmlns:d="DAV:"><d:prop><d:displayname/><d:getcontentlength/><d:getlastmodified/><d:resourcetype/></d:prop></d:propfind>`))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Depth", "1")
	req.Header.Set("Content-Type", "application/xml")
	req.SetBasicAuth(c.User, c.Pass)
	resp, err := c.client().Do(req)
	if err != nil {
		return nil, fmt.Errorf("no pude hablar con la nube: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if resp.StatusCode != http.StatusMultiStatus && resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("la nube respondió %s (¿URL, usuario o clave de aplicación?)", resp.Status)
	}
	var ms davMultistatus
	if err := xml.Unmarshal(body, &ms); err != nil {
		return nil, fmt.Errorf("respuesta WebDAV ilegible: %w", err)
	}
	var items []Item
	for _, r := range ms.Responses {
		href, _ := url.PathUnescape(r.Href)
		// La primera respuesta es la carpeta misma: se salta.
		if strings.TrimSuffix(href, "/") == strings.TrimSuffix(target.Path, "/") {
			continue
		}
		var it Item
		name := strings.TrimSuffix(href, "/")
		if i := strings.LastIndex(name, "/"); i >= 0 {
			name = name[i+1:]
		}
		it.Name = name
		for _, ps := range r.Propstat {
			if ps.Prop.DisplayName != "" {
				it.Name = ps.Prop.DisplayName
			}
			it.Size = ps.Prop.ContentLen
			it.ModAt = ps.Prop.LastMod
			it.Dir = ps.Prop.Resource.Collection != nil
		}
		if strings.HasSuffix(href, "/") {
			it.Dir = true
		}
		if it.Name != "" {
			items = append(items, it)
		}
	}
	return items, nil
}

// Read lee un archivo de texto de la nube, con tope de bytes.
func (c WebDAVConfig) Read(ctx context.Context, path string, maxBytes int64) (string, error) {
	if !c.Configured() {
		return "", fmt.Errorf("nube WebDAV sin conectar: %s", c.estado())
	}
	if maxBytes <= 0 || maxBytes > 1<<20 {
		maxBytes = 64 << 10
	}
	base, err := c.base()
	if err != nil {
		return "", err
	}
	target := base.ResolveReference(&url.URL{Path: strings.TrimPrefix(path, "/")})
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(c.User, c.Pass)
	resp, err := c.client().Do(req)
	if err != nil {
		return "", fmt.Errorf("no pude hablar con la nube: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("la nube respondió %s al leer %s", resp.Status, path)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes))
	if err != nil {
		return "", err
	}
	return string(body), nil
}
