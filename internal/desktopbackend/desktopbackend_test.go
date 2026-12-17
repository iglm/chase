package desktopbackend

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// D14+D24: guardar con versiones, propuesta por partes sin pisar edición
// manual, restaurar la primera sin perder las demás.
func TestD14D24NotasVersionesDiff(t *testing.T) {
	d := NuevoDocumentos()
	d.Guardar("plan", "N: 100 kg\nP: 50 kg\ntotal: 150\n", "lucas", "")
	d.Guardar("plan", "N: 120 kg\nP: 50 kg\ntotal: 170\n", "lucas", "edición manual")
	d.Guardar("plan", "N: 120 kg\nP: 60 kg\ntotal: 180\n", "lucas", "")
	if len(d.Historial("plan")) != 3 {
		t.Fatal("historial debe tener 3 versiones")
	}
	diff, err := d.DiffEntre("plan", 1, 3)
	if err != nil || !strings.Contains(diff, "-N: 100 kg") || !strings.Contains(diff, "+N: 120 kg") {
		t.Fatalf("diff ilegible: %v %q", err, diff)
	}
	// Propuesta con dos hunks separados; aceptar solo el primero.
	p, err := d.Proponer("plan", "N: 130 kg\nP: 60 kg\ntotal: 999\n")
	if err != nil || len(p.Hunks) != 2 {
		t.Fatalf("propuesta: %v hunks=%d", err, len(p.Hunks))
	}
	v, err := d.Aceptar(p, []int{0}, "chase")
	if err != nil || v.Contenido != "N: 130 kg\nP: 60 kg\ntotal: 180\n" {
		t.Fatalf("aceptar por partes pisó lo no aceptado: %v %q", err, v.Contenido)
	}
	// Restaurar v1 crea v5 sin perder intermedias.
	v, err = d.Restaurar("plan", 1, "lucas")
	if err != nil || v.Numero != 5 || !strings.Contains(v.Contenido, "N: 100") || len(d.Historial("plan")) != 5 {
		t.Fatalf("restaurar: %v %+v", err, v)
	}
	// Propuesta con base vieja se rechaza.
	p2, _ := d.Proponer("plan", "otro\n")
	d.Guardar("plan", "edición posterior\n", "lucas", "")
	if _, err := d.Aceptar(p2, []int{0}, "chase"); err == nil {
		t.Fatal("aceptar con base cambiada debe fallar")
	}
}

// D18: preview PDF, Excel (con cita hoja/fila), GPX y CSV.
func TestD18Preview(t *testing.T) {
	// PDF mínimo con stream comprimido y texto Tj.
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	zw.Write([]byte("BT (Hola finca) Tj ET"))
	zw.Close()
	pdf := fmt.Sprintf("%%PDF-1.4\n1 0 obj<</Type /Page>>endobj\n2 0 obj<</Length %d>>stream\n%sendstream endobj\n", buf.Len(), buf.Bytes())
	vp, err := Previsualizar("informe.pdf", []byte(pdf))
	if err != nil || vp.Tipo != "pdf" || len(vp.Lineas) != 1 || vp.Lineas[0] != "Hola finca" || vp.Citas[0] != "página 1" {
		t.Fatalf("pdf: %v %+v", err, vp)
	}
	// XLSX mínimo construido en memoria.
	var xb bytes.Buffer
	zw2 := zip.NewWriter(&xb)
	w, _ := zw2.Create("xl/workbook.xml")
	w.Write([]byte(`<workbook><sheets><sheet name="Datos"/></sheets></workbook>`))
	w, _ = zw2.Create("xl/sharedStrings.xml")
	w.Write([]byte(`<sst><si><t>lote</t></si><si><t>kilos</t></si></sst>`))
	w, _ = zw2.Create("xl/worksheets/sheet1.xml")
	w.Write([]byte(`<worksheet><sheetData><row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row><row r="2"><c r="A2" t="inlineStr"><is><t>A-1</t></is></c><c r="B2"><v>42</v></c></row></sheetData></worksheet>`))
	zw2.Close()
	vp, err = Previsualizar("cosecha.xlsx", xb.Bytes())
	if err != nil || vp.Lineas[0] != "lote | kilos" || vp.Lineas[1] != "A-1 | 42" || vp.Citas[1] != "hoja Datos fila 2" {
		t.Fatalf("xlsx: %v %+v", err, vp)
	}
	gpx := `<gpx><trk><name>Ruta lote</name><trkseg><trkpt lat="4.1" lon="-75.9"><ele>1500</ele></trkpt><trkpt lat="4.2" lon="-75.8"><ele>1700</ele></trkpt></trkseg></trk></gpx>`
	vp, err = Previsualizar("ruta.gpx", []byte(gpx))
	if err != nil || !strings.Contains(vp.Resumen, "2 puntos") || !strings.Contains(vp.Resumen, "1500–1700") {
		t.Fatalf("gpx: %v %+v", err, vp)
	}
	vp, err = Previsualizar("x.csv", []byte("a,b\n1,2\n"))
	if err != nil || vp.Citas[1] != "fila 2" {
		t.Fatalf("csv: %v %+v", err, vp)
	}
	if _, err := Previsualizar("x.exe", []byte("MZ")); err == nil {
		t.Fatal("extensión sin preview debe dar error honesto")
	}
}

