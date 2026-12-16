package connectors

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMailPresetPorDominio(t *testing.T) {
	t.Setenv("CHASE_MAIL_USER", "lucas@gmail.com")
	t.Setenv("CHASE_MAIL_PASSWORD", "clave-de-aplicacion")
	t.Setenv("CHASE_MAIL_HOST", "")
	c := MailFromEnv()
	if c.Host != "imap.gmail.com" || c.Port != 993 || !c.TLS || !c.Configured() {
		t.Fatalf("preset gmail: %+v", c)
	}
	if strings.Contains(MailCloudText(), "clave-de-aplicacion") {
		t.Fatal("la clave de correo salió en el texto del catálogo")
	}
}

// Servidor IMAP falso: verifica LOGIN, EXAMINE (solo lectura),
// SEARCH UNSEEN y FETCH BODY.PEEK, y que nunca se envía nada que
// modifique el buzón.
func TestMailRecentSoloLectura(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	var comandos []string
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		fmt.Fprint(conn, "* OK listo\r\n")
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			comandos = append(comandos, strings.TrimSpace(line))
			partes := strings.Fields(line)
			if len(partes) < 2 {
				continue
			}
			tag, cmd := partes[0], partes[1]
			switch cmd {
			case "LOGIN", "EXAMINE":
				fmt.Fprintf(conn, "%s OK\r\n", tag)
			case "SEARCH":
				fmt.Fprintf(conn, "* SEARCH 3 7\r\n%s OK\r\n", tag)
			case "FETCH":
				hdr := "From: Luisa <luisa@ejemplo.com>\r\nSubject: =?UTF-8?Q?Cita_m=C3=A9dica?=\r\nDate: Tue, 15 Dec 2026 10:00:00 -0500\r\n\r\n"
				fmt.Fprintf(conn, "* %s FETCH (BODY[HEADER.FIELDS (FROM SUBJECT DATE)] {%d}\r\n%s)\r\n%s OK\r\n", partes[2], len(hdr), hdr, tag)
			case "LOGOUT":
				fmt.Fprintf(conn, "* BYE\r\n%s OK\r\n", tag)
				return
			default:
				fmt.Fprintf(conn, "%s BAD\r\n", tag)
			}
		}
	}()
	c := MailConfig{
		Host: "127.0.0.1", Port: 1143, User: "lucas@ejemplo.com",
		Pass: "secreta", Mailbox: "INBOX", TLS: false,
		Dial: func(ctx context.Context, addr string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "tcp", ln.Addr().String())
		},
	}
	msgs, err := c.Recent(context.Background(), 5, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 2 || msgs[0].Subject != "Cita médica" || !strings.Contains(msgs[0].From, "Luisa") {
		t.Fatalf("mensajes: %+v", msgs)
	}
	joined := strings.Join(comandos, "\n")
	for _, prohibido := range []string{"STORE", "EXPUNGE", "DELETE", "APPEND", "SELECT "} {
		if strings.Contains(joined, prohibido) {
			t.Fatalf("comando que modifica el buzón: %s\n%s", prohibido, joined)
		}
	}
	if !strings.Contains(joined, "EXAMINE") || !strings.Contains(joined, "BODY.PEEK") {
		t.Fatalf("debe ser EXAMINE + BODY.PEEK:\n%s", joined)
	}
}

