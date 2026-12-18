package importer

import (
	"strings"
	"testing"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// astroPage is a post page shaped as both Astro and the theme build it.
func astroPage(header, body string) string {
	return `<!doctype html><html><head><title>x</title></head><body><main><article><div class="hero-image"></div><div class="prose"><div class="title">` +
		header + "</div>\n" + body + "</div></article></main></body></html>"
}

// nodes parses an HTML fragment as the content of a div.
func nodes(t *testing.T, src string) []*html.Node {
	t.Helper()
	ns, err := html.ParseFragment(strings.NewReader(src), &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div})
	if err != nil {
		t.Fatal(err)
	}
	return ns
}

func TestReadPage(t *testing.T) {
	p, err := ReadPage([]byte(astroPage(
		`<div class="date"><time datetime="2005-11-25T10:26:00.000Z">Nov 25, 2005</time></div><h1></h1><hr>`,
		"Sigur Ros es lo de hoy.<br>\nLa voz.<br><br>\n<p>Otro &amp; más.</p>\n")))
	if err != nil {
		t.Fatal(err)
	}
	if got := Text(p.Header); got != "Nov 25, 2005" {
		t.Errorf("header %q", got)
	}
	if got := Text(p.Body...); got != "Sigur Ros es lo de hoy. La voz. Otro & más." {
		t.Errorf("body %q", got)
	}
	if _, err := ReadPage([]byte("<p>no prose</p>")); err == nil {
		t.Error("a page without .prose was read")
	}
	if _, err := ReadPage([]byte(`<div class="prose"><p>no title</p></div>`)); err == nil {
		t.Error("a .prose without .title was read")
	}
}

func TestText(t *testing.T) {
	if got := Text(nodes(t, "a<b>b</b>\n\n  c<!-- no --><br>d\u00a0e")...); got != "a b c d e" {
		t.Errorf("%q", got)
	}
}
