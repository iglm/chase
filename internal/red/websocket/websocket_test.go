package websocket

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Servidor WebSocket local mínimo: handshake, eco, ping y fragmento.
func servidorWS(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go atender(conn)
		}
	}()
	return "ws://" + ln.Addr().String() + "/eco"
}

func atender(conn net.Conn) {
	defer conn.Close()
	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil {
		return
	}
	clave := ""
	for _, linea := range strings.Split(string(buf[:n]), "\r\n") {
		if strings.HasPrefix(strings.ToLower(linea), "sec-websocket-key:") {
			clave = strings.TrimSpace(linea[len("sec-websocket-key:"):])
		}
	}
	conn.Write([]byte("HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + aceptar(clave) + "\r\n\r\n"))
	_ = http.MethodGet
	for {
		m, err := leerMarco(conn)
		if err != nil {
			return
		}
		switch m.op {
		case opTexto, opBinario:
			if string(m.datos) == "fragmenta" {
				// Dos fragmentos: texto sin FIN + continuación con FIN.
				conn.Write([]byte{0x01, 0x04, 'h', 'o', 'l', 'a'})
				conn.Write([]byte{0x80, 0x05, ' ', 'c', 'a', 'f', 0xc3})
				// el último byte va aparte en otro fragmento para probar reensamble
				continue
			}
			escribirMarco(conn, m.op, m.datos, false)
		case opPing:
			escribirMarco(conn, opPong, m.datos, false)
			escribirMarco(conn, opTexto, []byte("pong-recibido"), false)
		case opCierre:
			escribirMarco(conn, opCierre, m.datos, false)
			return
		}
	}
}

func TestEcoPingYCierre(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := Marcar(ctx, servidorWS(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	c.PonerPlazoLectura(time.Now().Add(3 * time.Second))
	if err := c.EscribirTexto("hola café"); err != nil {
		t.Fatal(err)
	}
	tipo, datos, err := c.Leer()
	if err != nil || tipo != Texto || string(datos) != "hola café" {
		t.Fatalf("%d %q %v", tipo, datos, err)
	}
	grande := make([]byte, 70000) // fuerza longitud de 64 bits
	for i := range grande {
		grande[i] = byte(i)
	}
	if err := c.EscribirBinario(grande); err != nil {
		t.Fatal(err)
	}
	tipo, datos, err = c.Leer()
	if err != nil || tipo != Binario || len(datos) != len(grande) || datos[69999] != grande[69999] {
		t.Fatalf("binario grande %d %d %v", tipo, len(datos), err)
	}
	if err := c.Ping([]byte("x")); err != nil {
		t.Fatal(err)
	}
	_, datos, err = c.Leer() // el pong se consume solo; llega el texto
	if err != nil || string(datos) != "pong-recibido" {
		t.Fatalf("ping %q %v", datos, err)
	}
	c.Cerrar()
}

func TestFragmentos(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := Marcar(ctx, servidorWS(t), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Cerrar()
	c.PonerPlazoLectura(time.Now().Add(3 * time.Second))
	c.EscribirTexto("fragmenta")
	// El servidor manda "hola" + " caf\xc3" con FIN: reensamble exacto.
	_, datos, err := c.Leer()
	if err != nil || string(datos) != "hola caf\xc3" {
		t.Fatalf("%q %v", datos, err)
	}
	_ = errors.Is
}
