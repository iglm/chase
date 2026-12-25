// Paquete rdap: capacidad 99, WHOIS moderno por RDAP (HTTP/JSON, RFC 9083).
// El WHOIS de texto puerto 43 queda fuera, como fijó la evaluación.
package rdap

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Cliente RDAP; Base por defecto https://rdap.org/ (redirige al registro).
type Cliente struct {
	Base string
	HTTP *http.Client
}

// Evento con fecha (registro, vencimiento, último cambio...).
type Evento struct {
	Accion string
	Fecha  time.Time
}

// Entidad (registrador, registrante...) con nombre si el vCard lo trae.
type Entidad struct {
	Handle string
	Roles  []string
	Nombre string
	Correo string
}

// Dominio resumido.
type Dominio struct {
	Nombre       string
	Handle       string
	Estado       []string
	Eventos      []Evento
	Entidades    []Entidad
	ServidoresNS []string
	DNSSEC       bool
}

// Vencimiento devuelve la fecha de expiración si viene.
func (d *Dominio) Vencimiento() (time.Time, bool) {
	for _, e := range d.Eventos {
		if e.Accion == "expiration" {
			return e.Fecha, true
		}
	}
	return time.Time{}, false
}

// Registrador devuelve el nombre de la entidad con rol registrar.
func (d *Dominio) Registrador() string {
	for _, e := range d.Entidades {
		for _, r := range e.Roles {
			if r == "registrar" {
				return e.Nombre
			}
		}
	}
	return ""
}

type crudo struct {
	Handle  string   `json:"handle"`
	LDHName string   `json:"ldhName"`
	Unicode string   `json:"unicodeName"`
	Status  []string `json:"status"`
	Events  []struct {
		Action string `json:"eventAction"`
		Date   string `json:"eventDate"`
	} `json:"events"`
	Entities []struct {
		Handle  string          `json:"handle"`
		Roles   []string        `json:"roles"`
		VCard   json.RawMessage `json:"vcardArray"`
		Entidad []struct {
			Handle string          `json:"handle"`
			Roles  []string        `json:"roles"`
			VCard  json.RawMessage `json:"vcardArray"`
		} `json:"entities"`
	} `json:"entities"`
	Nameservers []struct {
		LDHName string `json:"ldhName"`
	} `json:"nameservers"`
	SecureDNS struct {
		DelegationSigned bool `json:"delegationSigned"`
	} `json:"secureDNS"`
	StartAddress string `json:"startAddress"`
	EndAddress   string `json:"endAddress"`
	Name         string `json:"name"`
	Country      string `json:"country"`
}

// AnalizarDominio interpreta una respuesta RDAP de dominio.
func AnalizarDominio(r io.Reader) (*Dominio, error) {
	var c crudo
	if err := json.NewDecoder(io.LimitReader(r, 8<<20)).Decode(&c); err != nil {
		return nil, err
	}
	d := &Dominio{Nombre: c.LDHName, Handle: c.Handle, Estado: c.Status, DNSSEC: c.SecureDNS.DelegationSigned}
	if d.Nombre == "" {
		d.Nombre = c.Unicode
	}
	for _, e := range c.Events {
		ev := Evento{Accion: e.Action}
		if t, err := time.Parse(time.RFC3339, e.Date); err == nil {
			ev.Fecha = t
		}
		d.Eventos = append(d.Eventos, ev)
	}
	for _, e := range c.Entities {
		ent := Entidad{Handle: e.Handle, Roles: e.Roles}
		ent.Nombre, ent.Correo = vcard(e.VCard)
		d.Entidades = append(d.Entidades, ent)
	}
	for _, ns := range c.Nameservers {
		d.ServidoresNS = append(d.ServidoresNS, ns.LDHName)
	}
	return d, nil
}

// vcard extrae fn y email de un vcardArray jCard: ["vcard",[[nombre,{},tipo,valor],...]]
func vcard(raw json.RawMessage) (nombre, correo string) {
	var arr []json.RawMessage
	if json.Unmarshal(raw, &arr) != nil || len(arr) < 2 {
		return "", ""
	}
	var props [][]json.RawMessage
	if json.Unmarshal(arr[1], &props) != nil {
		return "", ""
	}
	for _, p := range props {
		if len(p) < 4 {
			continue
		}
		var clave, valor string
		json.Unmarshal(p[0], &clave)
		if json.Unmarshal(p[3], &valor) != nil {
			continue
		}
		switch clave {
		case "fn":
			nombre = valor
		case "email":
			correo = valor
		}
	}
	return nombre, correo
}

func (c *Cliente) base() string {
	if c.Base != "" {
		return strings.TrimSuffix(c.Base, "/") + "/"
	}
	return "https://rdap.org/"
}

func (c *Cliente) pedir(ctx context.Context, ruta string) (io.ReadCloser, error) {
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base()+ruta, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/rdap+json")
	resp, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("rdap: %s devolvió %d", ruta, resp.StatusCode)
	}
	return resp.Body, nil
}

// Dominio consulta un dominio.
func (c *Cliente) Dominio(ctx context.Context, nombre string) (*Dominio, error) {
	cuerpo, err := c.pedir(ctx, "domain/"+url.PathEscape(strings.ToLower(nombre)))
	if err != nil {
		return nil, err
	}
	defer cuerpo.Close()
	return AnalizarDominio(cuerpo)
}

// RedIP resume la red RDAP de una IP.
type RedIP struct {
	Nombre  string
	Handle  string
	Inicio  string
	Fin     string
	Pais    string
	Estado  []string
	Eventos []Evento
}

func (c *Cliente) IP(ctx context.Context, ip string) (*RedIP, error) {
	cuerpo, err := c.pedir(ctx, "ip/"+url.PathEscape(ip))
	if err != nil {
		return nil, err
	}
	defer cuerpo.Close()
	var cr crudo
	if err := json.NewDecoder(io.LimitReader(cuerpo, 8<<20)).Decode(&cr); err != nil {
		return nil, err
	}
	out := &RedIP{Nombre: cr.Name, Handle: cr.Handle, Inicio: cr.StartAddress, Fin: cr.EndAddress, Pais: cr.Country, Estado: cr.Status}
	for _, e := range cr.Events {
		ev := Evento{Accion: e.Action}
		if t, err := time.Parse(time.RFC3339, e.Date); err == nil {
			ev.Fecha = t
		}
		out.Eventos = append(out.Eventos, ev)
	}
	return out, nil
}
