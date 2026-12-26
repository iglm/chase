package modulos

import (
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mockDNSServerLote09(t *testing.T) string {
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
			go func(c net.Conn) {
				defer c.Close()
				var cab [2]byte
				if _, err := io.ReadFull(c, cab[:]); err != nil {
					return
				}
				q := make([]byte, binary.BigEndian.Uint16(cab[:]))
				if _, err := io.ReadFull(c, q); err != nil {
					return
				}
				if len(q) < 12 {
					return
				}
				pos := 12
				for pos < len(q) && q[pos] != 0 {
					pos += int(q[pos]) + 1
				}
				pos++
				if pos+4 > len(q) {
					return
				}
				pregunta := q[12 : pos+4]
				rdata := []byte{93, 184, 216, 34}
				resp := make([]byte, 12)
				copy(resp, q[:2])
				resp[2], resp[3] = 0x81, 0x80
				binary.BigEndian.PutUint16(resp[4:], 1)
				binary.BigEndian.PutUint16(resp[6:], 1)
				resp = append(resp, pregunta...)
				resp = append(resp, 0xc0, 0x0c)
				var cola [10]byte
				binary.BigEndian.PutUint16(cola[0:], 1)
				binary.BigEndian.PutUint16(cola[2:], 1)
				binary.BigEndian.PutUint32(cola[4:], 300)
				binary.BigEndian.PutUint16(cola[8:], uint16(len(rdata)))
				resp = append(resp, cola[:]...)
				resp = append(resp, rdata...)

				var out [2]byte
				binary.BigEndian.PutUint16(out[:], uint16(len(resp)))
				c.Write(out[:])
				c.Write(resp)
			}(conn)
		}
	}()
	return ln.Addr().String()
}

func TestLote09(t *testing.T) {
	dir := t.TempDir()

	// Unknown command returns handled=false.
	if out, ok, err := runLote09("no-existe-lote09", nil); ok || err != nil || out != "" {
		t.Fatalf("comando desconocido = (%q, %v, %v), want (\"\", false, nil)", out, ok, err)
	}

	// Verify helpLote09 lists all 9 commands.
	for _, cmd := range []string{
		"parsers-validar",
		"red-dns",
		"red-graphql",
		"red-http-get",
		"red-mqtt-coincide",
		"red-ping-tcp",
		"red-rdap-dominio",
		"red-rest-get",
		"red-robots-check",
	} {
		if !strings.Contains(helpLote09, "chase modulos "+cmd) {
			t.Fatalf("helpLote09 no lista %q", cmd)
		}
	}

	// Local TCP DNS server.
	dnsAddr := mockDNSServerLote09(t)

	// Local HTTP test server for GraphQL, httpreintentos, and REST.
	gqlSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"data":{"hola":"mundo"}}`))
	}))
	defer gqlSrv.Close()

	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok-http"))
	}))
	defer httpSrv.Close()

	restSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"estado":"activo"}`))
	}))
	defer restSrv.Close()

	// Local TCP listener for pingtcp.
	tcpLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcpLn.Close()
	go func() {
		for {
			conn, err := tcpLn.Accept()
			if err != nil {
				return
			}
			conn.Close()
		}
	}()

	// Fixture files for RDAP and robots.txt.
	rdapPath := filepath.Join(dir, "dominio.json")
	rdapJSON := `{
		"ldhName": "ejemplo.co",
		"handle": "DOM-1",
		"status": ["active"],
		"events": [{"eventAction": "expiration", "eventDate": "2028-01-01T00:00:00Z"}],
		"entities": [{"handle": "REG-1", "roles": ["registrar"], "vcardArray": ["vcard", [["fn", {}, "text", "MiReg"]]]}],
		"nameservers": [{"ldhName": "ns1.ejemplo.co"}],
		"secureDNS": {"delegationSigned": true}
	}`
	if err := os.WriteFile(rdapPath, []byte(rdapJSON), 0o600); err != nil {
		t.Fatal(err)
	}

	robotsPath := filepath.Join(dir, "robots.txt")
	robotsTxt := "User-agent: *\nDisallow: /privado/\nAllow: /privado/publico\nCrawl-delay: 2\n"
	if err := os.WriteFile(robotsPath, []byte(robotsTxt), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		cmd  string
		args []string
		want string
	}{
		{"parsers-validar", "parsers-validar", []string{"leido", "p1", "Texto citado"}, "OK: salida válida (leido)"},
		{"red-dns", "red-dns", []string{"A", "ejemplo.co.", dnsAddr, "tcp"}, "93.184.216.34"},
		{"red-graphql", "red-graphql", []string{gqlSrv.URL, "{ hola }"}, `"hola":"mundo"`},
		{"red-http-get", "red-http-get", []string{httpSrv.URL, "2"}, "ok-http"},
		{"red-mqtt-coincide", "red-mqtt-coincide", []string{"sensores/+/temp", "sensores/finca1/temp"}, "coincide=true"},
		{"red-ping-tcp", "red-ping-tcp", []string{tcpLn.Addr().String(), "2"}, "2/2 exitos"},
		{"red-rdap-dominio", "red-rdap-dominio", []string{rdapPath}, "dominio=ejemplo.co"},
		{"red-rest-get", "red-rest-get", []string{restSrv.URL}, `"estado":"activo"`},
		{"red-robots-check", "red-robots-check", []string{robotsPath, "chasebot", "/privado/secreto"}, "permitido=false espera=2s"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, ok, err := runLote09(tc.cmd, tc.args)
			if !ok {
				t.Fatalf("runLote09(%q) no reconoció el comando", tc.cmd)
			}
			if err != nil {
				t.Fatalf("runLote09(%q, %v) error: %v", tc.cmd, tc.args, err)
			}
			if !strings.Contains(out, tc.want) {
				t.Fatalf("runLote09(%q, %v) = %q, want substring %q", tc.cmd, tc.args, out, tc.want)
			}
		})
	}
}
