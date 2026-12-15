package mailbox

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/iglm/chase/internal/statefile"
)

func testStore(t *testing.T) (*Store, *time.Time) {
	t.Helper()
	now := time.Date(2026, 12, 15, 6, 0, 0, 0, time.UTC)
	s := New(filepath.Join(t.TempDir(), "sub", "mailbox.json"))
	s.Now = func() time.Time { return now }
	return s, &now
}

func TestPermissionsAreExplicitAndThereIsNoSend(t *testing.T) {
	text := PermissionsText()
	for _, want := range []string{"solo lee", ".eml/.mbox", "nunca envía", "credenciales", "no usa la red"} {
		if !strings.Contains(text, want) {
			t.Fatalf("Permissions sin %q: %s", want, text)
		}
	}
	// The package must not even import the machinery to send mail
	// or run commands: the limit is structural, not a promise.
	for _, file := range []string{"mailbox.go", "parse.go"} {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, banned := range []string{"net/smtp", "os/exec", "SendMail", `"net"`} {
			if strings.Contains(string(raw), banned) {
				t.Fatalf("%s importa o usa %q: este paquete nunca envía", file, banned)
			}
		}
	}
}

func TestDraftLifecycle(t *testing.T) {
	s, now := testStore(t)
	draft, err := s.CreateDraft(DraftInput{
		To:      []string{"Julián <julian@example.com>", "julian@example.com"},
		Subject: "Cotización café",
		Body:    "Hola Julián,\r\nadjunto la cotización.",
	})
	if err != nil {
		t.Fatal(err)
	}
	if draft.Status != DraftBorrador {
		t.Fatalf("estado del borrador: %q, solo existe borrador", draft.Status)
	}
	if len(draft.To) != 1 || !strings.Contains(draft.To[0], "julian@example.com") {
		t.Fatalf("destinatarios sin deduplicar: %v", draft.To)
	}
	if strings.Contains(draft.Body, "\r") {
		t.Fatalf("cuerpo con CR sin normalizar: %q", draft.Body)
	}
	*now = now.Add(time.Hour)
	subject := "Cotización café y plátano"
	updated, err := s.UpdateDraft("cotizacion cafe", DraftPatch{Subject: &subject})
	if err != nil || updated.Subject != subject || !updated.UpdatedAt.Equal(*now) {
		t.Fatalf("actualizar borrador mal: %+v err=%v", updated, err)
	}
	hits, err := s.ListDrafts("platano")
	if err != nil || len(hits) != 1 || hits[0].ID != draft.ID {
		t.Fatalf("buscar borradores mal: %+v err=%v", hits, err)
	}
	// On disk: versioned, 0600, Spanish fields, estado borrador.
	info, err := os.Stat(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permisos: %v, quiero 0600", info.Mode().Perm())
	}
	raw, _ := os.ReadFile(s.Path)
	if v, ok := statefile.PeekSchemaVersion(raw); !ok || v != SchemaVersion {
		t.Fatalf("schema_version: %d ok=%v", v, ok)
	}
	for _, want := range []string{`"borradores"`, `"asunto"`, `"estado":"borrador"`} {
		if !strings.Contains(string(raw), want) {
			t.Fatalf("JSON sin %s: %s", want, raw)
		}
	}
	deleted, err := s.DeleteDraft(draft.ID)
	if err != nil || deleted.ID != draft.ID {
		t.Fatalf("borrar borrador mal: %+v err=%v", deleted, err)
	}
	if _, err := s.GetDraft(draft.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("borrador borrado sigue ahí: err=%v", err)
	}
}

