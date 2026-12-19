package flujoevidencia

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Prueba sintética genérica: 50 documentos de dominios mezclados
// (campo, libros, taller, proyectos) con errores sembrados. Nada
// contable: la estructura es la que se cosecha.
func sinteticos() []Documento {
	docs := []Documento{}
	categorias := []string{"campo", "libros", "taller", "proyectos"}
	for i := 1; i <= 40; i++ {
		docs = append(docs, Documento{
			ID: fmt.Sprintf("doc-%02d", i),
			Texto: fmt.Sprintf("referencia: REF-%03d\ncategoria: %s\nfecha: 2026-12-01\nvencimiento: 2027-06-01\nvalor: %d\nresponsable: equipo",
				i, categorias[i%4], i*100),
		})
	}
	// Errores sembrados (10):
	docs = append(docs,
		Documento{ID: "doc-41", Texto: "referencia: REF-001\ncategoria: libros\nfecha: 2026-12-01\nvalor: 100"},                                // duplicado exacto de doc-01? categoria doc-01 = libros (1%4=1)
		Documento{ID: "doc-42", Texto: "referencia: REF-002\ncategoria: taller\nfecha: 2026-12-01\nvalor: 999"},                                // no cuadra valor
		Documento{ID: "doc-43", Texto: "categoria: campo\nfecha: 2026-12-02\nvalor: 500"},                                                      // sin referencia
		Documento{ID: "doc-44", Texto: "referencia: REF-044\nfecha: 2026-12-02\nvalor: 700"},                                                   // sin categoría
		Documento{ID: "doc-45", Texto: "referencia: REF-045\ncategoria: libros\nvalor: 800"},                                                   // sin fecha
		Documento{ID: "doc-46", Texto: "referencia: REF-046\ncategoria: taller\nfecha: 2026-12-03"},                                            // sin valor
		Documento{ID: "doc-47", Texto: "referencia: REF-047\ncategoria: campo\nfecha: 2026-11-01\nvencimiento: 2026-12-01\nvalor: 300"},        // vencido
		Documento{ID: "doc-48", Texto: "referencia: REF-048\ncategoria: proyectos\nfecha: 2026-12-10\nvencimiento: 2027-01-05\nvalor: 400"},    // por vencer
		Documento{ID: "doc-49", Texto: "referencia: REF-049\ncategoria: libros\nfecha: 2026-12-11\nvalor: 1.234.567,89\nclave: no-debe-salir"}, // formato colombiano + secreto
		Documento{ID: "doc-50", Texto: "referencia: REF-003\ncategoria: campo\nfecha: 2026-12-01\nvalor: 300"},                                 // categoría distinta a doc-03 (taller)
	)
	return docs
}

func TestSintetico50Generico(t *testing.T) {
	hoy := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	inicio := time.Now()
	res := Procesar(sinteticos(), hoy)
	duracion := time.Since(inicio)
	if len(res.Registros) != 50 {
		t.Fatalf("registros=%d, quiero 50", len(res.Registros))
	}
	tipos := map[string]int{}
	for _, d := range res.Diferencias {
		tipos[d.Tipo]++
	}
	if tipos["duplicado"] != 1 || tipos["no_cuadra"] != 2 {
		t.Fatalf("diferencias=%v, quiero 1 duplicado y 2 que no cuadran", tipos)
	}
	faltantes := 0
	for _, r := range res.Registros {
		faltantes += len(r.Faltantes)
		if r.DocumentoID == "doc-49" && (!r.TieneValor || r.Valor != 1234567.89) {
			t.Fatalf("formato colombiano mal leído: %+v", r)
		}
		if r.DocumentoID == "doc-46" && r.TieneValor {
			t.Fatal("valor inventado en documento sin valor")
		}
	}
	if faltantes != 4 {
		t.Fatalf("faltantes=%d, quiero 4 sembrados", faltantes)
	}
	if len(res.Vencidos) != 1 || len(res.PorVencer) != 1 {
		t.Fatalf("vencidos=%d porVencer=%d", len(res.Vencidos), len(res.PorVencer))
	}
	if res.Aprobacion != "pendiente_aprobacion_humana" {
		t.Fatalf("aprobación=%q", res.Aprobacion)
	}
	explicacion := res.Explicar()
	if strings.Contains(explicacion, "no-debe-salir") {
		t.Fatal("secreto filtrado en la explicación")
	}
	for _, tcat := range res.Totales {
		if len(tcat.Documentos) == 0 {
			t.Fatalf("total sin evidencia: %+v", tcat)
		}
	}
	t.Logf("50 documentos procesados en %s; diferencias=%d faltantes=%d totales=%d",
		duracion, len(res.Diferencias), faltantes, len(res.Totales))
}

func TestExcelFormulasVivas(t *testing.T) {
	hoy := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	data, err := Procesar(sinteticos(), hoy).Excel()
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	encontrada := false
	for _, f := range zr.File {
		if f.Name != "xl/worksheets/sheet2.xml" {
			continue
		}
		rc, _ := f.Open()
		buf := new(bytes.Buffer)
		_, _ = buf.ReadFrom(rc)
		_ = rc.Close()
		if strings.Contains(buf.String(), "<f>SUMIF(Datos!") {
			encontrada = true
		}
		if strings.Contains(buf.String(), "no-debe-salir") {
			t.Fatal("secreto en el Excel")
		}
	}
	if !encontrada {
		t.Fatal("Resumen sin fórmula SUMIF viva")
	}
}

func TestBandejaCarpetaLocal(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "a.txt"), []byte("referencia: A1\ncategoria: campo\nfecha: 2026-12-01\nvalor: 10"), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "b.md"), []byte("referencia: B1\ncategoria: libros\nfecha: 2026-12-01\nvalor: 20"), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "c.exe"), []byte("ignorado"), 0o600)
	docs, err := LeerCarpeta(dir)
	if err != nil || len(docs) != 2 {
		t.Fatalf("docs=%d err=%v", len(docs), err)
	}
}
