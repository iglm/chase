// Paquete correo: capacidad 87. Componer y parsear correo MIME
// (texto, HTML alternativo, adjuntos) con stdlib. No envía correo:
// el transporte SMTP/IMAP queda fuera (conector existente).
package correo

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"
	"strings"
	"time"
)

// Adjunto de un correo.
type Adjunto struct {
	Nombre string
	Tipo   string // MIME; vacío = application/octet-stream
	Datos  []byte
}

// Mensaje componible/parseado.
type Mensaje struct {
	De       string
	Para     []string
	CC       []string
	Asunto   string
	Fecha    time.Time
	Texto    string
	HTML     string
	Adjuntos []Adjunto
	// Cabeceras crudas al parsear (primera aparición).
	Cabeceras map[string]string
}

func frontera() string {
	b := make([]byte, 18)
	rand.Read(b)
	return "chase-" + base64.RawURLEncoding.EncodeToString(b)
}

func codificarCabecera(s string) string {
	return mime.QEncoding.Encode("utf-8", s)
}

// Componer genera el .eml completo (CRLF). Con HTML y/o adjuntos usa multipart.
func Componer(m Mensaje) ([]byte, error) {
	if m.De == "" || len(m.Para) == 0 {
		return nil, fmt.Errorf("correo: faltan De o Para")
	}
	if _, err := mail.ParseAddress(m.De); err != nil {
		return nil, fmt.Errorf("correo: dirección De inválida: %w", err)
	}
	for _, d := range append(append([]string{}, m.Para...), m.CC...) {
		if _, err := mail.ParseAddress(d); err != nil {
			return nil, fmt.Errorf("correo: dirección inválida %q", d)
		}
	}
	fecha := m.Fecha
	if fecha.IsZero() {
		fecha = time.Now()
	}
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "From: %s\r\n", m.De)
	fmt.Fprintf(&buf, "To: %s\r\n", strings.Join(m.Para, ", "))
	if len(m.CC) > 0 {
		fmt.Fprintf(&buf, "Cc: %s\r\n", strings.Join(m.CC, ", "))
	}
	fmt.Fprintf(&buf, "Subject: %s\r\n", codificarCabecera(m.Asunto))
	fmt.Fprintf(&buf, "Date: %s\r\n", fecha.Format(time.RFC1123Z))
	buf.WriteString("MIME-Version: 1.0\r\n")

	if len(m.Adjuntos) == 0 && m.HTML == "" {
		buf.WriteString("Content-Type: text/plain; charset=utf-8\r\n")
		buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
		qp := quotedprintable.NewWriter(&buf)
		qp.Write([]byte(m.Texto))
		qp.Close()
		return buf.Bytes(), nil
	}

	// multipart/mixed [ multipart/alternative [texto, html], adjuntos... ]
	// o solo alternative si no hay adjuntos.
	raiz := multipart.NewWriter(&buf)
	raiz.SetBoundary(frontera())
	tipoRaiz := "multipart/mixed"
	if len(m.Adjuntos) == 0 {
		tipoRaiz = "multipart/alternative"
	}
	fmt.Fprintf(&buf, "Content-Type: %s; boundary=%q\r\n\r\n", tipoRaiz, raiz.Boundary())

	escribirAlternativo := func() error {
		if m.HTML == "" || m.Texto == "" {
			tipo, cuerpo := "text/plain; charset=utf-8", m.Texto
			if m.HTML != "" {
				tipo, cuerpo = "text/html; charset=utf-8", m.HTML
			}
			cab := textproto.MIMEHeader{"Content-Type": {tipo}, "Content-Transfer-Encoding": {"quoted-printable"}}
			parte, err := raiz.CreatePart(cab)
			if err != nil {
				return err
			}
			qp := quotedprintable.NewWriter(parte)
			qp.Write([]byte(cuerpo))
			return qp.Close()
		}
		fronteraAlt := frontera()
		cab := textproto.MIMEHeader{"Content-Type": {fmt.Sprintf("multipart/alternative; boundary=%q", fronteraAlt)}}
		parte, err := raiz.CreatePart(cab)
		if err != nil {
			return err
		}
		alt := multipart.NewWriter(parte)
		alt.SetBoundary(fronteraAlt)
		for _, tc := range [][2]string{{"text/plain; charset=utf-8", m.Texto}, {"text/html; charset=utf-8", m.HTML}} {
			p, err := alt.CreatePart(textproto.MIMEHeader{"Content-Type": {tc[0]}, "Content-Transfer-Encoding": {"quoted-printable"}})
			if err != nil {
				return err
			}
			qp := quotedprintable.NewWriter(p)
			qp.Write([]byte(tc[1]))
			qp.Close()
		}
		return alt.Close()
	}

	if len(m.Adjuntos) == 0 {
		// Raíz ya es alternative: escribir partes directamente.
		for _, tc := range [][2]string{{"text/plain; charset=utf-8", m.Texto}, {"text/html; charset=utf-8", m.HTML}} {
			if tc[1] == "" {
				continue
			}
			p, err := raiz.CreatePart(textproto.MIMEHeader{"Content-Type": {tc[0]}, "Content-Transfer-Encoding": {"quoted-printable"}})
			if err != nil {
				return nil, err
			}
			qp := quotedprintable.NewWriter(p)
			qp.Write([]byte(tc[1]))
			qp.Close()
		}
	} else {
		if err := escribirAlternativo(); err != nil {
			return nil, err
		}
		for _, a := range m.Adjuntos {
			tipo := a.Tipo
			if tipo == "" {
				tipo = "application/octet-stream"
			}
			cab := textproto.MIMEHeader{
				"Content-Type":              {fmt.Sprintf("%s; name=%q", tipo, a.Nombre)},
				"Content-Transfer-Encoding": {"base64"},
				"Content-Disposition":       {fmt.Sprintf("attachment; filename=%q", a.Nombre)},
			}
			p, err := raiz.CreatePart(cab)
			if err != nil {
				return nil, err
			}
			enc := base64.NewEncoder(base64.StdEncoding, p)
			enc.Write(a.Datos)
			enc.Close()
		}
	}
	if err := raiz.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Parsear lee un .eml: cabeceras decodificadas, texto, HTML y adjuntos.
