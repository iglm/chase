package documentos

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

type entradaZip struct {
	nombre    string
	contenido string
	modo      os.FileMode
}

func hacerZipODF(t *testing.T, entradas []entradaZip) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entradas {
		var w interface{ Write([]byte) (int, error) }
		if e.modo != 0 {
			hdr := &zip.FileHeader{Name: e.nombre, Method: zip.Deflate}
			hdr.SetMode(e.modo)
			f, err := zw.CreateHeader(hdr)
			if err != nil {
				t.Fatal(err)
			}
			w = f
		} else {
			f, err := zw.Create(e.nombre)
			if err != nil {
				t.Fatal(err)
			}
			w = f
		}
		if _, err := w.Write([]byte(e.contenido)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

const nsODF = `xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0" ` +
	`xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0" ` +
	`xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0"`

const contentODT = `<?xml version="1.0" encoding="UTF-8"?>
<office:document-content ` + nsODF + `>
<office:body><office:text>
<text:h text:outline-level="1">Acta de la reunión</text:h>
<text:p>Se acordó vender el <text:span>café</text:span> &amp; el plátano.</text:p>
<text:list>
  <text:list-item><text:p>Revisar la humedad</text:p></text:list-item>
  <text:list-item><text:p>Pagar el transporte</text:p></text:list-item>
</text:list>
<office:annotation><text:p>nota al margen que no va</text:p></office:annotation>
<text:tracked-changes><text:changed-region><text:insertion><text:p>texto borrado que no va</text:p></text:insertion></text:changed-region></text:tracked-changes>
<table:table table:name="Acuerdos">
  <table:table-row>
    <table:table-cell><text:p>concepto</text:p></table:table-cell>
    <table:table-cell><text:p>valor</text:p></table:table-cell>
  </table:table-row>
  <table:table-row>
    <table:table-cell><text:p>transporte</text:p></table:table-cell>
    <table:table-cell office:value-type="float" office:value="500"><text:p>500</text:p></table:table-cell>
  </table:table-row>
</table:table>
<text:p>Cierre<text:s text:c="3"/>con espacios<text:tab/>y tabulador.</text:p>
</office:text></office:body></office:document-content>`

const contentODS = `<?xml version="1.0" encoding="UTF-8"?>
<office:document-content ` + nsODF + `>
<office:body><office:spreadsheet>
<table:table table:name="Cosecha">
  <table:table-row>
    <table:table-cell office:value-type="string"><text:p>producto</text:p></table:table-cell>
    <table:table-cell office:value-type="string"><text:p>kilos</text:p></table:table-cell>
    <table:table-cell office:value-type="string"><text:p>fecha</text:p></table:table-cell>
    <table:table-cell office:value-type="string"><text:p>activo</text:p></table:table-cell>
    <table:table-cell office:value-type="string"><text:p>avance</text:p></table:table-cell>
    <table:table-cell table:number-columns-repeated="16382"/>
  </table:table-row>
  <table:table-row>
    <table:table-cell office:value-type="string"><text:p>café</text:p></table:table-cell>
    <table:table-cell office:value-type="float" office:value="120.5"><text:p>120,5</text:p></table:table-cell>
    <table:table-cell office:value-type="date" office:date-value="2026-12-26"><text:p>26/12/2026</text:p></table:table-cell>
    <table:table-cell office:value-type="boolean" office:boolean-value="true"><text:p>VERDADERO</text:p></table:table-cell>
    <table:table-cell office:value-type="percentage" office:value="0.125"><text:p>12,5 %</text:p></table:table-cell>
  </table:table-row>
  <table:table-row table:number-rows-repeated="2">
    <table:table-cell office:value-type="string"><text:p>plátano</text:p></table:table-cell>
    <table:table-cell office:value-type="float" office:value="80"><text:p>80</text:p></table:table-cell>
  </table:table-row>
  <table:table-row table:number-rows-repeated="1048574">
    <table:table-cell table:number-columns-repeated="16384"/>
  </table:table-row>
</table:table>
<table:table table:name="Notas">
  <table:table-row>
    <table:table-cell office:value-type="string"><text:p>lote</text:p></table:table-cell>
    <table:covered-table-cell/>
    <table:table-cell office:value-type="string"><text:p>Río Pijao</text:p></table:table-cell>
  </table:table-row>
</table:table>
</office:spreadsheet></office:body></office:document-content>`

func odtValido(t *testing.T) []byte {
	t.Helper()
	return hacerZipODF(t, []entradaZip{
		{nombre: "mimetype", contenido: "application/vnd.oasis.opendocument.text"},
		{nombre: "content.xml", contenido: contentODT},
		{nombre: "META-INF/manifest.xml", contenido: "<manifest/>"},
	})
}

func odsValido(t *testing.T) []byte {
	t.Helper()
	return hacerZipODF(t, []entradaZip{
		{nombre: "mimetype", contenido: "application/vnd.oasis.opendocument.spreadsheet"},
		{nombre: "content.xml", contenido: contentODS},
		{nombre: "META-INF/manifest.xml", contenido: "<manifest/>"},
	})
}

func TestLeerODTParrafosListaYTabla(t *testing.T) {
	doc, err := LeerODF("acta.odt", odtValido(t))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Tipo != ODFTexto || doc.Truncado {
		t.Fatalf("tipo/truncado inesperados: %+v", doc)
	}
	esperados := []string{
		"Acta de la reunión",
		"Se acordó vender el café & el plátano.",
		"Revisar la humedad",
		"Pagar el transporte",
		"Cierre con espacios y tabulador.",
	}
	if !reflect.DeepEqual(doc.Parrafos, esperados) {
		t.Fatalf("párrafos inesperados:\n%q\nesperaba:\n%q", doc.Parrafos, esperados)
	}
	if len(doc.Tablas) != 1 || doc.Tablas[0].Nombre != "Acuerdos" {
		t.Fatalf("tabla inesperada: %+v", doc.Tablas)
	}
	filas := [][]string{{"concepto", "valor"}, {"transporte", "500"}}
	if !reflect.DeepEqual(doc.Tablas[0].Filas, filas) {
		t.Fatalf("filas inesperadas: %q", doc.Tablas[0].Filas)
	}
	for _, quiere := range []string{"# Acta de la reunión", "- Revisar la humedad", "transporte\t500"} {
		if !strings.Contains(doc.Texto, quiere) {
			t.Errorf("texto sin %q:\n%s", quiere, doc.Texto)
		}
	}
	for _, noQuiere := range []string{"nota al margen", "texto borrado"} {
		if strings.Contains(doc.Texto, noQuiere) {
			t.Errorf("texto con contenido omitido %q:\n%s", noQuiere, doc.Texto)
		}
	}
}

func TestLeerODSHojasValoresYRepeticiones(t *testing.T) {
	doc, err := LeerODF("cosecha.ods", odsValido(t))
	if err != nil {
		t.Fatal(err)
	}
	if doc.Tipo != ODFHoja || doc.Truncado {
		t.Fatalf("tipo/truncado inesperados: %+v", doc)
	}
	if len(doc.Tablas) != 2 || doc.Tablas[0].Nombre != "Cosecha" || doc.Tablas[1].Nombre != "Notas" {
		t.Fatalf("hojas inesperadas: %+v", doc.Tablas)
	}
	// El relleno repetido de LibreOffice (16382 columnas y más de un
	// millón de filas vacías) no se materializa ni marca truncado;
	// la fila con dato repetida dos veces sí aparece dos veces.
	esperadas := [][]string{
		{"producto", "kilos", "fecha", "activo", "avance"},
		{"café", "120.5", "2026-12-26", "TRUE", "12,5 %"},
		{"plátano", "80"},
		{"plátano", "80"},
	}
	if !reflect.DeepEqual(doc.Tablas[0].Filas, esperadas) {
		t.Fatalf("filas inesperadas:\n%q\nesperaba:\n%q", doc.Tablas[0].Filas, esperadas)
	}
	// La celda cubierta conserva su columna como vacía.
	if !reflect.DeepEqual(doc.Tablas[1].Filas, [][]string{{"lote", "", "Río Pijao"}}) {
		t.Fatalf("hoja Notas inesperada: %q", doc.Tablas[1].Filas)
	}
	for _, quiere := range []string{"[hoja Cosecha]", "café\t120.5\t2026-12-26", "[hoja Notas]"} {
		if !strings.Contains(doc.Texto, quiere) {
			t.Errorf("texto sin %q:\n%s", quiere, doc.Texto)
		}
	}
}

func TestLeerODFVacioYHuecosInteriores(t *testing.T) {
	vacio := hacerZipODF(t, []entradaZip{
		{nombre: "content.xml", contenido: `<?xml version="1.0"?><office:document-content ` + nsODF +
			`><office:body><office:spreadsheet><table:table table:name="Vacia"/></office:spreadsheet></office:body></office:document-content>`},
	})
	doc, err := LeerODS(vacio)
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Tablas) != 1 || len(doc.Tablas[0].Filas) != 0 || doc.Truncado {
		t.Fatalf("hoja vacía inesperada: %+v", doc)
	}

	conHueco := hacerZipODF(t, []entradaZip{
		{nombre: "content.xml", contenido: `<?xml version="1.0"?><office:document-content ` + nsODF +
			`><office:body><office:spreadsheet><table:table table:name="H">` +
			`<table:table-row><table:table-cell><text:p>a</text:p></table:table-cell></table:table-row>` +
			`<table:table-row table:number-rows-repeated="2"><table:table-cell/></table:table-row>` +
			`<table:table-row><table:table-cell><text:p>b</text:p></table:table-cell></table:table-row>` +
			`</table:table></office:spreadsheet></office:body></office:document-content>`},
	})
	doc, err = LeerODS(conHueco)
	if err != nil {
		t.Fatal(err)
	}
	esperadas := [][]string{{"a"}, {}, {}, {"b"}}
	if !reflect.DeepEqual(doc.Tablas[0].Filas, esperadas) {
		t.Fatalf("hueco interior inesperado: %q", doc.Tablas[0].Filas)
	}
}

func TestLeerODFLatin1(t *testing.T) {
	contenido := "<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>" +
		"<office:document-content " + nsODF + "><office:body><office:text>" +
		"<text:p>caf\xe9 y pl\xe1tano</text:p>" +
		"</office:text></office:body></office:document-content>"
	doc, err := LeerODT(hacerZipODF(t, []entradaZip{{nombre: "content.xml", contenido: contenido}}))
	if err != nil {
		t.Fatal(err)
	}
	if len(doc.Parrafos) != 1 || doc.Parrafos[0] != "café y plátano" {
		t.Fatalf("latin-1 mal leído: %q", doc.Parrafos)
	}
}

func TestLeerODFErrores(t *testing.T) {
	sinContent := hacerZipODF(t, []entradaZip{{nombre: "mimetype", contenido: "application/vnd.oasis.opendocument.text"}})
	mimetypeCruzado := hacerZipODF(t, []entradaZip{
		{nombre: "mimetype", contenido: "application/vnd.oasis.opendocument.spreadsheet"},
		{nombre: "content.xml", contenido: contentODT},
	})
	cuerpoCruzado := hacerZipODF(t, []entradaZip{{nombre: "content.xml", contenido: contentODS}})
	xmlRoto := hacerZipODF(t, []entradaZip{{nombre: "content.xml", contenido: "<office:document-content><office:body>"}})
	raizMala := hacerZipODF(t, []entradaZip{{nombre: "content.xml", contenido: "<html><body>hola</body></html>"}})
	traversal := hacerZipODF(t, []entradaZip{
		{nombre: "../fuera.txt", contenido: "x"},
		{nombre: "content.xml", contenido: contentODT},
	})
	absoluta := hacerZipODF(t, []entradaZip{
		{nombre: "/etc/passwd", contenido: "x"},
		{nombre: "content.xml", contenido: contentODT},
	})
	conBarraInvertida := hacerZipODF(t, []entradaZip{
		{nombre: `..\fuera.txt`, contenido: "x"},
		{nombre: "content.xml", contenido: contentODT},
	})
	duplicada := hacerZipODF(t, []entradaZip{
		{nombre: "content.xml", contenido: contentODT},
		{nombre: "content.xml", contenido: contentODT},
	})
	enlace := hacerZipODF(t, []entradaZip{
		{nombre: "enlace", contenido: "/etc/passwd", modo: os.ModeSymlink | 0o777},
		{nombre: "content.xml", contenido: contentODT},
	})

	casos := []struct {
		nombre string
		leer   func() (*DocumentoODF, error)
	}{
		{"vacío", func() (*DocumentoODF, error) { return LeerODT(nil) }},
		{"no zip", func() (*DocumentoODF, error) { return LeerODT([]byte("no soy zip")) }},
		{"sin content.xml", func() (*DocumentoODF, error) { return LeerODT(sinContent) }},
		{"mimetype cruzado", func() (*DocumentoODF, error) { return LeerODT(mimetypeCruzado) }},
		{"cuerpo cruzado", func() (*DocumentoODF, error) { return LeerODT(cuerpoCruzado) }},
		{"xml roto", func() (*DocumentoODF, error) { return LeerODT(xmlRoto) }},
		{"raíz mala", func() (*DocumentoODF, error) { return LeerODT(raizMala) }},
		{"traversal", func() (*DocumentoODF, error) { return LeerODT(traversal) }},
		{"absoluta", func() (*DocumentoODF, error) { return LeerODT(absoluta) }},
		{"barra invertida", func() (*DocumentoODF, error) { return LeerODT(conBarraInvertida) }},
		{"duplicada", func() (*DocumentoODF, error) { return LeerODT(duplicada) }},
		{"enlace simbólico", func() (*DocumentoODF, error) { return LeerODT(enlace) }},
		{"extensión ajena", func() (*DocumentoODF, error) { return LeerODF("libro.xlsx", odsValido(t)) }},
		{"ods leído como odt", func() (*DocumentoODF, error) { return LeerODF("libro.odt", odsValido(t)) }},
		{"odt leído como ods", func() (*DocumentoODF, error) { return LeerODF("acta.ods", odtValido(t)) }},
	}
	for _, c := range casos {
		if _, err := c.leer(); !errors.Is(err, ErrODFInvalido) {
			t.Errorf("%s: error %v, esperaba ErrODFInvalido", c.nombre, err)
		}
	}
}

func TestLeerODFLimitesDuros(t *testing.T) {
	datos := odsValido(t)

	lim := limitesODFDefecto()
	lim.maxPaqueteBytes = 10
	if _, err := leerODF(ODFHoja, datos, lim); !errors.Is(err, ErrODFLimite) {
		t.Errorf("paquete grande: %v", err)
	}

	lim = limitesODFDefecto()
	lim.maxEntradas = 2
	if _, err := leerODF(ODFHoja, datos, lim); !errors.Is(err, ErrODFLimite) {
		t.Errorf("demasiadas entradas: %v", err)
	}

	lim = limitesODFDefecto()
	lim.maxEntradaBytes = 100
	if _, err := leerODF(ODFHoja, datos, lim); !errors.Is(err, ErrODFLimite) {
		t.Errorf("entrada grande: %v", err)
	}

	lim = limitesODFDefecto()
	lim.maxDescomprimido = 100
	if _, err := leerODF(ODFHoja, datos, lim); !errors.Is(err, ErrODFLimite) {
		t.Errorf("descomprimido grande: %v", err)
	}

	lim = limitesODFDefecto()
	lim.maxContentXMLBytes = 100
	if _, err := leerODF(ODFHoja, datos, lim); !errors.Is(err, ErrODFLimite) {
		t.Errorf("content.xml grande: %v", err)
	}
}

func TestLeerODFTruncamientoDeclarado(t *testing.T) {
	lim := limitesODFDefecto()
	lim.maxFilasPorTabla = 2
	lim.maxColumnas = 2
	doc, err := leerODF(ODFHoja, odsValido(t), lim)
	if err != nil {
		t.Fatal(err)
	}
	if !doc.Truncado {
		t.Fatal("debió declarar truncado")
	}
	if len(doc.Tablas[0].Filas) != 2 {
		t.Fatalf("filas no acotadas: %q", doc.Tablas[0].Filas)
	}
	for _, fila := range doc.Tablas[0].Filas {
		if len(fila) > 2 {
			t.Fatalf("columnas no acotadas: %q", fila)
		}
	}

	lim = limitesODFDefecto()
	lim.maxTextoBytes = 20
	doc, err = leerODF(ODFTexto, odtValido(t), lim)
	if err != nil {
		t.Fatal(err)
	}
	if !doc.Truncado || len(doc.Texto) > 20 {
		t.Fatalf("texto no acotado: truncado=%v bytes=%d", doc.Truncado, len(doc.Texto))
	}
}
