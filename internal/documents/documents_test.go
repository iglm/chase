package documents

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "documentos")
	now := time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)
	s := New(dir)
	s.Now = func() time.Time { return now }
	return s
}

func TestCreateSlugContentAndPermissions(t *testing.T) {
	s := newTestStore(t)
	doc, err := s.Create(CreateInput{
		Title:   "Carta a la Alcaldía",
		Content: "# Carta a la Alcaldía\n\nSolicito el arreglo de la vía.\n",
	})
	if err != nil {
		t.Fatal(err)
	}
	if doc.Name != "carta-a-la-alcaldia.md" {
		t.Errorf("Name = %q", doc.Name)
	}
	if doc.Title != "Carta a la Alcaldía" || doc.Format != FormatMarkdown {
		t.Errorf("Title/Format = %q/%q", doc.Title, doc.Format)
	}
	if doc.Words == 0 || !strings.Contains(doc.Content, "Solicito") {
		t.Errorf("Words/Content = %d/%q", doc.Words, doc.Content)
	}
	info, err := os.Stat(filepath.Join(s.Dir, doc.Name))
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("file perm = %o, want 600", perm)
	}
	dirInfo, err := os.Stat(s.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if perm := dirInfo.Mode().Perm(); perm != 0o700 {
		t.Errorf("dir perm = %o, want 700", perm)
	}

	// Same title again: derived name is made unique, not an error.
	second, err := s.Create(CreateInput{Title: "Carta a la Alcaldía", Content: "Otra.\n"})
	if err != nil {
		t.Fatal(err)
	}
	if second.Name != "carta-a-la-alcaldia-2.md" {
		t.Errorf("second Name = %q", second.Name)
	}
}

func TestCreateExplicitNameExistsAndOverwrite(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Create(CreateInput{Name: "nota.txt", Content: "hola"}); err != nil {
		t.Fatal(err)
	}
	doc, err := s.Get("nota")
	if err != nil {
		t.Fatal(err)
	}
	if doc.Format != FormatText || doc.Content != "hola\n" {
		t.Errorf("doc = %+v", doc)
	}
	if _, err := s.Create(CreateInput{Name: "nota.txt", Content: "otro"}); !errors.Is(err, ErrExists) {
		t.Errorf("duplicate explicit name err = %v, want ErrExists", err)
	}
	doc, err = s.Create(CreateInput{Name: "nota.txt", Content: "otro", Overwrite: true})
	if err != nil {
		t.Fatal(err)
	}
	if doc.Content != "otro\n" {
		t.Errorf("overwritten Content = %q", doc.Content)
	}
	if _, err := s.Create(CreateInput{Name: "nota.txt", Format: FormatMarkdown}); !errors.Is(err, ErrInvalid) {
		t.Errorf("format mismatch err = %v, want ErrInvalid", err)
	}
}

func TestPathTraversalRejected(t *testing.T) {
	s := newTestStore(t)
	bad := []string{
		"../fuera.md", "..\\fuera.md", "/tmp/fuera.md", "sub/doc.md",
		"sub\\doc.md", ".oculto.md", "doc.pdf", "doc..md", "doc;.md",
		"", ".md", "doc.md/extra",
	}
	for _, name := range bad {
		if _, err := s.Create(CreateInput{Name: name, Content: "x"}); !errors.Is(err, ErrInvalid) {
			t.Errorf("Create Name %q err = %v, want ErrInvalid", name, err)
		}
	}
	for _, ref := range []string{"../fuera", "..\\fuera", "a/b", ".."} {
		if _, err := s.Get(ref); !errors.Is(err, ErrInvalid) {
			t.Errorf("Get %q err = %v, want ErrInvalid", ref, err)
		}
	}
	// Nothing escaped: the parent of Dir holds only the drawer.
	entries, err := os.ReadDir(filepath.Dir(s.Dir))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "documentos" {
			t.Errorf("unexpected file outside drawer: %s", e.Name())
		}
	}
}

