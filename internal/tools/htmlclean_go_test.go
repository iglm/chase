package tools

import (
	"strings"
	"testing"
)

func TestHTMLCleanGo_EmptyAndWhitespace(t *testing.T) {
	cases := []string{"", "   ", "\n\t\r\n", "  \n  "}
	for _, in := range cases {
		if got := CleanHTMLToMarkdown(in); got != "" {
			t.Errorf("CleanHTMLToMarkdown(%q) = %q, want empty", in, got)
		}
	}
}

func TestHTMLCleanGo_StripIgnoredTagsAndComments(t *testing.T) {
	raw := `
<!DOCTYPE html>
<!-- top secret comment -->
<html>
<head>
  <style type="text/css">
    body { color: red; }
  </style>
  <script>
    const x = 1 < 2 ? "<a>bad</a>" : "nope";
    console.log(x);
  </script>
</head>
<body>
  <nav><a href="/home">Home</a><nav><span>Sub</span></nav></nav>
  <noscript>Enable JavaScript</noscript>
  <svg width="24" height="24"><g><svg><path d="M0 0"/></svg></g></svg>
  <svg class="icon" viewBox="0 0 10 10" />
  <h1>Visible Title</h1>
  <p>Visible body.</p>
  <footer>Copyright 2026</footer>
</body>
</html>`

	got := CleanHTMLToMarkdown(raw)
	want := "# Visible Title\n\nVisible body."
	if got != want {
		t.Fatalf("CleanHTMLToMarkdown mismatch:\ngot:\n%q\nwant:\n%q", got, want)
	}
}

func TestHTMLCleanGo_HeadingsParagraphsBreaksLists(t *testing.T) {
	raw := `
<h1>Main</h1>
<h2>Section</h2>
<h3>Subsection</h3>
<p>Line one<br>Line two<br/>Line three<br />Line four.</p>
<ul>
  <li>Alpha</li>
  <li>Beta</li>
  <li>Gamma</li>
</ul>`

	got := CleanHTMLToMarkdown(raw)
	want := strings.Join([]string{
		"# Main",
		"",
		"## Section",
		"",
		"### Subsection",
		"",
		"Line one",
		"Line two",
		"Line three",
		"Line four.",
		"",
		"- Alpha",
		"- Beta",
		"- Gamma",
	}, "\n")

	if got != want {
		t.Fatalf("CleanHTMLToMarkdown mismatch:\ngot:\n%s\n\nwant:\n%s", got, want)
	}
}

func TestHTMLCleanGo_InlineFormattingAndPreCode(t *testing.T) {
	raw := `<p>Use <strong>bold</strong>, <em>italic</em>, and <code>fmt.Println("hi")</code>.</p>
<pre><code>func main() {
    if a &lt; b &amp;&amp; b &gt; c {
        return
    }

    println("ok")
}</code></pre>
<p>After code.</p>`

	got := CleanHTMLToMarkdown(raw)
	want := strings.Join([]string{
		"Use **bold**, *italic*, and `fmt.Println(\"hi\")`.",
		"",
		"```",
		"func main() {",
		"    if a < b && b > c {",
		"        return",
		"    }",
		"",
		"    println(\"ok\")",
		"}",
		"```",
		"",
		"After code.",
	}, "\n")

	if got != want {
		t.Fatalf("CleanHTMLToMarkdown mismatch:\ngot:\n%s\n\nwant:\n%s", got, want)
	}
}

