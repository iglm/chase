package agent

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/iglm/chase/internal/budget"
	"github.com/iglm/chase/internal/documentos"
	"github.com/iglm/chase/internal/filita"
	"github.com/iglm/chase/internal/session"
)

func agenteDocumentos() *Agent {
	return &Agent{Sessions: session.New(""), Limits: budget.Default()}
}

// Lo no soportado se declara en el preflight y nunca toca la filita.
func TestDocumentoNoSoportadoNoSeEncola(t *testing.T) {
	a := agenteDocumentos()
	rep, err := a.AnswerDocumentInSession("s1", "x.bin", []byte{1, 2, 3}, "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rep.Text, "Ya lo leí") || !strings.Contains(rep.Text, "todavía no lo leo") {
		t.Fatalf("rechazo no declarado: %q", rep.Text)
	}
	if got := a.documentosHolder().flujo.Cola.Resumen(); got != "pendientes 0, listas 0, fallidas 0" {
		t.Fatalf("lo rechazado tocó la filita: %s", got)
	}
}

// Sin OCR real, la imagen se declara y no se encola ni queda analizando.
func TestDocumentoImagenSinOCRDeclara(t *testing.T) {
	a := agenteDocumentos()
	rep, err := a.AnswerDocumentInSession("s1", "factura.jpg", []byte{0xff, 0xd8, 0xff, 1}, "¿cuánto es el total?")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep.Text, "OCR no está instalado") || strings.Contains(rep.Text, "Ya lo leí") {
		t.Fatalf("imagen sin OCR mal declarada: %q", rep.Text)
	}
	if got := a.documentosHolder().flujo.Cola.Resumen(); got != "pendientes 0, listas 0, fallidas 0" {
		t.Fatalf("la imagen sin OCR se encoló: %s", got)
	}
}

// El mismo archivo dos veces: un solo proceso (hash), estado final
// completada, y el segundo hilo recupera el texto para seguir.
func TestDocumentoReenvioIdempotente(t *testing.T) {
	a := agenteDocumentos()
	csv := []byte("distrito,estado\nRio Pijao,avanza con 95 hectareas\n")
	rep1, err := a.AnswerDocumentInSession("s1", "seguimiento.csv", csv, "")
	if err != nil || !strings.Contains(rep1.Text, "Ya lo leí") {
		t.Fatalf("primera lectura: err=%v rep=%q", err, rep1.Text)
	}
	rep2, err := a.AnswerDocumentInSession("s2", "seguimiento.csv", csv, "")
	if err != nil || !strings.Contains(rep2.Text, "Ya lo leí") {
		t.Fatalf("reenvío: err=%v rep=%q", err, rep2.Text)
	}
	id := filita.IDDe(string(documentos.RutaTabla), csv)
	m, ok := a.documentosHolder().flujo.Cola.Buscar(id)
	if !ok || m.Estado != filita.Completada || m.Intentos != 1 {
		t.Fatalf("misión no idempotente: ok=%v %+v", ok, m)
	}
	if got := a.documentosHolder().flujo.Cola.Resumen(); got != "pendientes 0, listas 1, fallidas 0" {
		t.Fatalf("resumen: %s", got)
	}
	sess := a.Sessions.Get("s2")
	rep3, ok := a.documentAnswer("¿cómo va Rio Pijao según este documento?", false, sess)
	if !ok || !strings.Contains(rep3.Text, "95 hectareas") {
		t.Fatalf("el reenvío no restauró el hilo: ok=%v rep=%q", ok, rep3.Text)
	}
}

