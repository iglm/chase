package modulos

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/utilidades/calendario"
	"github.com/iglm/chase/internal/utilidades/compresion"
	"github.com/iglm/chase/internal/utilidades/contactos"
	"github.com/iglm/chase/internal/utilidades/correo"
)

func TestModulosBatch2(t *testing.T) {
	dir := t.TempDir()

	// Create tiny valid .ics, .zip, .vcf, .eml fixtures.
	icsPath := filepath.Join(dir, "ev.ics")
	ics := calendario.Generar([]calendario.Evento{{UID: "1", Titulo: "Reunión", Inicio: time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)}}, "Chase")
	if err := os.WriteFile(icsPath, []byte(ics), 0o600); err != nil {
		t.Fatal(err)
	}

	zipBytes, err := compresion.CrearZIP([]compresion.Archivo{{Nombre: "hola.txt", Datos: []byte("ok")}})
	if err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(dir, "a.zip")
	if err := os.WriteFile(zipPath, zipBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	vcf, err := contactos.Generar(contactos.Contacto{Nombre: "Ana Pérez"})
	if err != nil {
		t.Fatal(err)
	}
	vcfPath := filepath.Join(dir, "c.vcf")
	if err := os.WriteFile(vcfPath, []byte(vcf), 0o600); err != nil {
		t.Fatal(err)
	}

	emlBytes, err := correo.Componer(correo.Mensaje{De: "a@example.com", Para: []string{"b@example.com"}, Asunto: "Prueba", Texto: "Hola"})
	if err != nil {
		t.Fatal(err)
	}
	emlPath := filepath.Join(dir, "m.eml")
	if err := os.WriteFile(emlPath, emlBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		args []string
		want string
	}{
		{[]string{"lamina-bruta", "20", "0.8"}, "25.00 mm"},
		{[]string{"fenologia", "cafe"}, "—"},
		{[]string{"costo-nutriente", "2300", "46", "N"}, "5000.00 /kg N"},
		{[]string{"cron-next", "0 9 * * *"}, "T"},
		{[]string{"ics-leer", icsPath}, "Reunión"},
		{[]string{"zip-listar", zipPath}, "hola.txt"},
		{[]string{"vcf-leer", vcfPath}, "Ana Pérez"},
		{[]string{"totp-secreto"}, ""},
		{[]string{"eml-leer", emlPath}, "Prueba"},
		{[]string{"sha256", "hola"}, "b221d9dbb083a7f33428d7c2a3c3198ae925614d70210e28716ccaa7cd4ddb79"},
		{[]string{"tel-co", "3001234567"}, "+57"},
	}
	for _, tc := range cases {
		out, err := Run(tc.args)
		if err != nil {
			t.Fatalf("Run(%v) error: %v", tc.args, err)
		}
		if tc.want != "" && !strings.Contains(out, tc.want) {
			t.Fatalf("Run(%v) = %q, want %q", tc.args, out, tc.want)
		}
	}
}