func TestSymlinkEscapeNotFollowed(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Create(CreateInput{Title: "Real", Content: "# Real\n\nContenido.\n"}); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "secreto.md")
	if err := os.WriteFile(outside, []byte("secreto"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(s.Dir, "enlace.md")); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}
	docs, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range docs {
		if d.Name == "enlace.md" {
			t.Error("List followed escaping symlink")
		}
	}
	if _, err := s.Get("enlace"); err == nil {
		t.Error("Get followed escaping symlink")
	}
	if _, err := s.Create(CreateInput{Name: "enlace.md", Content: "pisado", Overwrite: true}); !errors.Is(err, ErrInvalid) {
		t.Errorf("overwrite via symlink err = %v, want ErrInvalid", err)
	}
	b, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "secreto" {
		t.Errorf("outside file modified: %q", b)
	}
}

func TestTemplates(t *testing.T) {
	date := time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)
	carta, err := RenderTemplate(TemplateCarta, TemplateData{
		Title: "Solicitud de visita", Place: "Sevilla", Date: date,
		Recipient: "Alcaldía de Sevilla", Subject: "Visita técnica",
		Body: "Solicito una visita.", Author: "Lucas Mateo Tabares Franco",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Sevilla, 15 de diciembre de 2026", "Alcaldía de Sevilla",
		"**Asunto:** Visita técnica", "Solicito una visita.",
		"Lucas Mateo Tabares Franco",
	} {
		if !strings.Contains(carta, want) {
			t.Errorf("carta missing %q:\n%s", want, carta)
		}
	}

	informe, err := RenderTemplate(TemplateInforme, TemplateData{Title: "Informe de broca", Date: date})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"## Resumen", "## Desarrollo", "## Conclusiones", "[autor]"} {
		if !strings.Contains(informe, want) {
			t.Errorf("informe missing %q", want)
		}
	}

	acta, err := RenderTemplate(TemplateActa, TemplateData{
		Title: "Acta del comité", Place: "Salón comunal", Date: date,
		Attendees: []string{"Ana", "Luis"}, Body: "Se aprobó el presupuesto.",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"- Ana", "- Luis", "## Acuerdos y compromisos", "| Acuerdo | Responsable | Fecha |"} {
		if !strings.Contains(acta, want) {
			t.Errorf("acta missing %q:\n%s", want, acta)
		}
	}

	if _, err := RenderTemplate("memorando", TemplateData{}); !errors.Is(err, ErrInvalid) {
		t.Errorf("bad template err = %v", err)
	}
	if tpl, err := ParseTemplate("reporte"); err != nil || tpl != TemplateInforme {
		t.Errorf("ParseTemplate(reporte) = %q, %v", tpl, err)
	}
}

func TestCreateFromTemplateAsTextStripsMarkup(t *testing.T) {
	s := newTestStore(t)
	doc, err := s.Create(CreateInput{
		Title: "Carta simple", Format: FormatText, Template: TemplateCarta,
		Recipient: "Vecina", Content: "Gracias por todo.", Author: "Lucas",
	})
	if err != nil {
		t.Fatal(err)
	}
	if doc.Name != "carta-simple.txt" {
		t.Errorf("Name = %q", doc.Name)
	}
	if strings.Contains(doc.Content, "#") || strings.Contains(doc.Content, "**") {
		t.Errorf("txt template kept markup:\n%s", doc.Content)
	}
	if !strings.Contains(doc.Content, "15 de diciembre de 2026") {
		t.Errorf("txt carta missing Store.Now date:\n%s", doc.Content)
	}
}

func TestEditAppendReplace(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Create(CreateInput{Title: "Informe café", Content: "# Informe café\n\nEl café está bueno. El café rinde.\n"}); err != nil {
		t.Fatal(err)
	}
	doc, err := s.Append("informe cafe", "Segunda parte del informe.")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(doc.Content, "rinde.\n\nSegunda parte") {
		t.Errorf("Append content:\n%s", doc.Content)
	}
	doc, count, err := s.Replace("informe-cafe.md", "café", "plátano", false)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 || !strings.Contains(doc.Content, "# Informe plátano") {
		t.Errorf("Replace first: count=%d content:\n%s", count, doc.Content)
	}
	doc, count, err = s.Replace("informe cafe", "café", "plátano", true)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 || strings.Contains(doc.Content, "café") {
		t.Errorf("Replace all: count=%d content:\n%s", count, doc.Content)
	}
	if _, _, err := s.Replace("informe cafe", "yuca", "x", true); !errors.Is(err, ErrNotFound) {
		t.Errorf("Replace missing err = %v, want ErrNotFound", err)
	}
	doc, err = s.Update("informe cafe", "# Nuevo\n\nTodo nuevo.\n")
	if err != nil {
		t.Fatal(err)
	}
	if doc.Title != "Nuevo" {
		t.Errorf("Update Title = %q", doc.Title)
	}
	if _, err := s.Update("informe cafe", "   "); !errors.Is(err, ErrInvalid) {
		t.Errorf("Update empty err = %v", err)
	}
	if _, err := s.Get("no existe"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get missing err = %v", err)
	}
}

