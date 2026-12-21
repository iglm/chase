package mqtt

import (
	"bufio"
	"context"
	"encoding/binary"
	"net"
	"strings"
	"testing"
	"time"
)

// Broker MQTT local mínimo: CONNACK, SUBACK, eco de PUBLISH con PUBACK,
// PINGRESP. Sin red real.
func broker(t *testing.T) string {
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
			go atenderBroker(conn)
		}
	}()
	return ln.Addr().String()
}

func atenderBroker(conn net.Conn) {
	defer conn.Close()
	br := bufio.NewReader(conn)
	for {
		tipo, datos, err := leerPaquete(br)
		if err != nil {
			return
		}
		switch tipo & 0xf0 {
		case 0x10: // CONNECT: verificar protocolo y credenciales
			if !strings.Contains(string(datos), "MQTT") || !strings.Contains(string(datos), "usuario1") {
				return
			}
			escribirPaquete(conn, 0x20, []byte{0, 0})
		case 0x80: // SUBSCRIBE
			id := datos[:2]
			escribirPaquete(conn, 0x90, []byte{id[0], id[1], 1})
		case 0x30: // PUBLISH: PUBACK si QoS1 y eco al mismo tema
			m, id, ok := analizarPublish(tipo, datos)
			if !ok {
				return
			}
			if m.QoS == 1 {
				escribirPaquete(conn, 0x40, []byte{byte(id >> 8), byte(id)})
			}
			cuerpo := cadena(m.Tema)
			cuerpo = append(cuerpo, []byte{0, 99}...) // id del eco QoS1
			cuerpo = append(cuerpo, m.Datos...)
			escribirPaquete(conn, 0x32, cuerpo)
		case 0xc0: // PINGREQ
			escribirPaquete(conn, 0xd0, nil)
		case 0xe0: // DISCONNECT
			return
		}
	}
}

func TestPublicarSuscribirLeer(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, err := Conectar(ctx, broker(t), Opciones{
		ClienteID: "chase-prueba", Usuario: "usuario1", Clave: "clave1",
		SesionLimpia: true, KeepAlive: 30 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Desconectar()
	if err := c.Suscribirse(ctx, "finca/+/humedad", 1); err != nil {
		t.Fatal(err)
	}
	if err := c.Publicar(ctx, "finca/lote1/humedad", []byte("42.5"), 1, false); err != nil {
		t.Fatal(err)
	}
	m, err := c.Leer(ctx)
	if err != nil || m.Tema != "finca/lote1/humedad" || string(m.Datos) != "42.5" || m.QoS != 1 {
		t.Fatalf("%+v %v", m, err)
	}
	if err := c.Publicar(ctx, "finca/lote1/temp", []byte("21"), 0, true); err != nil {
		t.Fatal(err)
	}
	m, err = c.Leer(ctx)
	if err != nil || string(m.Datos) != "21" {
		t.Fatalf("qos0 %+v %v", m, err)
	}
	if err := c.Publicar(ctx, "finca/+/humedad", []byte("x"), 0, false); err == nil {
		t.Fatal("comodín en publicación debió rechazarse")
	}
	if err := c.Publicar(ctx, "finca/x", []byte("x"), 2, false); err == nil {
		t.Fatal("QoS2 fuera del subconjunto debió rechazarse")
	}
	_ = binary.BigEndian
}

func TestCoincide(t *testing.T) {
	casos := []struct {
		filtro, tema string
		esperado     bool
	}{
		{"finca/+/humedad", "finca/lote1/humedad", true},
		{"finca/+/humedad", "finca/lote1/temp", false},
		{"finca/#", "finca/lote1/humedad", true},
		{"finca/#", "otra/x", false},
		{"finca/lote1", "finca/lote1", true},
		{"finca/lote1", "finca/lote1/x", false},
		{"#", "lo/que/sea", true},
		{"finca/+", "finca/lote1/x", false},
	}
	for _, c := range casos {
		if Coincide(c.filtro, c.tema) != c.esperado {
			t.Errorf("%s vs %s", c.filtro, c.tema)
		}
	}
}
