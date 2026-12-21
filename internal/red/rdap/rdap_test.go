package rdap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

const dominioJSON = `{
 "objectClassName":"domain","handle":"DOM-1","ldhName":"ejemplo.co",
 "status":["active"],
 "events":[{"eventAction":"registration","eventDate":"2020-01-15T00:00:00Z"},
           {"eventAction":"expiration","eventDate":"2027-01-15T00:00:00Z"}],
 "entities":[{"handle":"REG-1","roles":["registrar"],
   "vcardArray":["vcard",[["version",{},"text","4.0"],["fn",{},"text","Registrador Ejemplo S.A."],["email",{},"text","abuse@ejemplo.co"]]]}],
 "nameservers":[{"ldhName":"ns1.ejemplo.co"},{"ldhName":"ns2.ejemplo.co"}],
 "secureDNS":{"delegationSigned":true}
}`

func TestDominioEIP(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/domain/ejemplo.co", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rdap+json")
		w.Write([]byte(dominioJSON))
	})
	mux.HandleFunc("/ip/93.184.216.34", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"handle":"NET-1","name":"RED-EJEMPLO","startAddress":"93.184.216.0","endAddress":"93.184.216.255","country":"US","status":["active"]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	c := &Cliente{Base: srv.URL}
	d, err := c.Dominio(context.Background(), "Ejemplo.CO")
	if err != nil {
		t.Fatal(err)
	}
	venc, ok := d.Vencimiento()
	if !ok || venc.Year() != 2027 || d.Registrador() != "Registrador Ejemplo S.A." ||
		len(d.ServidoresNS) != 2 || !d.DNSSEC || d.Entidades[0].Correo != "abuse@ejemplo.co" {
		t.Fatalf("%+v", d)
	}
	red, err := c.IP(context.Background(), "93.184.216.34")
	if err != nil || red.Nombre != "RED-EJEMPLO" || red.Pais != "US" {
		t.Fatalf("%+v %v", red, err)
	}
}