func TestResolveAmbiguous(t *testing.T) {
	s := newTestStore(t)
	for _, title := range []string{"Carta a la alcaldía", "Carta al banco"} {
		if _, err := s.Create(CreateInput{Title: title, Content: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Get("carta"); !errors.Is(err, ErrAmbiguous) {
		t.Errorf("Get(carta) err = %v, want ErrAmbiguous", err)
	}
	doc, err := s.Get("carta al banco")
	if err != nil {
		t.Fatal(err)
	}
	if doc.Name != "carta-al-banco.md" {
		t.Errorf("Name = %q", doc.Name)
	}
}

func TestListAndSearch(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Create(CreateInput{Title: "Notas de café", Content: "# Notas de café\n\nEl café de Sevilla es de altura. La broca ataca el café.\n"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(CreateInput{Title: "Lista de mercado", Content: "Leche, huevos y café molido.\n"}); err != nil {
		t.Fatal(err)
	}
	docs, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 2 {
		t.Fatalf("List len = %d", len(docs))
	}
	for _, d := range docs {
		if d.Content != "" {
			t.Error("List must not return content")
		}
		if d.Words == 0 {
			t.Error("List must fill Words")
		}
	}

	hits, err := s.Search("cafe", 0) // accent-insensitive
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 2 {
		t.Fatalf("Search hits = %d", len(hits))
	}
	if hits[0].Document.Name != "notas-de-cafe.md" {
		t.Errorf("top hit = %q, want title-boosted notas-de-cafe.md", hits[0].Document.Name)
	}
	if !strings.Contains(hits[0].Snippet, "café") {
		t.Errorf("Snippet = %q, want original spelling", hits[0].Snippet)
	}
	hits, err = s.Search("broca", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 1 || hits[0].Document.Name != "notas-de-cafe.md" {
		t.Errorf("Search broca = %+v", hits)
	}
	if _, err := s.Search("  ", 0); !errors.Is(err, ErrInvalid) {
		t.Errorf("empty search err = %v", err)
	}
}

func TestExport(t *testing.T) {
	s := newTestStore(t)
	content := "# Título <script>alert(1)</script>\n\nTexto con **negrita**, *cursiva* y [enlace](https://example.com) y [malo](javascript:alert(1)).\n\n- uno\n- dos\n\n| A | B |\n|---|---|\n| 1 | 2 |\n"
	if _, err := s.Create(CreateInput{Title: "Exportable", Content: content}); err != nil {
		t.Fatal(err)
	}
	htmlOut, err := s.Export("exportable", ExportHTML)
	if err != nil {
		t.Fatal(err)
	}
	if htmlOut.Name != "exportable.html" {
		t.Errorf("Name = %q", htmlOut.Name)
	}
	for _, want := range []string{
		"<!DOCTYPE html>", "&lt;script&gt;", "<strong>negrita</strong>",
		"<em>cursiva</em>", `<a href="https://example.com">enlace</a>`,
		"<li>uno</li>", "<th>A</th>", "<td>2</td>",
	} {
		if !strings.Contains(htmlOut.Content, want) {
			t.Errorf("HTML missing %q:\n%s", want, htmlOut.Content)
		}
	}
	if strings.Contains(htmlOut.Content, "javascript:") || strings.Contains(htmlOut.Content, "<script>alert") {
		t.Errorf("HTML not escaped/sanitized:\n%s", htmlOut.Content)
	}
	// Export renders only; nothing written yet.
	if _, err := os.Stat(filepath.Join(s.Dir, "exportaciones")); !os.IsNotExist(err) {
		t.Error("Export must not write files")
	}

	txtOut, err := s.Export("exportable", ExportText)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(txtOut.Content, "**") || strings.Contains(txtOut.Content, "# ") {
		t.Errorf("TXT kept markup:\n%s", txtOut.Content)
	}
	if !strings.Contains(txtOut.Content, "enlace (https://example.com)") {
		t.Errorf("TXT link rendering:\n%s", txtOut.Content)
	}

	written, err := s.WriteExport("exportable", ExportHTML)
	if err != nil {
		t.Fatal(err)
	}
	wantPath := filepath.Join(s.Dir, "exportaciones", "exportable.html")
	if written.Path != wantPath {
		t.Errorf("Path = %q, want %q", written.Path, wantPath)
	}
	info, err := os.Stat(wantPath)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("export perm = %o, want 600", perm)
	}
	docs, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 1 {
		t.Errorf("List after export = %d docs, exportaciones must be ignored", len(docs))
	}
	if _, err := s.Export("exportable", "pdf"); !errors.Is(err, ErrInvalid) {
		t.Errorf("bad export format err = %v", err)
	}
	if f, err := ParseExportFormat("texto"); err != nil || f != ExportText {
		t.Errorf("ParseExportFormat(texto) = %q, %v", f, err)
	}
}

func TestExportMarkdownFromText(t *testing.T) {
	s := newTestStore(t)
	if _, err := s.Create(CreateInput{Name: "apunte.txt", Content: "Solo texto plano."}); err != nil {
		t.Fatal(err)
	}
	out, err := s.Export("apunte", ExportMarkdown)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.Content, "# apunte\n\nSolo texto plano.") {
		t.Errorf("MD from TXT:\n%s", out.Content)
	}
}

func TestWordCountStatsAndSummary(t *testing.T) {
	if got := WordCount("# Título\n\n- **café** con leche, 2 tazas."); got != 6 {
		t.Errorf("WordCount = %d, want 6", got)
	}
	stats := StatsFor("Una frase corta. Otra frase más larga que la anterior.")
	if stats.Words != 10 || stats.Sentences != 2 || stats.ReadingMinutes != 1 {
		t.Errorf("StatsFor = %+v", stats)
	}

	text := "El café es el cultivo principal de la finca. " +
		"El clima de la semana fue seco y soleado. " +
		"La broca es la plaga principal del café y exige monitoreo constante del café. " +
		"El perro duerme bajo el corredor toda la tarde. " +
		"Sin monitoreo de la broca, el café pierde calidad y precio."
	sentences := SummarizeText(text, 2)
	if len(sentences) != 2 {
		t.Fatalf("SummarizeText len = %d: %v", len(sentences), sentences)
	}
	joined := strings.Join(sentences, " ")
	if !strings.Contains(joined, "broca") {
		t.Errorf("summary missed the topic sentences: %q", joined)
	}
	if strings.Contains(joined, "perro") {
		t.Errorf("summary picked off-topic sentence: %q", joined)
	}
	// Original order preserved.
	if strings.Index(text, sentences[0]) > strings.Index(text, sentences[1]) {
		t.Errorf("summary out of order: %v", sentences)
	}

	s := newTestStore(t)
	if _, err := s.Create(CreateInput{Title: "Resumen café", Content: "# Resumen café\n\n" + text + "\n"}); err != nil {
		t.Fatal(err)
	}
	summary, err := s.Summarize("resumen cafe", 2)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Name != "resumen-cafe.md" || len(summary.Sentences) != 2 || summary.Words == 0 {
		t.Errorf("Summary = %+v", summary)
	}
	if summary.Text != strings.Join(summary.Sentences, " ") {
		t.Errorf("Summary.Text = %q", summary.Text)
	}
	docStats, err := s.Stats("resumen cafe")
	if err != nil {
		t.Fatal(err)
	}
	if docStats.Words != summary.Words {
		t.Errorf("Stats words %d != summary words %d", docStats.Words, summary.Words)
	}
}

func TestParseFormatAndNormalize(t *testing.T) {
	if f, err := ParseFormat(".md"); err != nil || f != FormatMarkdown {
		t.Errorf("ParseFormat(.md) = %q, %v", f, err)
	}
	if f, err := ParseFormat("texto"); err != nil || f != FormatText {
		t.Errorf("ParseFormat(texto) = %q, %v", f, err)
	}
	if _, err := ParseFormat("pdf"); !errors.Is(err, ErrInvalid) {
		t.Errorf("ParseFormat(pdf) err = %v", err)
	}
	if got := Normalize("  ¡Café, Martín!  "); got != "cafe martin" {
		t.Errorf("Normalize = %q", got)
	}
}
