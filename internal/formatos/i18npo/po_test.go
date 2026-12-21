package i18npo

import "testing"

const doc = `msgid ""
msgstr ""
"Language: es\n"
"Plural-Forms: nplurals=2; plural=(n != 1);\n"

msgid "Hello"
msgstr "Hola"

msgctxt "menu"
msgid "File"
msgstr "Archivo"

msgid "one apple"
msgid_plural "many apples"
msgstr[0] "una manzana"
msgstr[1] "muchas manzanas"

#, fuzzy
msgid "Draft"
msgstr "Borrador"

#~ msgid "Old"
#~ msgstr "Viejo"

msgid "multi "
"line"
msgstr "multi"
"línea"
`

func TestCatalogo(t *testing.T) {
	c, err := Parse([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	if c.Header["Language"] != "es" {
		t.Fatalf("cabecera: %v", c.Header)
	}
	if c.Gettext("Hello") != "Hola" {
		t.Fatal("gettext")
	}
	if c.Pgettext("menu", "File") != "Archivo" || c.Gettext("File") != "File" {
		t.Fatal("contexto")
	}
	if c.Ngettext("one apple", "many apples", 1) != "una manzana" ||
		c.Ngettext("one apple", "many apples", 5) != "muchas manzanas" {
		t.Fatal("plural es")
	}
	if c.Gettext("Draft") != "Draft" {
		t.Fatal("fuzzy debe caer al msgid")
	}
	if c.Gettext("Old") != "Old" {
		t.Fatal("obsoleta no debe traducir")
	}
	if c.Gettext("multi line") != "multilínea" {
		t.Fatalf("multilínea: %q", c.Gettext("multi line"))
	}
	back, err := Parse(c.Marshal())
	if err != nil || back.Gettext("Hello") != "Hola" {
		t.Fatalf("ida y vuelta: %v", err)
	}
}

func TestPluralRuso(t *testing.T) {
	// Fórmula rusa clásica de gettext: 3 formas.
	docRu := "msgid \"\"\nmsgstr \"Plural-Forms: nplurals=3; plural=(n%10==1 && n%100!=11 ? 0 : n%10>=2 && n%10<=4 && (n%100<10 || n%100>=20) ? 1 : 2);\\n\"\n"
	c, err := Parse([]byte(docRu))
	if err != nil {
		t.Fatal(err)
	}
	casos := map[int]int{1: 0, 2: 1, 5: 2, 11: 2, 21: 0, 22: 1, 25: 2, 101: 0, 111: 2}
	for n, want := range casos {
		if got := c.PluralIndex(n); got != want {
			t.Errorf("plural ru n=%d: %d esperado %d", n, got, want)
		}
	}
}
