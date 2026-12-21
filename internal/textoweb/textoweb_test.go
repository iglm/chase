package textoweb

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("fixtures/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func expected(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(fixture(t, "expected.json")), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestFrontmatterYMarkdown(t *testing.T) {
	exp := expected(t)
	md := fixture(t, "sample.md")
	fm, err := ParseFrontmatter(md)
	if err != nil || !fm.Has || fm.Format != "yaml" {
		t.Fatalf("frontmatter: %+v err=%v", fm, err)
	}
	if fm.GetString("title") != exp["frontmatter_title"] {
		t.Errorf("title=%q", fm.GetString("title"))
	}
	if fm.GetFloat("year") != exp["frontmatter_year"].(float64) || fm.GetBool("draft") {
		t.Errorf("year/draft: %v %v", fm.Meta["year"], fm.Meta["draft"])
	}
	if got := strings.Join(fm.GetStrings("tags"), ","); got != "café,roya,sanidad" {
		t.Errorf("tags=%q", got)
	}
	if got := strings.Join(fm.GetStrings("topics"), ","); got != "nutrición,poda" {
		t.Errorf("topics=%q", got)
	}
	meta, _ := fm.Meta["meta"].(map[string]any)
	if meta["district"] != exp["frontmatter_district"] {
		t.Errorf("district=%v", meta["district"])
	}
	html := MarkdownToHTML(md)
	for _, want := range exp["markdown_contains"].([]any) {
		if !strings.Contains(html, want.(string)) {
			t.Errorf("markdown no contiene %q\n%s", want, html)
		}
	}
	if strings.Contains(html, "<script>alert") {
		t.Error("HTML crudo no escapado")
	}
	// TOML y JSON
	toml, _ := ParseFrontmatter("+++\ntitle = \"Hola\"\nyear = 2026\n+++\nCuerpo")
	if toml.Format != "toml" || toml.GetString("title") != "Hola" || toml.Body != "Cuerpo" {
		t.Errorf("toml: %+v", toml)
	}
	js, _ := ParseFrontmatter("{\"title\":\"Hola\"}\nCuerpo")
	if js.Format != "json" || js.GetString("title") != "Hola" {
		t.Errorf("json: %+v", js)
	}
	sin, _ := ParseFrontmatter("# Sin frontmatter")
	if sin.Has {
		t.Error("falso frontmatter")
	}
}

func TestHTMLSelectoresYLimpieza(t *testing.T) {
	exp := expected(t)
	page := fixture(t, "page.html")
	doc := ParseHTML(page)
	if got := doc.QuerySelector("h1").CleanText(); got != exp["html_h1"] {
		t.Errorf("h1=%q", got)
	}
	if got := len(doc.QuerySelectorAll("article p")); got != int(exp["html_paragraphs_in_article"].(float64)) {
		t.Errorf("article p=%d", got)
	}
	if got := len(doc.QuerySelectorAll("a")); got != int(exp["html_links_total"].(float64)) {
		t.Errorf("links=%d", got)
	}
	if doc.QuerySelector("#contenido.article-body") == nil || doc.QuerySelector("main > article") == nil {
		t.Error("selector id/clase/hijo falló")
	}
	if doc.QuerySelector(`a[href$=".pdf"]`) == nil || doc.QuerySelector(`meta[name="author"]`) == nil {
		t.Error("selector atributo falló")
	}
	if got := len(doc.QuerySelectorAll("h1, table")); got != 2 {
		t.Errorf("grupo=%d", got)
	}
	clean := ExtractClean(page, "https://example.org/revista/nota.html")
	if len(clean.Links) != int(exp["clean_links"].(float64)) {
		t.Errorf("clean links=%v", clean.Links)
	}
	if clean.Links[0].Href != "https://example.org/revista/nutricion.html" {
		t.Errorf("link resuelto=%q", clean.Links[0].Href)
	}
	for _, bad := range exp["clean_must_not_contain"].([]any) {
		if strings.Contains(clean.Text, bad.(string)) {
			t.Errorf("limpieza contiene %q", bad)
		}
	}
	tables := ExtractTables(page)
	if len(tables) != 1 || len(tables[0]) != int(exp["table_rows"].(float64)) || tables[0][1][1] != exp["table_cell"] {
		t.Errorf("tabla=%v", tables)
	}
	// HTML mal formado tolerado
	roto := ParseHTML("<ul><li>uno<li>dos</ul><p>sin cierre")
	if got := len(roto.QuerySelectorAll("li")); got != 2 {
		t.Errorf("li implícitos=%d", got)
	}
}

