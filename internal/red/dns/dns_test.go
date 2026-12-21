package dns

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

// Servidor DNS local de prueba: responde en loopback según el tipo pedido,
// sin tocar la red real.
func servidorDNS(t *testing.T) string {
	t.Helper()
	// TCP local: el sandbox de pruebas bloquea UDP saliente y el
	// resolvedor de Go habla DNS sobre TCP con prefijo de longitud.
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
			go func(conn net.Conn) {
				defer conn.Close()
				for {
					var cab [2]byte
					if _, err := io.ReadFull(conn, cab[:]); err != nil {
						return
					}
					buf := make([]byte, binary.BigEndian.Uint16(cab[:]))
					if _, err := io.ReadFull(conn, buf); err != nil {
						return
					}
					if resp := responder(buf); resp != nil {
						var salida [2]byte
						binary.BigEndian.PutUint16(salida[:], uint16(len(resp)))
						conn.Write(salida[:])
						conn.Write(resp)
					}
				}
			}(conn)
		}
	}()
	return ln.Addr().String()
}

func nombreWire(nombre string) []byte {
	var out []byte
	for _, parte := range strings.Split(strings.TrimSuffix(nombre, "."), ".") {
		out = append(out, byte(len(parte)))
		out = append(out, parte...)
	}
	return append(out, 0)
}

func responder(q []byte) []byte {
	if len(q) < 12 {
		return nil
	}
	// Saltar el QNAME.
	pos := 12
	for pos < len(q) && q[pos] != 0 {
		pos += int(q[pos]) + 1
	}
	pos++ // cero final
	if pos+4 > len(q) {
		return nil
	}
	qtype := binary.BigEndian.Uint16(q[pos:])
	pregunta := q[12 : pos+4]
	var rdata []byte
	switch qtype {
	case 1: // A
		rdata = []byte{93, 184, 216, 34}
	case 28: // AAAA
		ip := net.ParseIP("2606:2800:21f:cb07:6820:80da:af6b:8b2c").To16()
		rdata = ip
	case 5: // CNAME
		rdata = nombreWire("destino.ejemplo.co.")
	case 15: // MX
		rdata = append([]byte{0, 10}, nombreWire("mail.ejemplo.co.")...)
	case 16: // TXT
		txt := "v=spf1 -all"
		rdata = append([]byte{byte(len(txt))}, txt...)
	case 2: // NS
		rdata = nombreWire("ns1.ejemplo.co.")
	case 33: // SRV
		rdata = append([]byte{0, 10, 0, 5, 0x1f, 0x90}, nombreWire("sip.ejemplo.co.")...) // puerto 8080
	case 12: // PTR
		rdata = nombreWire("host.ejemplo.co.")
	default:
		rdata = []byte{127, 0, 0, 1}
		qtype = 1
	}
	// Nombre consultado, para devolver la cadena CNAME+A como un DNS real
	// (LookupCNAME de Go extrae el CNAME de las respuestas A/AAAA).
	var etiquetas []string
	for i := 12; q[i] != 0; {
		largo := int(q[i])
		etiquetas = append(etiquetas, string(q[i+1:i+1+largo]))
		i += largo + 1
	}
	qname := strings.Join(etiquetas, ".") + "."
	type respuesta struct {
		nombre []byte
		tipo   uint16
		rdata  []byte
	}
	respuestas := []respuesta{{[]byte{0xc0, 0x0c}, qtype, rdata}}
	if strings.HasPrefix(qname, "www.") && (qtype == 1 || qtype == 28) {
		respuestas = []respuesta{
			{[]byte{0xc0, 0x0c}, 5, nombreWire("destino.ejemplo.co.")},
			{nombreWire("destino.ejemplo.co."), qtype, rdata},
		}
	}
	resp := make([]byte, 12)
	copy(resp, q[:2])             // ID
	resp[2], resp[3] = 0x81, 0x80 // respuesta, sin error
	binary.BigEndian.PutUint16(resp[4:], 1)
	binary.BigEndian.PutUint16(resp[6:], uint16(len(respuestas)))
	resp = append(resp, pregunta...)
	for _, r := range respuestas {
		resp = append(resp, r.nombre...)
		var cola [10]byte
		binary.BigEndian.PutUint16(cola[0:], r.tipo)
		binary.BigEndian.PutUint16(cola[2:], 1)   // IN
		binary.BigEndian.PutUint32(cola[4:], 300) // TTL
		binary.BigEndian.PutUint16(cola[8:], uint16(len(r.rdata)))
		resp = append(resp, cola[:]...)
		resp = append(resp, r.rdata...)
	}
	return resp
}

func TestConsultasContraServidorLocal(t *testing.T) {
	c := &Consultor{Servidor: servidorDNS(t), Transporte: "tcp", Timeout: 3 * time.Second}
	ctx := context.Background()
	a, err := c.A(ctx, "ejemplo.co.")
	if err != nil || len(a) != 1 || a[0].String() != "93.184.216.34" {
		t.Fatalf("A: %v %v", a, err)
	}
	aaaa, err := c.AAAA(ctx, "ejemplo.co.")
	if err != nil || len(aaaa) != 1 || !strings.HasPrefix(aaaa[0].String(), "2606:2800") {
		t.Fatalf("AAAA: %v %v", aaaa, err)
	}
	mx, err := c.MX(ctx, "ejemplo.co.")
	if err != nil || len(mx) != 1 || mx[0].Pref != 10 || mx[0].Host != "mail.ejemplo.co." {
		t.Fatalf("MX: %v %v", mx, err)
	}
	txt, err := c.TXT(ctx, "ejemplo.co.")
	if err != nil || len(txt) != 1 || txt[0] != "v=spf1 -all" {
		t.Fatalf("TXT: %v %v", txt, err)
	}
	ns, err := c.NS(ctx, "ejemplo.co.")
	if err != nil || len(ns) != 1 || ns[0].Host != "ns1.ejemplo.co." {
		t.Fatalf("NS: %v %v", ns, err)
	}
	cname, err := c.CNAME(ctx, "www.ejemplo.co.")
	if err != nil || cname != "destino.ejemplo.co." {
		t.Fatalf("CNAME: %v %v", cname, err)
	}
	_, srv, err := c.SRV(ctx, "sip", "tcp", "ejemplo.co.")
	if err != nil || len(srv) != 1 || srv[0].Port != 8080 || srv[0].Target != "sip.ejemplo.co." {
		t.Fatalf("SRV: %v %v", srv, err)
	}
	ptr, err := c.Inverso(ctx, "93.184.216.34")
	if err != nil || len(ptr) != 1 || ptr[0] != "host.ejemplo.co." {
		t.Fatalf("PTR: %v %v", ptr, err)
	}
	lineas, err := c.Consultar(ctx, "MX", "ejemplo.co.")
	if err != nil || len(lineas) != 1 || lineas[0] != "10 mail.ejemplo.co." {
		t.Fatalf("Consultar: %v %v", lineas, err)
	}
	if _, err := c.Consultar(ctx, "AXFR", "ejemplo.co."); err == nil {
		t.Fatal("AXFR debió rechazarse como fuera del subconjunto")
	}
}