func TestDraftValidationRejectsInjectionAndBadAddresses(t *testing.T) {
	s, _ := testStore(t)
	cases := []DraftInput{
		{}, // vacío del todo
		{Subject: "Hola\r\nBcc: victima@example.com", Body: "x"},
		{To: []string{"no-es-un-correo"}, Subject: "Hola"},
		{To: []string{"a@example.com\r\nBcc: b@example.com"}, Subject: "Hola"},
		{Subject: strings.Repeat("x", maxSubjectRunes+1)},
	}
	for i, in := range cases {
		if _, err := s.CreateDraft(in); !errors.Is(err, ErrInvalid) {
			t.Fatalf("caso %d: err=%v, quiero ErrInvalid", i, err)
		}
	}
	if _, err := os.Stat(s.Path); !os.IsNotExist(err) {
		t.Fatalf("validaciones fallidas no debieron crear archivo: %v", err)
	}
}

func TestTemplateRenderAndDraftFromTemplate(t *testing.T) {
	s, _ := testStore(t)
	tp, created, err := s.CreateTemplate(TemplateInput{
		Name:    "Visita a finca",
		Subject: "Visita del {{fecha}}",
		Body:    "Hola {{nombre}}, la visita a {{finca}} queda para el {{fecha}}.",
	})
	if err != nil || !created {
		t.Fatalf("crear plantilla: %+v created=%v err=%v", tp, created, err)
	}
	again, created, err := s.CreateTemplate(TemplateInput{
		Name: "visita a finca", Subject: tp.Subject, Body: tp.Body,
	})
	if err != nil || created || again.ID != tp.ID {
		t.Fatalf("plantilla idéntica debió deduplicarse: %+v created=%v err=%v", again, created, err)
	}
	if _, _, err := s.CreateTemplate(TemplateInput{
		Name: "Visita a finca", Subject: "Otro", Body: "Otro cuerpo",
	}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("mismo nombre con otro contenido: err=%v", err)
	}
	if got := Placeholders(tp.Subject + " " + tp.Body); len(got) != 3 {
		t.Fatalf("Placeholders mal: %v", got)
	}

	draft, missing, err := s.CreateDraftFromTemplate("visita",
		map[string]string{"nombre": "Julián", "Fecha": "viernes"},
		[]string{"julian@example.com"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if draft.Status != DraftBorrador || draft.TemplateID != tp.ID {
		t.Fatalf("borrador desde plantilla mal: %+v", draft)
	}
	if draft.Subject != "Visita del viernes" {
		t.Fatalf("asunto renderizado mal: %q", draft.Subject)
	}
	if !strings.Contains(draft.Body, "{{finca}}") {
		t.Fatalf("el marcador faltante debió quedar visible: %q", draft.Body)
	}
	if len(missing) != 1 || missing[0] != "finca" {
		t.Fatalf("missing mal: %v", missing)
	}
	// A newline smuggled into a subject placeholder is refused.
	if _, err := s.RenderTemplate(tp.ID, map[string]string{"fecha": "viernes\r\nBcc: x@example.com"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("salto de línea en asunto renderizado: err=%v", err)
	}
	// Malformed placeholder in a new template is refused up front.
	if _, _, err := s.CreateTemplate(TemplateInput{Name: "Rota", Body: "Hola {{nombre"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("marcador mal cerrado: err=%v", err)
	}
	templates, err := s.ListTemplates("finca")
	if err != nil || len(templates) != 1 {
		t.Fatalf("listar plantillas mal: %+v err=%v", templates, err)
	}
	if _, err := s.DeleteTemplate(tp.ID); err != nil {
		t.Fatal(err)
	}
	// The draft survives its template, text intact.
	kept, err := s.GetDraft(draft.ID)
	if err != nil || kept.Subject != draft.Subject {
		t.Fatalf("el borrador debió sobrevivir a la plantilla: %+v err=%v", kept, err)
	}
}

const sampleEML = "From: =?UTF-8?Q?Juli=C3=A1n_Jaramillo?= <julian@example.com>\r\n" +
	"To: Lucas <lucas@example.com>\r\n" +
	"Cc: alfredo@example.com\r\n" +
	"Subject: =?ISO-8859-1?Q?Cotizaci=F3n_de_caf=E9?=\r\n" +
	"Date: Mon, 14 Dec 2026 10:30:00 -0500\r\n" +
	"Message-ID: <abc123@example.com>\r\n" +
	"MIME-Version: 1.0\r\n" +
	"Content-Type: multipart/mixed; boundary=\"frontera\"\r\n" +
	"\r\n" +
	"--frontera\r\n" +
	"Content-Type: text/plain; charset=ISO-8859-1\r\n" +
	"Content-Transfer-Encoding: quoted-printable\r\n" +
	"\r\n" +
	"Hola Lucas, el caf=E9 de la finca sali=F3 muy bueno.\r\n" +
	"--frontera\r\n" +
	"Content-Type: application/pdf; name=\"cotizacion.pdf\"\r\n" +
	"Content-Disposition: attachment; filename=\"cotizacion.pdf\"\r\n" +
	"Content-Transfer-Encoding: base64\r\n" +
	"\r\n" +
	"JVBERi0xLjQ=\r\n" + // "%PDF-1.4"
	"--frontera--\r\n"

func TestReadEML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cotizacion.eml")
	if err := os.WriteFile(path, []byte(sampleEML), 0o600); err != nil {
		t.Fatal(err)
	}
	msg, err := ReadEML(path)
	if err != nil {
		t.Fatal(err)
	}
	if msg.Subject != "Cotización de café" {
		t.Fatalf("asunto mal decodificado: %q", msg.Subject)
	}
	if msg.FromAddress != "julian@example.com" || !strings.Contains(msg.From, "Julián") {
		t.Fatalf("remitente mal: %q <%q>", msg.From, msg.FromAddress)
	}
	if len(msg.To) != 1 || len(msg.Cc) != 1 {
		t.Fatalf("para/cc mal: %v / %v", msg.To, msg.Cc)
	}
	wantDate := time.Date(2026, 12, 14, 10, 30, 0, 0, time.FixedZone("", -5*60*60))
	if !msg.Date.Equal(wantDate) {
		t.Fatalf("fecha mal: %v, quiero %v", msg.Date, wantDate)
	}
	if msg.MessageID != "abc123@example.com" {
		t.Fatalf("message_id mal: %q", msg.MessageID)
	}
	if !strings.Contains(msg.Body, "el café de la finca salió muy bueno") {
		t.Fatalf("cuerpo mal decodificado: %q", msg.Body)
	}
	if len(msg.Attachments) != 1 || msg.Attachments[0].Name != "cotizacion.pdf" ||
		msg.Attachments[0].ContentType != "application/pdf" || msg.Attachments[0].Size != 8 {
		t.Fatalf("adjuntos mal inventariados: %+v", msg.Attachments)
	}
	if msg.Headers["Subject"][0] != "Cotización de café" {
		t.Fatalf("encabezados mal: %v", msg.Headers)
	}
	// The source file is untouched.
	raw, _ := os.ReadFile(path)
	if string(raw) != sampleEML {
		t.Fatal("ReadEML modificó el archivo fuente")
	}
}

const sampleMBox = "From julian@example.com Mon Dec 14 10:30:00 2026\n" +
	"From: julian@example.com\n" +
	"To: lucas@example.com\n" +
	"Subject: Precio del cafe\n" +
	"Date: Mon, 14 Dec 2026 10:30:00 -0500\n" +
	"\n" +
	"El precio subio esta semana.\n" +
	">From la finca escribo manana.\n" +
	"\n" +
	"From alfredo@example.com Tue Dec 15 08:00:00 2026\n" +
	"From: Alfredo <alfredo@example.com>\n" +
	"To: lucas@example.com\n" +
	"Subject: Platano y yuca\n" +
	"Date: Tue, 15 Dec 2026 08:00:00 -0500\n" +
	"\n" +
	"From the finca we sent the plantain report.\n" +
	"El platano esta listo.\n"

func TestReadMBoxAndSearch(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "buzon.mbox")
	if err := os.WriteFile(path, []byte(sampleMBox), 0o600); err != nil {
		t.Fatal(err)
	}
	msgs, err := ReadMBox(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 2 {
		t.Fatalf("mensajes: %d, quiero 2 (%+v)", len(msgs), msgs)
	}
	if msgs[0].Subject != "Precio del cafe" || msgs[0].Index != 1 {
		t.Fatalf("primer mensaje mal: %+v", msgs[0])
	}
	if !strings.Contains(msgs[0].Body, "From la finca escribo") || strings.Contains(msgs[0].Body, ">From") {
		t.Fatalf("escape >From sin deshacer: %q", msgs[0].Body)
	}
	// Prose starting with "From " must not split the message.
	if !strings.Contains(msgs[1].Body, "From the finca we sent") {
		t.Fatalf("segundo mensaje partido por prosa: %q", msgs[1].Body)
	}
	// Search is accent-insensitive and ANDs its terms.
	hits, err := SearchFile(path, "plátano listo")
	if err != nil || len(hits) != 1 || hits[0].Index != 2 {
		t.Fatalf("buscar en mbox mal: %+v err=%v", hits, err)
	}
	hits = SearchMessages(msgs, "cafe precio")
	if len(hits) != 1 || hits[0].Index != 1 {
		t.Fatalf("buscar términos mal: %+v", hits)
	}
	if all := SearchMessages(msgs, ""); len(all) != 2 {
		t.Fatalf("búsqueda vacía debió devolver todo: %d", len(all))
	}
	viaReadFile, err := ReadFile(path)
	if err != nil || len(viaReadFile) != 2 {
		t.Fatalf("ReadFile mbox mal: %d err=%v", len(viaReadFile), err)
	}
}

func TestReadFileRefusals(t *testing.T) {
	dir := t.TempDir()
	txt := filepath.Join(dir, "notas.txt")
	if err := os.WriteFile(txt, []byte("Subject: hola\n\ncuerpo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFile(txt); !errors.Is(err, ErrInvalid) {
		t.Fatalf("extensión no permitida: err=%v", err)
	}
	fakeDir := filepath.Join(dir, "carpeta.eml")
	if err := os.Mkdir(fakeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadEML(fakeDir); !errors.Is(err, ErrInvalid) {
		t.Fatalf("directorio como .eml: err=%v", err)
	}
	if _, err := ReadEML(filepath.Join(dir, "no-existe.eml")); err == nil {
		t.Fatal("archivo inexistente debió fallar")
	}
	broken := filepath.Join(dir, "roto.eml")
	if err := os.WriteFile(broken, []byte("\x00\x01\x02 sin encabezados"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadEML(broken); err == nil {
		t.Fatal("un .eml sin encabezados debió fallar")
	}
}

func TestSchemaTooNewFailsClosed(t *testing.T) {
	s, _ := testStore(t)
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		t.Fatal(err)
	}
	future := []byte(`{"schema_version":99,"borradores":[],"plantillas":[]}` + "\n")
	if err := os.WriteFile(s.Path, future, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListDrafts(""); !errors.Is(err, statefile.ErrSchemaTooNew) {
		t.Fatalf("schema futura: err=%v", err)
	}
	raw, _ := os.ReadFile(s.Path)
	if string(raw) != string(future) {
		t.Fatal("el archivo de una versión futura fue reescrito")
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("CHASE_MAILBOX_PATH", "/tmp/otra/mailbox.json")
	if got := FromEnv("/var/chase/ledger.json").Path; got != "/tmp/otra/mailbox.json" {
		t.Fatalf("CHASE_MAILBOX_PATH mal: %s", got)
	}
	t.Setenv("CHASE_MAILBOX_PATH", "")
	if got := FromEnv("/var/chase/ledger.json").Path; got != "/var/chase/mailbox.json" {
		t.Fatalf("ruta por defecto mal: %s", got)
	}
}