func TestArticulo(t *testing.T) {
	exp := expected(t)
	art := ExtractArticle(fixture(t, "page.html"))
	if art.Title != exp["article_title"] || art.Author != exp["article_author"] {
		t.Errorf("title/author: %q %q", art.Title, art.Author)
	}
	if !strings.Contains(art.Text, exp["article_must_contain"].(string)) {
		t.Error("artículo sin cuerpo")
	}
	if strings.Contains(art.Text, exp["article_must_not_contain"].(string)) {
		t.Error("artículo con boilerplate")
	}
	if art.WordCount < 80 || art.Date == "" || art.Excerpt == "" {
		t.Errorf("words=%d date=%q excerpt=%q", art.WordCount, art.Date, art.Excerpt)
	}
}

func TestFeeds(t *testing.T) {
	exp := expected(t)
	rss, err := ParseFeed([]byte(fixture(t, "feed.xml")))
	if err != nil || rss.Format != exp["rss_format"] || len(rss.Items) != int(exp["rss_items"].(float64)) {
		t.Fatalf("rss: %+v err=%v", rss, err)
	}
	if rss.Items[0].Title != exp["rss_first_title"] || len(rss.Items[0].Categories) != 2 {
		t.Errorf("rss item: %+v", rss.Items[0])
	}
	if rss.Items[0].Published.Year() != 2026 || rss.Items[0].Published.Month() != 11 {
		t.Errorf("fecha rss: %v", rss.Items[0].Published)
	}
	atom, err := ParseFeed([]byte(fixture(t, "atom.xml")))
	if err != nil || atom.Format != exp["atom_format"] || len(atom.Items) != 1 {
		t.Fatalf("atom: %+v err=%v", atom, err)
	}
	if atom.Items[0].Link != exp["atom_first_link"] || atom.Items[0].Author != "Equipo Editorial" {
		t.Errorf("atom item: %+v", atom.Items[0])
	}
}

func TestIdioma(t *testing.T) {
	for _, line := range strings.Split(strings.TrimSpace(fixture(t, "langs.txt")), "\n") {
		lang, text, _ := strings.Cut(line, "|")
		got := DetectLanguage(text)
		if got.Lang != lang {
			t.Errorf("esperado %s, obtenido %s (scores %v)", lang, got.Lang, got.Scores)
		}
		if got.Confidence <= 0 {
			t.Errorf("confianza %s: %v", lang, got.Confidence)
		}
	}
	if DetectLanguage("hola").Lang != "und" {
		t.Error("texto corto debió ser und")
	}
}

func TestNormalizacion(t *testing.T) {
	exp := expected(t)
	if got := StripAccents("Café con niño y corazón"); got != exp["normalize_strip"] {
		t.Errorf("strip=%q", got)
	}
	if got := FixMojibake("cafÃ© niÃ±o"); got != exp["normalize_mojibake"] {
		t.Errorf("mojibake=%q", got)
	}
	if got := Slugify("Manejo de la roya del café"); got != exp["slug"] {
		t.Errorf("slug=%q", got)
	}
	if got := ComposeNFC("cafe\u0301 nin\u0303o"); got != "café niño" {
		t.Errorf("nfc=%q", got)
	}
	if got := DefaultNormalize("  “Hola”\u00a0  mundo…\n\n\n\nfin "); got != "\"Hola\" mundo...\n\nfin" {
		t.Errorf("default=%q", got)
	}
	if FoldKey("  Café   NIÑO ") != "cafe nino" {
		t.Errorf("fold=%q", FoldKey("  Café   NIÑO "))
	}
}