func Parsear(datos []byte) (*Mensaje, error) {
	msg, err := mail.ReadMessage(bytes.NewReader(datos))
	if err != nil {
		return nil, fmt.Errorf("correo: parsear: %w", err)
	}
	dec := &mime.WordDecoder{}
	decod := func(s string) string {
		if v, err := dec.DecodeHeader(s); err == nil {
			return v
		}
		return s
	}
	out := &Mensaje{Cabeceras: map[string]string{}}
	for k, vs := range msg.Header {
		if len(vs) > 0 {
			out.Cabeceras[k] = decod(vs[0])
		}
	}
	out.De = decod(msg.Header.Get("From"))
	for _, campo := range []struct {
		nombre  string
		destino *[]string
	}{{"To", &out.Para}, {"Cc", &out.CC}} {
		if lista, err := msg.Header.AddressList(campo.nombre); err == nil {
			for _, a := range lista {
				*campo.destino = append(*campo.destino, a.Address)
			}
		}
	}
	out.Asunto = decod(msg.Header.Get("Subject"))
	if f, err := msg.Header.Date(); err == nil {
		out.Fecha = f
	}
	err = caminar(msg.Header.Get("Content-Type"), msg.Header.Get("Content-Transfer-Encoding"),
		msg.Header.Get("Content-Disposition"), msg.Body, out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func caminar(contentType, encoding, disposition string, cuerpo io.Reader, out *Mensaje) error {
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil || contentType == "" {
		mediaType = "text/plain"
	}
	if strings.HasPrefix(mediaType, "multipart/") {
		mr := multipart.NewReader(cuerpo, params["boundary"])
		for {
			parte, err := mr.NextPart()
			if err == io.EOF {
				return nil
			}
			if err != nil {
				return fmt.Errorf("correo: parte MIME: %w", err)
			}
			err = caminar(parte.Header.Get("Content-Type"), parte.Header.Get("Content-Transfer-Encoding"),
				parte.Header.Get("Content-Disposition"), parte, out)
			parte.Close()
			if err != nil {
				return err
			}
		}
	}
	var lector io.Reader = cuerpo
	switch strings.ToLower(encoding) {
	case "base64":
		lector = base64.NewDecoder(base64.StdEncoding, cuerpo)
	case "quoted-printable":
		lector = quotedprintable.NewReader(cuerpo)
	}
	contenido, err := io.ReadAll(lector)
	if err != nil {
		return err
	}
	_, dispParams, _ := mime.ParseMediaType(disposition)
	nombre := dispParams["filename"]
	if nombre == "" {
		nombre = params["name"]
	}
	esAdjunto := strings.HasPrefix(strings.ToLower(disposition), "attachment") || nombre != ""
	switch {
	case esAdjunto:
		out.Adjuntos = append(out.Adjuntos, Adjunto{Nombre: nombre, Tipo: mediaType, Datos: contenido})
	case mediaType == "text/html":
		out.HTML = string(contenido)
	default:
		out.Texto = string(contenido)
	}
	return nil
}
