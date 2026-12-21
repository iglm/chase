package xmlxpath

import (
	"reflect"
	"testing"
)

const doc = `<?xml version="1.0"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
  <url><loc>https://lucasmateo.cloud/</loc><priority>1.0</priority></url>
  <url><loc>https://lucasmateo.cloud/libros</loc><priority>0.8</priority></url>
  <url><loc>https://lucasmateo.cloud/autor</loc></url>
</urlset>`

const rss = `<rss version="2.0"><channel>
<item id="1"><title>Café</title><link>https://e.co/1</link></item>
<item id="2"><title>Cacao</title><link>https://e.co/2</link></item>
</channel></rss>`

func TestXPath(t *testing.T) {
	root, err := ParseString(doc)
	if err != nil {
		t.Fatal(err)
	}
	locs, err := root.EvalStrings("//loc")
	if err != nil || len(locs) != 3 || locs[1] != "https://lucasmateo.cloud/libros" {
		t.Fatalf("//loc: %v %v", locs, err)
	}
	abs, _ := root.EvalStrings("/urlset/url[2]/loc")
	if !reflect.DeepEqual(abs, []string{"https://lucasmateo.cloud/libros"}) {
		t.Fatalf("absoluta posicional: %v", abs)
	}
	pri, _ := root.EvalStrings("//url[priority='1.0']/loc")
	if !reflect.DeepEqual(pri, []string{"https://lucasmateo.cloud/"}) {
		t.Fatalf("predicado hijo: %v", pri)
	}

	r, _ := ParseString(rss)
	titles, _ := r.EvalStrings("//item[@id='2']/title")
	if !reflect.DeepEqual(titles, []string{"Cacao"}) {
		t.Fatalf("predicado atributo: %v", titles)
	}
	ids, _ := r.EvalStrings("//item/@id")
	if !reflect.DeepEqual(ids, []string{"1", "2"}) {
		t.Fatalf("@id: %v", ids)
	}
	union, _ := r.EvalStrings("//title | //link")
	if len(union) != 4 {
		t.Fatalf("unión: %v", union)
	}
	contains, _ := r.EvalStrings("//item[contains(title,'af')]/@id")
	if !reflect.DeepEqual(contains, []string{"1"}) {
		t.Fatalf("contains: %v", contains)
	}
	items, _ := r.Eval("/rss/channel/item")
	if len(items) != 2 || items[0].Attrs["id"] != "1" {
		t.Fatalf("Eval nodos: %v", items)
	}
}
