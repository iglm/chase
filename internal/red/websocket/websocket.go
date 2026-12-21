// Paquete websocket: capacidad 102, cliente WebSocket RFC 6455 propio
// (equivalente acotado de la librería websockets de Python): texto, binario,
// ping/pong, fragmentación y cierre. Sin extensiones (permessage-deflate fuera).
package websocket

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Tipos de mensaje.
const (
	Texto   = 1
	Binario = 2
)

const (
	opContinuacion = 0
	opTexto        = 1
	opBinario      = 2
	opCierre       = 8
	opPing         = 9
	opPong         = 10
)

var guid = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// Conn es una conexión cliente.
type Conn struct {
	conn net.Conn
	br   *bufio.Reader
	mu   sync.Mutex // escrituras
}

// Marcar conecta a ws:// o wss:// con cabeceras extra opcionales.
func Marcar(ctx context.Context, direccion string, cabecera http.Header) (*Conn, error) {
	u, err := url.Parse(direccion)
	if err != nil {
		return nil, err
	}
	host := u.Host
	if u.Port() == "" {
		if u.Scheme == "wss" {
			host += ":443"
		} else {
			host += ":80"
		}
	}
	var d net.Dialer
	var conn net.Conn
	if u.Scheme == "wss" {
		td := &tls.Dialer{NetDialer: &d, Config: &tls.Config{ServerName: u.Hostname(), MinVersion: tls.VersionTLS12}}
		conn, err = td.DialContext(ctx, "tcp", host)
	} else if u.Scheme == "ws" {
		conn, err = d.DialContext(ctx, "tcp", host)
	} else {
		return nil, fmt.Errorf("websocket: esquema %q no soportado (ws/wss)", u.Scheme)
	}
	if err != nil {
		return nil, err
	}
	claveBytes := make([]byte, 16)
	rand.Read(claveBytes)
	clave := base64.StdEncoding.EncodeToString(claveBytes)
	ruta := u.RequestURI()
	if ruta == "" {
		ruta = "/"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n", ruta, u.Host, clave)
	for k, vs := range cabecera {
		for _, v := range vs {
			fmt.Fprintf(&b, "%s: %s\r\n", k, v)
		}
	}
	b.WriteString("\r\n")
	if dl, ok := ctx.Deadline(); ok {
		conn.SetDeadline(dl)
	}
	if _, err := io.WriteString(conn, b.String()); err != nil {
		conn.Close()
		return nil, err
	}
	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodGet})
	if err != nil {
		conn.Close()
		return nil, err
	}
	if resp.StatusCode != http.StatusSwitchingProtocols {
		conn.Close()
		return nil, fmt.Errorf("websocket: el servidor devolvió %d, no 101", resp.StatusCode)
	}
	esperada := aceptar(clave)
	if resp.Header.Get("Sec-WebSocket-Accept") != esperada {
		conn.Close()
		return nil, errors.New("websocket: Sec-WebSocket-Accept no coincide")
	}
	conn.SetDeadline(time.Time{})
	return &Conn{conn: conn, br: br}, nil
}

func aceptar(clave string) string {
	h := sha1.Sum([]byte(clave + guid))
	return base64.StdEncoding.EncodeToString(h[:])
}

// EscribirTexto / EscribirBinario envían un mensaje completo.
func (c *Conn) EscribirTexto(s string) error    { return c.escribir(opTexto, []byte(s)) }
func (c *Conn) EscribirBinario(b []byte) error  { return c.escribir(opBinario, b) }
func (c *Conn) Ping(datos []byte) error         { return c.escribir(opPing, datos) }
func (c *Conn) PonerPlazoLectura(t time.Time)   { c.conn.SetReadDeadline(t) }
func (c *Conn) PonerPlazoEscritura(t time.Time) { c.conn.SetWriteDeadline(t) }

func (c *Conn) escribir(op int, datos []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return escribirMarco(c.conn, op, datos, true)
}

// escribirMarco escribe un marco; el cliente siempre enmascara (RFC 6455 §5.3).
func escribirMarco(w io.Writer, op int, datos []byte, enmascarar bool) error {
	var cab [14]byte
	cab[0] = 0x80 | byte(op)
	n := len(datos)
	pos := 2
	switch {
	case n < 126:
		cab[1] = byte(n)
	case n <= 0xffff:
		cab[1] = 126
		binary.BigEndian.PutUint16(cab[2:], uint16(n))
		pos = 4
	default:
		cab[1] = 127
		binary.BigEndian.PutUint64(cab[2:], uint64(n))
		pos = 10
	}
	cuerpo := datos
	if enmascarar {
		cab[1] |= 0x80
		var mascara [4]byte
		rand.Read(mascara[:])
		copy(cab[pos:], mascara[:])
		pos += 4
		cuerpo = make([]byte, n)
		for i := range datos {
			cuerpo[i] = datos[i] ^ mascara[i%4]
		}
	}
	if _, err := w.Write(cab[:pos]); err != nil {
		return err
	}
	_, err := w.Write(cuerpo)
	return err
}

type marco struct {
	fin   bool
	op    int
	datos []byte
}

func leerMarco(r io.Reader) (marco, error) {
	var cab [2]byte
	if _, err := io.ReadFull(r, cab[:]); err != nil {
		return marco{}, err
	}
	m := marco{fin: cab[0]&0x80 != 0, op: int(cab[0] & 0x0f)}
	enmascarado := cab[1]&0x80 != 0
	largo := int64(cab[1] & 0x7f)
	switch largo {
	case 126:
		var b [2]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return m, err
		}
		largo = int64(binary.BigEndian.Uint16(b[:]))
	case 127:
		var b [8]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return m, err
		}
		largo = int64(binary.BigEndian.Uint64(b[:]))
	}
	if largo < 0 || largo > 64<<20 {
		return m, fmt.Errorf("websocket: marco de %d bytes supera el tope", largo)
	}
	var mascara [4]byte
	if enmascarado {
		if _, err := io.ReadFull(r, mascara[:]); err != nil {
			return m, err
		}
	}
	m.datos = make([]byte, largo)
	if _, err := io.ReadFull(r, m.datos); err != nil {
		return m, err
	}
	if enmascarado {
		for i := range m.datos {
			m.datos[i] ^= mascara[i%4]
		}
	}
	return m, nil
}

// ErrCierre indica cierre ordenado del par.
var ErrCierre = errors.New("websocket: cierre del par")

// Leer devuelve el siguiente mensaje completo (Texto o Binario),
// reensamblando fragmentos y respondiendo ping con pong.
func (c *Conn) Leer() (int, []byte, error) {
	var tipo int
	var acumulado []byte
	for {
		m, err := leerMarco(c.br)
		if err != nil {
			return 0, nil, err
		}
		switch m.op {
		case opPing:
			c.escribir(opPong, m.datos)
		case opPong:
			continue
		case opCierre:
			c.escribir(opCierre, m.datos)
			return 0, nil, ErrCierre
		case opTexto, opBinario:
			tipo = m.op
			acumulado = append(acumulado[:0], m.datos...)
			if m.fin {
				return tipo, acumulado, nil
			}
		case opContinuacion:
			acumulado = append(acumulado, m.datos...)
			if m.fin {
				return tipo, acumulado, nil
			}
		default:
			return 0, nil, fmt.Errorf("websocket: opcode %d desconocido", m.op)
		}
	}
}

// Cerrar envía el marco de cierre y cierra el socket.
func (c *Conn) Cerrar() error {
	c.escribir(opCierre, []byte{0x03, 0xe8}) // 1000 normal
	return c.conn.Close()
}