// D20: ninguna afirmación sin fuente o sin etiqueta.
func TestD20Afirmaciones(t *testing.T) {
	buenas := []Afirmacion{
		{Texto: "Precio café subió", Tipo: ConFuente, Fuente: "https://ejemplo.co", Fecha: time.Now(), Certeza: 0.9},
		{Texto: "Total 180 kg", Tipo: Calculada, Formula: "120+60", Certeza: 1},
		{Texto: "Quizá llueva", Tipo: Incierta, Certeza: 0.4},
	}
	if errs := Auditar(buenas); len(errs) != 0 {
		t.Fatalf("auditoría de buenas: %v", errs)
	}
	if !strings.Contains(RenderRespuesta(buenas), "[cálculo: 120+60") || !strings.Contains(RenderRespuesta(buenas), "[incierto") {
		t.Fatal("etiquetas UI ausentes")
	}
	malas := []Afirmacion{
		{Texto: "sin fuente", Tipo: ConFuente, Certeza: 0.9},
		{Texto: "sin fórmula", Tipo: Calculada, Certeza: 1},
		{Texto: "incierta segura", Tipo: Incierta, Certeza: 0.95},
	}
	if errs := Auditar(malas); len(errs) != 3 {
		t.Fatalf("debían fallar 3, fallaron %d", len(errs))
	}
}

// D22: contexto por carpeta, declaración y aislamiento de claves.
func TestD22Proyectos(t *testing.T) {
	ps := NuevosProyectos()
	ps.Registrar(Proyecto{Nombre: "finca-a", Carpeta: "/datos/finca", Instrucciones: "solo A", Permisos: []string{"leer"}})
	ps.Registrar(Proyecto{Nombre: "lote-1", Carpeta: "/datos/finca/lote1"})
	p, ok := ps.ContextoPara("/datos/finca/lote1/nota.md")
	if !ok || p.Nombre != "lote-1" {
		t.Fatalf("prefijo más largo: %+v %v", p, ok)
	}
	if !strings.Contains(p.Declaracion(), "Proyecto: lote-1") {
		t.Fatal("declaración ausente")
	}
	a, _ := ps.ContextoPara("/datos/finca/x.md")
	if a.ClaveMemoria("lote") == p.ClaveMemoria("lote") {
		t.Fatal("claves de memoria mezcladas entre proyectos")
	}
	if ps.Permitido("lote-1", "leer") || !ps.Permitido("finca-a", "leer") {
		t.Fatal("permisos por proyecto mal resueltos")
	}
	if _, ok := ps.ContextoPara("/otra/ruta"); ok {
		t.Fatal("ruta ajena no debe tener proyecto")
	}
}