// Un fallo de extracción cierra fallida con motivo, y el reenvío
// declara el intento anterior sin reprocesar ni decir «ya lo leí».
func TestDocumentoFallidoEstadoFinalSinResucitar(t *testing.T) {
	a := agenteDocumentos()
	data := []byte("%PDF-1.4 corrupto sin objetos")
	rep1, err := a.AnswerDocumentInSession("s1", "roto.pdf", data, "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rep1.Text, "Ya lo leí") || !strings.Contains(rep1.Text, "No pude leer") {
		t.Fatalf("fallo no declarado: %q", rep1.Text)
	}
	rep2, err := a.AnswerDocumentInSession("s1", "roto.pdf", data, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rep2.Text, "Ya lo intenté y falló") || strings.Contains(rep2.Text, "Ya lo leí") {
		t.Fatalf("reenvío fallido mal declarado: %q", rep2.Text)
	}
	id := filita.IDDe(string(documentos.RutaPDF), data)
	m, ok := a.documentosHolder().flujo.Cola.Buscar(id)
	if !ok || m.Estado != filita.Fallida || m.Intentos != 1 || m.Motivo == "" {
		t.Fatalf("misión fallida no final/idempotente: ok=%v %+v", ok, m)
	}
}

// PDF escaneado (imagen, sin texto): se declara escaneado y jamás
// «ya lo leí» sobre la ficha.
func TestDocumentoPDFEscaneadoNuncaYaLei(t *testing.T) {
	a := agenteDocumentos()
	rep, err := a.AnswerDocumentInSession("s1", "escaneado.pdf", pdfEscaneadoDePrueba(), "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rep.Text, "Ya lo leí") || !strings.Contains(rep.Text, "escaneado") {
		t.Fatalf("escaneado mal declarado: %q", rep.Text)
	}
	if got := a.documentosHolder().flujo.Cola.Resumen(); got != "pendientes 0, listas 0, fallidas 1" {
		t.Fatalf("escaneado sin estado final: %s", got)
	}
}

// Reenvíos concurrentes del mismo documento desde varios chats:
// un solo proceso, todos salen con estado final y texto en el hilo.
func TestDocumentoConcurrenteMismoHash(t *testing.T) {
	a := agenteDocumentos()
	a.ensureShared()
	csv := []byte("lote,kilos\nLote-3,100\n")
	var wg sync.WaitGroup
	errs := make(chan string, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			clon := a.CloneForParallelChat()
			rep, err := clon.AnswerDocumentInSession(fmt.Sprintf("s%d", i), "lotes.csv", csv, "")
			if err != nil || !strings.Contains(rep.Text, "Ya lo leí") {
				errs <- fmt.Sprintf("chat %d: err=%v rep=%q", i, err, rep.Text)
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatal(e)
	}
	id := filita.IDDe(string(documentos.RutaTabla), csv)
	m, ok := a.documentosHolder().flujo.Cola.Buscar(id)
	if !ok || m.Estado != filita.Completada || m.Intentos != 1 {
		t.Fatalf("concurrencia reprocesó: ok=%v %+v", ok, m)
	}
}

func pdfEscaneadoDePrueba() []byte {
	type obj struct {
		num  int
		body string
	}
	stream := func(dict, data string) string {
		return fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", dict, len(data), data)
	}
	objs := []obj{
		{1, "<< /Type /Catalog /Pages 2 0 R >>"},
		{2, "<< /Type /Pages /Kids [5 0 R] /Count 1 >>"},
		{4, "<< /Title (Escaneado) >>"},
		{5, "<< /Type /Page /Parent 2 0 R /Contents 6 0 R /Resources << /XObject << /Im1 7 0 R >> >> >>"},
		{6, stream("", "q 612 0 0 792 0 0 cm /Im1 Do Q")},
		{7, stream("/Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8", "\x00")},
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := map[int]int{}
	for _, o := range objs {
		offsets[o.num] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", o.num, o.body)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 8\n0000000000 65535 f \n")
	for n := 1; n <= 7; n++ {
		fmt.Fprintf(&b, "%010d 00000 n \n", offsets[n])
	}
	fmt.Fprintf(&b, "trailer\n<< /Size 8 /Root 1 0 R /Info 4 0 R >>\nstartxref\n%d\n%%%%EOF\n", xref)
	return b.Bytes()
}