func TestWebDAVListYRead(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "lucas" || pass != "clave-app" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.Method {
		case "PROPFIND":
			w.WriteHeader(http.StatusMultiStatus)
			fmt.Fprint(w, `<?xml version="1.0"?><d:multistatus xmlns:d="DAV:">
<d:response><d:href>/dav/</d:href><d:propstat><d:prop><d:displayname>dav</d:displayname><d:resourcetype><d:collection/></d:resourcetype></d:prop></d:propstat></d:response>
<d:response><d:href>/dav/Libros/</d:href><d:propstat><d:prop><d:displayname>Libros</d:displayname><d:resourcetype><d:collection/></d:resourcetype></d:prop></d:propstat></d:response>
<d:response><d:href>/dav/notas.txt</d:href><d:propstat><d:prop><d:displayname>notas.txt</d:displayname><d:getcontentlength>2048</d:getcontentlength><d:resourcetype/></d:prop></d:propstat></d:response>
</d:multistatus>`)
		case http.MethodGet:
			fmt.Fprint(w, "hola nube")
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()
	c := WebDAVConfig{URL: srv.URL + "/dav/", User: "lucas", Pass: "clave-app"}
	items, err := c.List(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || !items[0].Dir || items[0].Name != "Libros" || items[1].Size != 2048 {
		t.Fatalf("items: %+v", items)
	}
	texto, err := c.Read(context.Background(), "notas.txt", 0)
	if err != nil || texto != "hola nube" {
		t.Fatalf("read: %q %v", texto, err)
	}
	// http público sin TLS se rechaza.
	mala := WebDAVConfig{URL: "http://nube.ejemplo.com/dav/", User: "u", Pass: "p"}
	if _, err := mala.List(context.Background(), ""); err == nil {
		t.Fatal("WebDAV http público debió rechazarse")
	}
}

func TestTailscaleCLIYAPI(t *testing.T) {
	c := TailscaleConfig{Run: func(ctx context.Context, name string, args ...string) ([]byte, error) {
		if name != "tailscale" || strings.Join(args, " ") != "status --json" {
			return nil, fmt.Errorf("comando inesperado: %s %v", name, args)
		}
		return []byte(`{"BackendState":"Running","Self":{"HostName":"pc-lucas","TailscaleIPs":["100.101.1.2"],"Online":true},"Peer":{"k1":{"HostName":"servidor","TailscaleIPs":["100.115.218.51"],"Online":true,"OS":"linux"}}}`), nil
	}}
	s, err := c.Status(context.Background())
	if err != nil || !strings.Contains(s, "conectado") || !strings.Contains(s, "servidor") || !strings.Contains(s, "100.115.218.51") {
		t.Fatalf("status CLI: %q %v", s, err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/api/v2/tailnet/ejemplo.com/devices") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		fmt.Fprint(w, `{"devices":[{"name":"celular.ejemplo.com","hostname":"celular","addresses":["100.90.1.3"],"os":"android","lastSeen":"2026-12-15T23:00:00Z"}]}`)
	}))
	defer srv.Close()
	api := TailscaleConfig{APIKey: "tskey-secreta", Tailnet: "ejemplo.com", APIBase: srv.URL, PreferAPI: true}
	s, err = api.Status(context.Background())
	if err != nil || !strings.Contains(s, "celular") || strings.Contains(s, "tskey-secreta") {
		t.Fatalf("status API: %q %v", s, err)
	}
}

func TestRcloneSoloLectura(t *testing.T) {
	run := func(ctx context.Context, name string, args ...string) ([]byte, error) {
		joined := strings.Join(args, " ")
		for _, prohibido := range []string{"copy", "move", "delete", "sync", "purge"} {
			if strings.Contains(joined, prohibido) {
				return nil, fmt.Errorf("comando prohibido: %s", joined)
			}
		}
		switch {
		case joined == "listremotes":
			return []byte("drive:\nnextcloud:\n"), nil
		case strings.HasPrefix(joined, "lsf drive:"):
			return []byte("Libros/\nnotas.txt\n"), nil
		}
		return nil, fmt.Errorf("inesperado: %s", joined)
	}
	remotes, err := rcloneRemotes(context.Background(), run)
	if err != nil || len(remotes) != 2 || remotes[0] != "drive" {
		t.Fatalf("remotes: %v %v", remotes, err)
	}
	names, err := rcloneList(context.Background(), run, "drive", "")
	if err != nil || len(names) != 2 {
		t.Fatalf("list: %v %v", names, err)
	}
	if _, err := rcloneList(context.Background(), run, "-malo", ""); err == nil {
		t.Fatal("remoto con guión inicial debió rechazarse")
	}
}