func TestHTMLCleanGo_LinksAndUTMStripping(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "strips all utm params",
			raw:  `<a href="https://example.com/post?utm_source=newsletter&amp;utm_medium=email&amp;utm_campaign=launch">Read</a>`,
			want: `[Read](https://example.com/post)`,
		},
		{
			name: "preserves non-utm params and fragment",
			raw:  `<a href="https://example.com/search?q=go&amp;utm_source=x&amp;page=2&amp;UTM_TERM=test#top">Results</a>`,
			want: `[Results](https://example.com/search?page=2&q=go#top)`,
		},
		{
			name: "single quoted and unquoted href",
			raw:  `<a href='https://a.test/?utm_id=1'>One</a> <a href=https://b.test/?utm_content=2>Two</a>`,
			want: `[One](https://a.test/) [Two](https://b.test/)`,
		},
		{
			name: "nested formatting inside anchor",
			raw:  `<a href="https://example.com/?utm_source=s"><strong>Bold Link</strong></a>`,
			want: `[**Bold Link**](https://example.com/)`,
		},
		{
			name: "empty anchor text falls back to url",
			raw:  `<a href="https://example.com/only?utm_source=s">   </a>`,
			want: `https://example.com/only`,
		},
		{
			name: "identical text and url does not duplicate",
			raw:  `<a href="https://example.com/same">https://example.com/same</a>`,
			want: `https://example.com/same`,
		},
		{
			name: "javascript href stripped to text",
			raw:  `<a href="javascript:alert(1)">Click</a>`,
			want: `Click`,
		},
		{
			name: "mailto and fragment untouched",
			raw:  `<a href="mailto:test@example.com">Mail</a> <a href="#sec">Jump</a>`,
			want: `[Mail](mailto:test@example.com) [Jump](#sec)`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := CleanHTMLToMarkdown(tc.raw); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestHTMLCleanGo_EntitiesAndBlankLineCollapsing(t *testing.T) {
	raw := `<p>A &amp; B &lt; C &gt; D &quot;quoted&quot; &#39;single&#39; &#x2014; end.</p>
<p></p>
<p>   </p>
<p></p>
<br><br><br><br>
<p>Second paragraph.</p>`

	got := CleanHTMLToMarkdown(raw)
	want := "A & B < C > D \"quoted\" 'single' \u2014 end.\n\nSecond paragraph."
	if got != want {
		t.Fatalf("CleanHTMLToMarkdown mismatch:\ngot:\n%q\nwant:\n%q", got, want)
	}
}

func TestHTMLCleanGo_QuotedAngleBracketAndUnclosedTags(t *testing.T) {
	raw := `<div data-expr="a > b">Hello</div><a href="https://example.com/?utm_source=t">Open<pre>line1`
	got := CleanHTMLToMarkdown(raw)
	if !strings.Contains(got, "Hello") {
		t.Errorf("expected 'Hello' in output, got %q", got)
	}
	if !strings.Contains(got, "line1") {
		t.Errorf("expected 'line1' in output, got %q", got)
	}
	if !strings.Contains(got, "https://example.com/") {
		t.Errorf("expected cleaned URL in output, got %q", got)
	}
	if strings.Contains(got, "utm_source") {
		t.Errorf("expected utm_source stripped, got %q", got)
	}
	if !strings.HasSuffix(got, "```") {
		t.Errorf("expected unclosed pre fence to be closed, got %q", got)
	}
}

func TestHTMLCleanGo_FullDocument(t *testing.T) {
	raw := `<html>
<head><title>Doc</title><style>.x{display:none}</style></head>
<body>
  <nav>Menu</nav>
  <article>
    <h1>Guide &amp; Tips</h1>
    <p>Visit <a href="https://docs.example.com/start?ref=1&amp;utm_source=blog">the docs</a> for <strong>quick</strong> setup.</p>
    <h2>Steps</h2>
    <ol>
      <li>Run <code>go test</code></li>
      <li>Check <em>results</em></li>
    </ol>
  </article>
  <footer>Bye</footer>
  <script>alert("x")</script>
</body>
</html>`

	got := CleanHTMLToMarkdown(raw)
	for _, wantSub := range []string{
		"# Guide & Tips",
		"[the docs](https://docs.example.com/start?ref=1)",
		"**quick**",
		"## Steps",
		"- Run `go test`",
		"- Check *results*",
	} {
		if !strings.Contains(got, wantSub) {
			t.Errorf("missing %q in:\n%s", wantSub, got)
		}
	}
	for _, forbid := range []string{"Menu", "Bye", "display:none", "alert(", "utm_source"} {
		if strings.Contains(got, forbid) {
			t.Errorf("unexpected %q in:\n%s", forbid, got)
		}
	}
}