// D26: trozos, pausa, reanudación tras reapertura, hash y análisis por partes.
func TestD26Adjuntos(t *testing.T) {
	dir := t.TempDir()
	adj := &Adjuntos{Dir: dir}
	datos := bytes.Repeat([]byte("cafe"), 2500) // 10.000 bytes
	sha := sha256.Sum256(datos)
	s, err := adj.Iniciar("sub1", "grande.bin", int64(len(datos)), 3000, hex.EncodeToString(sha[:]))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.EscribirTrozo(0, datos[0:3000]); err != nil {
		t.Fatal(err)
	}
	if err := s.EscribirTrozo(0, datos[0:3000]); err != nil { // idempotente
		t.Fatal(err)
	}
	if s.Progreso() != 0.3 {
		t.Fatalf("progreso %v", s.Progreso())
	}
	if err := s.Pausar(); err != nil {
		t.Fatal(err)
	}
	if err := s.EscribirTrozo(3000, datos[3000:6000]); err == nil {
		t.Fatal("pausada no debe aceptar trozos")
	}
	// Reanudar tras «reinicio»: reabrir desde disco.
	s2, err := adj.Abrir("sub1")
	if err != nil || s2.Estado != Pausada || len(s2.Faltantes()) != 3 {
		t.Fatalf("reapertura: %v %+v faltan=%v", err, s2, s2.Faltantes())
	}
	if err := s2.Reanudar(); err != nil {
		t.Fatal(err)
	}
	for _, off := range s2.Faltantes() {
		fin := off + 3000
		if fin > int64(len(datos)) {
			fin = int64(len(datos))
		}
		if err := s2.EscribirTrozo(off, datos[off:fin]); err != nil {
			t.Fatal(err)
		}
	}
	destino, err := s2.Completar()
	if err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(destino)
	if !bytes.Equal(got, datos) {
		t.Fatal("archivo completado difiere")
	}
	// Hash malo no completa.
	s3, _ := adj.Iniciar("sub2", "malo.bin", 4, 4, strings.Repeat("0", 64))
	s3.EscribirTrozo(0, []byte("hola"))
	if _, err := s3.Completar(); err == nil {
		t.Fatal("sha malo debe rechazar")
	}
	// Análisis por partes.
	partes := 0
	n, err := AnalizarPorPartes(bytes.NewReader(datos), 1000, func(p []byte) error { partes++; return nil })
	if err != nil || n != 10000 || partes != 10 {
		t.Fatalf("por partes: n=%d partes=%d %v", n, partes, err)
	}
}

// D27: colecciones, etiquetas, favoritos, persistencia.
func TestD27Biblioteca(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "bib.json")
	b, err := NuevaBiblioteca(ruta)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100; i++ {
		b.Agregar(Pieza{ID: fmt.Sprint(i), Titulo: fmt.Sprintf("Pieza %d", i), Tipo: "documento",
			Colecciones: []string{"cosecha"}, Etiquetas: []string{fmt.Sprintf("tag-%d", i%5)}})
	}
	b.Etiquetar("7", "urgente")
	b.MarcarFavorita("7", true)
	if got := b.PorEtiqueta("urgente"); len(got) != 1 || got[0].ID != "7" {
		t.Fatalf("por etiqueta: %+v", got)
	}
	if len(b.PorColeccion("cosecha")) != 100 || len(b.Favoritas()) != 1 || len(b.Buscar("pieza 9")) == 0 {
		t.Fatal("colección/favoritos/búsqueda")
	}
	b2, err := NuevaBiblioteca(ruta)
	if err != nil || len(b2.PorEtiqueta("tag-1")) != 20 {
		t.Fatalf("persistencia: %v %d", err, len(b2.PorEtiqueta("tag-1")))
	}
}

// D30: conflicto visible, ambas versiones conservadas.
func TestD30Sync(t *testing.T) {
	base := Manifiesto{"doc.md": "h0", "igual.md": "h0"}
	local := Manifiesto{"doc.md": "hLocal", "igual.md": "h0", "nuevo.md": "hN"}
	remoto := Manifiesto{"doc.md": "hRemoto", "igual.md": "h0"}
	plan := PlanSync(base, local, remoto)
	if len(Conflictos(plan)) != 1 || Conflictos(plan)[0].Ruta != "doc.md" {
		t.Fatalf("plan: %+v", plan)
	}
	dirL, dirR := t.TempDir(), t.TempDir()
	os.WriteFile(filepath.Join(dirL, "doc.md"), []byte("versión local"), 0o644)
	os.WriteFile(filepath.Join(dirL, "nuevo.md"), []byte("nuevo"), 0o644)
	os.WriteFile(filepath.Join(dirR, "doc.md"), []byte("versión remota"), 0o644)
	if err := AplicarSync(plan, dirL, dirR, "portatil"); err != nil {
		t.Fatal(err)
	}
	localB, _ := os.ReadFile(filepath.Join(dirL, "doc.md"))
	confB, err := os.ReadFile(filepath.Join(dirL, "doc.conflicto-portatil.md"))
	if string(localB) != "versión local" || err != nil || string(confB) != "versión remota" {
		t.Fatalf("ambas versiones: %q %q %v", localB, confB, err)
	}
	if _, err := os.Stat(filepath.Join(dirR, "nuevo.md")); err != nil {
		t.Fatal("copia a remoto no aplicada")
	}
	m, err := ManifiestoDeCarpeta(dirL)
	if err != nil || len(m) != 3 {
		t.Fatalf("manifiesto: %v %v", m, err)
	}
}
