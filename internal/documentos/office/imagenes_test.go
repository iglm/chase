package office

import (
	"archive/zip"
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

func pngDePrueba(t *testing.T, ancho, alto int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	for y := 0; y < alto; y++ {
		for x := 0; x < ancho; x++ {
			img.Set(x, y, color.RGBA{0, 158, 115, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func jpegDePrueba(t *testing.T, ancho, alto int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func entradasZip(t *testing.T, datos []byte) map[string][]byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(datos), int64(len(datos)))
	if err != nil {
		t.Fatalf("zip inválido: %v", err)
	}
	entradas := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if _, err := buf.ReadFrom(rc); err != nil {
			t.Fatal(err)
		}
		rc.Close()
		if _, dup := entradas[f.Name]; dup {
			t.Fatalf("entrada duplicada en el zip: %s", f.Name)
		}
		entradas[f.Name] = buf.Bytes()
	}
	return entradas
}

func contiene(t *testing.T, donde, texto string, fragmentos ...string) {
	t.Helper()
	for _, f := range fragmentos {
		if !strings.Contains(texto, f) {
			t.Errorf("%s no contiene %q:\n%s", donde, f, texto)
		}
	}
}

func TestWordConImagenesPNGYJPEG(t *testing.T) {
	pngDatos := pngDePrueba(t, 720, 380)
	jpgDatos := jpegDePrueba(t, 100, 50)
	var buf bytes.Buffer
	err := EscribirWord(&buf, DocumentoWord{
		Titulo: "Informe con gráficos",
		Elementos: []ElementoWord{
			TituloWord(1, "Ventas"),
			ImagenWord(pngDatos, `Ventas "Q1" & <cierre>`),
			ParrafoWord("Entre gráficos."),
			ImagenWord(jpgDatos, "Foto del lote"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	entradas := entradasZip(t, buf.Bytes())
	if !bytes.Equal(entradas["word/media/image1.png"], pngDatos) {
		t.Error("word/media/image1.png no es el PNG incrustado")
	}
	if !bytes.Equal(entradas["word/media/image2.jpg"], jpgDatos) {
		t.Error("word/media/image2.jpg no es el JPEG incrustado")
	}
	contiene(t, "[Content_Types].xml", string(entradas["[Content_Types].xml"]),
		`<Default Extension="png" ContentType="image/png"/>`,
		`<Default Extension="jpg" ContentType="image/jpeg"/>`)
	contiene(t, "word/_rels/document.xml.rels", string(entradas["word/_rels/document.xml.rels"]),
		`<Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/image1.png"/>`,
		`<Relationship Id="rId4" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/image2.jpg"/>`)
	docXML := string(entradas["word/document.xml"])
	contiene(t, "word/document.xml", docXML,
		`xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"`,
		`xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"`,
		`<wp:inline`, `<a:blip r:embed="rId3"/>`, `<a:blip r:embed="rId4"/>`,
		// 720px a 96dpi = 6.86M EMU, escalado al ancho útil de 6in.
		`<wp:extent cx="5486400" cy="2895600"/>`,
		// Descripción escapada como atributo XML.
		`descr="Ventas &#34;Q1&#34; &amp; &lt;cierre&gt;"`)
	if strings.Contains(docXML, `<cierre>`) {
		t.Error("descripción sin escapar en document.xml")
	}

	// Ida y vuelta: LeerWord recupera las imágenes con sus bytes.
	doc, err := LeerWord(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	var imagenes []ElementoWord
	for _, e := range doc.Elementos {
		if e.Tipo == "imagen" {
			imagenes = append(imagenes, e)
		}
	}
	if len(imagenes) != 2 {
		t.Fatalf("imágenes leídas = %d, esperaba 2 (%+v)", len(imagenes), doc.Elementos)
	}
	if !bytes.Equal(imagenes[0].Imagen.Datos, pngDatos) || imagenes[0].Imagen.Descripcion != `Ventas "Q1" & <cierre>` {
		t.Errorf("primera imagen leída incorrecta: descr=%q bytes=%d", imagenes[0].Imagen.Descripcion, len(imagenes[0].Imagen.Datos))
	}
	if !bytes.Equal(imagenes[1].Imagen.Datos, jpgDatos) || imagenes[1].Imagen.Descripcion != "Foto del lote" {
		t.Errorf("segunda imagen leída incorrecta: descr=%q", imagenes[1].Imagen.Descripcion)
	}
	contiene(t, "TextoPlano", doc.TextoPlano(), `[Imagen: Ventas "Q1" & <cierre>]`, "Entre gráficos.")
}

func TestWordSinImagenesNoDeclaraMedia(t *testing.T) {
	var buf bytes.Buffer
	if err := EscribirWord(&buf, DocumentoWord{Elementos: []ElementoWord{ParrafoWord("Hola")}}); err != nil {
		t.Fatal(err)
	}
	entradas := entradasZip(t, buf.Bytes())
	for nombre := range entradas {
		if strings.HasPrefix(nombre, "word/media/") {
			t.Errorf("sin imágenes no debe haber media: %s", nombre)
		}
	}
	if strings.Contains(string(entradas["[Content_Types].xml"]), "image/") {
		t.Error("sin imágenes no debe declararse tipo image/*")
	}
	if strings.Contains(string(entradas["word/_rels/document.xml.rels"]), "relationships/image") {
		t.Error("sin imágenes no debe haber relación image")
	}
}

func TestPresentacionConImagenes(t *testing.T) {
	pngDatos := pngDePrueba(t, 720, 380)
	jpgDatos := jpegDePrueba(t, 200, 100)
	var buf bytes.Buffer
	err := EscribirPresentacion(&buf, Presentacion{
		Titulo: "Charla",
		Diapositivas: []Diapositiva{
			{Titulo: "Ventas", Vinetas: []string{"Subió el precio"},
				Imagenes: []ImagenOffice{
					{Datos: pngDatos, Descripcion: "Gráfico de ventas"},
					{Datos: jpgDatos, Descripcion: "Foto"},
				}},
			{Titulo: "Cierre",
				Imagenes: []ImagenOffice{{Datos: pngDatos, Descripcion: "Repetido"}}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	entradas := entradasZip(t, buf.Bytes())
	for nombre, datos := range map[string][]byte{
		"ppt/media/image1.png": pngDatos,
		"ppt/media/image2.jpg": jpgDatos,
		"ppt/media/image3.png": pngDatos,
	} {
		if !bytes.Equal(entradas[nombre], datos) {
			t.Errorf("%s no contiene los bytes incrustados", nombre)
		}
	}
	contiene(t, "[Content_Types].xml", string(entradas["[Content_Types].xml"]),
		`<Default Extension="png" ContentType="image/png"/>`,
		`<Default Extension="jpg" ContentType="image/jpeg"/>`)
	contiene(t, "slide1 rels", string(entradas["ppt/slides/_rels/slide1.xml.rels"]),
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/slideLayout" Target="../slideLayouts/slideLayout1.xml"/>`,
		`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="../media/image1.png"/>`,
		`<Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="../media/image2.jpg"/>`)
	contiene(t, "slide2 rels", string(entradas["ppt/slides/_rels/slide2.xml.rels"]),
		`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="../media/image3.png"/>`)
	slide1 := string(entradas["ppt/slides/slide1.xml"])
	contiene(t, "slide1.xml", slide1,
		`<p:pic>`, `<a:blip r:embed="rId2"/>`, `<a:blip r:embed="rId3"/>`,
		`descr="Gráfico de ventas"`, "Subió el precio")
	if n := strings.Count(slide1, "<p:pic>"); n != 2 {
		t.Errorf("slide1 con %d p:pic, esperaba 2", n)
	}
	contiene(t, "slide2.xml", string(entradas["ppt/slides/slide2.xml"]),
		`<p:pic>`, `<a:blip r:embed="rId2"/>`, `descr="Repetido"`)

	pres, err := LeerPresentacion(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(pres.Diapositivas) != 2 {
		t.Fatalf("diapositivas = %d", len(pres.Diapositivas))
	}
	d1 := pres.Diapositivas[0]
	if d1.Titulo != "Ventas" || len(d1.Vinetas) != 1 || len(d1.Imagenes) != 2 {
		t.Fatalf("diapositiva 1 leída: %+v", d1)
	}
	if !bytes.Equal(d1.Imagenes[0].Datos, pngDatos) || d1.Imagenes[0].Descripcion != "Gráfico de ventas" ||
		!bytes.Equal(d1.Imagenes[1].Datos, jpgDatos) {
		t.Error("imágenes de la diapositiva 1 no coinciden en ida y vuelta")
	}
	d2 := pres.Diapositivas[1]
	if len(d2.Imagenes) != 1 || !bytes.Equal(d2.Imagenes[0].Datos, pngDatos) {
		t.Errorf("diapositiva 2 leída: %+v", d2)
	}
}

func TestPresentacionSinImagenesNoDeclaraMedia(t *testing.T) {
	var buf bytes.Buffer
	err := EscribirPresentacion(&buf, Presentacion{Diapositivas: []Diapositiva{
		{Titulo: "Solo texto", Vinetas: []string{"Punto"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	entradas := entradasZip(t, buf.Bytes())
	for nombre := range entradas {
		if strings.HasPrefix(nombre, "ppt/media/") {
			t.Errorf("sin imágenes no debe haber media: %s", nombre)
		}
	}
	if strings.Contains(string(entradas["[Content_Types].xml"]), "image/") {
		t.Error("sin imágenes no debe declararse tipo image/*")
	}
	if strings.Contains(string(entradas["ppt/slides/slide1.xml"]), "<p:pic>") {
		t.Error("sin imágenes no debe haber p:pic")
	}
}

func TestImagenesInvalidasRechazadasSinEscribir(t *testing.T) {
	pngValido := pngDePrueba(t, 10, 10)
	gigante := make([]byte, MaxImagenOfficeBytes+1)
	copy(gigante, pngValido)
	casos := []struct {
		nombre string
		datos  []byte
	}{
		{"vacía", nil},
		{"gif no soportado", []byte("GIF89a\x01\x00\x01\x00\x80\x00\x00\x00\x00\x00\xff\xff\xff!\xf9\x04\x01\x00\x00\x00\x00,\x00\x00\x00\x00\x01\x00\x01\x00\x00\x02\x02D\x01\x00;")},
		{"solo magic PNG", []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}},
		{"PNG truncado", pngValido[:len(pngValido)/2]},
		{"solo magic JPEG", []byte{0xFF, 0xD8, 0xFF, 0xE0}},
		{"texto plano", []byte("esto no es una imagen")},
		{"excede tamaño máximo", gigante},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			var bufWord bytes.Buffer
			err := EscribirWord(&bufWord, DocumentoWord{Elementos: []ElementoWord{
				ParrafoWord("Antes"), ImagenWord(tc.datos, "mala"),
			}})
			if err == nil {
				t.Fatal("EscribirWord debió rechazar la imagen")
			}
			if bufWord.Len() != 0 {
				t.Errorf("EscribirWord escribió %d bytes pese al error (zip parcial)", bufWord.Len())
			}
			var bufPPT bytes.Buffer
			err = EscribirPresentacion(&bufPPT, Presentacion{Diapositivas: []Diapositiva{
				{Titulo: "X", Imagenes: []ImagenOffice{{Datos: tc.datos}}},
			}})
			if err == nil {
				t.Fatal("EscribirPresentacion debió rechazar la imagen")
			}
			if bufPPT.Len() != 0 {
				t.Errorf("EscribirPresentacion escribió %d bytes pese al error (zip parcial)", bufPPT.Len())
			}
		})
	}
}

func TestAjustarEMU(t *testing.T) {
	casos := []struct {
		anchoPx, altoPx    int
		maxCx, maxCy       int64
		esperaCx, esperaCy int64
	}{
		{100, 50, 5486400, 6858000, 952500, 476250},    // pequeña: tamaño nativo
		{720, 380, 5486400, 6858000, 5486400, 2895600}, // gráfico: manda el ancho
		{200, 2000, 5486400, 6858000, 685800, 6858000}, // vertical: manda el alto
		{1, 10000, 5486400, 6858000, 685, 6858000},     // extremo sin colapsar a 0
	}
	for _, tc := range casos {
		cx, cy := ajustarEMU(tc.anchoPx, tc.altoPx, tc.maxCx, tc.maxCy)
		if cx != tc.esperaCx || cy != tc.esperaCy {
			t.Errorf("ajustarEMU(%d,%d) = %d,%d; esperaba %d,%d",
				tc.anchoPx, tc.altoPx, cx, cy, tc.esperaCx, tc.esperaCy)
		}
	}
}
