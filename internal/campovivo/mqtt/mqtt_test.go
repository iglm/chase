package mqtt

import (
	"bufio"
	"bytes"
	"net"
	"testing"
	"time"
)

func TestCodificacionSintetica(t *testing.T) {
	// Longitud restante: 321 = 0xC1 0x02 (ejemplo de la spec MQTT).
	b, err := CodificarLongitudRestante(321)
	if err != nil || !bytes.Equal(b, []byte{0xC1, 0x02}) {
		t.Fatalf("longitud 321 = % x", b)
	}
	// CONNECT conocido: cabecera 0x10, protocolo MQTT nivel 4.
	conn, err := PaqueteConnect("chase-campo", "", "", 60)
	if err != nil || conn[0] != 0x10 || !bytes.Contains(conn, []byte("MQTT")) || !bytes.Contains(conn, []byte("chase-campo")) {
		t.Fatalf("connect: % x err=%v", conn, err)
	}
	// PUBLISH QoS1 ida y vuelta por el parser.
	pub, err := PaquetePublish("finca/lote1/lluvia", []byte("12.5"), 1, 42, false)
	if err != nil {
		t.Fatal(err)
	}
	p, err := LeerPaquete(bufio.NewReader(bytes.NewReader(pub)))
	if err != nil || p.Topico != "finca/lote1/lluvia" || string(p.Payload) != "12.5" || p.PacketID != 42 {
		t.Fatalf("publish parseado: %+v err=%v", p, err)
	}
	if _, err := PaquetePublish("finca/+/lluvia", nil, 0, 0, false); err == nil {
		t.Fatal("publicar con comodín debe fallar")
	}
	// Comodines.
	casos := []struct {
		filtro, topico string
		esperado       bool
	}{
		{"finca/+/lluvia", "finca/lote1/lluvia", true},
		{"finca/+/lluvia", "finca/lote1/suelo/humedad", false},
		{"finca/#", "finca/lote1/suelo/humedad", true},
		{"finca/#", "otra/lote1", false},
		{"finca/lote1", "finca/lote1", true},
	}
	for _, c := range casos {
		if CoincideTopico(c.filtro, c.topico) != c.esperado {
			t.Fatalf("coincide %q %q", c.filtro, c.topico)
		}
	}
	if err := ValidarFiltro("finca/#/lluvia"); err == nil {
		t.Fatal("# en el medio debe fallar")
	}
}

// Broker falso mínimo sobre net.Pipe: CONNACK, PUBACK, SUBACK + PUBLISH.
func TestClienteContraBrokerFalso(t *testing.T) {
	clienteConn, brokerConn := net.Pipe()
	go func() {
		r := bufio.NewReader(brokerConn)
		for {
			p, err := LeerPaquete(r)
			if err != nil {
				return
			}
			switch p.Tipo {
			case pktConnect:
				brokerConn.Write([]byte{0x20, 0x02, 0x00, 0x00}) // CONNACK ok
			case pktPublish:
				if (p.Flags>>1)&0x3 == 1 {
					brokerConn.Write([]byte{0x40, 0x02, byte(p.PacketID >> 8), byte(p.PacketID)})
				}
			case pktSubscribe:
				brokerConn.Write([]byte{0x90, 0x03, byte(p.PacketID >> 8), byte(p.PacketID), 0x01})
				// y enseguida un mensaje del sensor
				msg, _ := PaquetePublish("finca/lote1/lluvia", []byte("12.5"), 0, 0, false)
				brokerConn.Write(msg)
			case pktDisconnect:
				return
			}
		}
	}()
	c := NuevoCliente(clienteConn)
	if err := c.Conectar("chase-campo", "", "", 60, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	if err := c.Publicar("finca/lote1/comando", []byte("leer"), 1, false, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	if err := c.Suscribir("finca/+/lluvia", 1, 5*time.Second); err != nil {
		t.Fatal(err)
	}
	msg, err := c.LeerMensaje(5 * time.Second)
	if err != nil || msg.Topico != "finca/lote1/lluvia" || string(msg.Payload) != "12.5" {
		t.Fatalf("mensaje sensor: %+v err=%v", msg, err)
	}
	_ = c.Cerrar()
}
