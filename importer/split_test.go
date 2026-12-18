package importer

import (
	"slices"
	"strings"
	"testing"
)

func TestSplit(t *testing.T) {
	for src, want := range map[string][]string{
		// Loose text, as most WordPress posts are.
		"Sigur Ros.<br>\nLa voz.<br>\n<br>\nOtro.\n": {"<p>Sigur Ros.<br/>\nLa voz.</p>", "<p>Otro.</p>"},
		// Breaks past the two of a cut start the next paragraph: their blank
		// lines show (889's lyrics).
		"a<br><br><br>b":                          {"<p>a</p>", "<p><br/>b</p>"},
		"a<br><br>\n<br><br>b":                    {"<p>a</p>", "<p><br/><br/>b</p>"},
		`<p class="x">a<br> <!-- c --> <br>b</p>`: {`<p class="x">a</p>`, `<p class="x">b</p>`},
		"<p>a<br>b</p>":                           {"<p>a<br/>b</p>"},
		"<p>\n  a  </p>":                          {"<p>a</p>"},
		// Other elements stay whole.
		"<div>a<br><br>b</div>":                                   {"<div>a<br/><br/>b</div>"},
		"<b>Hola</b> mundo<ul><li>x</li></ul>tail":                {"<p><b>Hola</b> mundo</p>", "<ul><li>x</li></ul>", "<p>tail</p>"},
		`<iframe src="https://www.youtube.com/embed/x"></iframe>`: {`<iframe src="https://www.youtube.com/embed/x"></iframe>`},
		`<img src="/uploads/a.jpg">`:                              {`<p><img src="/uploads/a.jpg"/></p>`},
		"x<span><div>a</div></span>y":                             {"<p>x</p>", "<span><div>a</div></span>", "<p>y</p>"},
		// Double breaks below the top level are not cut.
		"<p><em>a<br><br>b</em></p>": {"<p><em>a<br/><br/>b</em></p>"},
		"<hr>":                       {"<hr/>"},
		// Breaks with content on one side only are no cut.
		"<p><br><br>a<br><br></p>": {"<p><br/><br/>a<br/><br/></p>"},
		// Loose blank lines after a block, before text (autoestima's "Hay una película").
		"<div>x</div><br><br>Hay": {"<div>x</div>", "<p><br/><br/>Hay</p>"},
		// Before a block, the margin of the loose text's <p> stands for one.
		"Fin<br><br><div>y</div>":     {"<p>Fin</p>", "<div>y</div>"},
		"Fin<br><br><br><div>y</div>": {"<p>Fin<br/><br/></p>", "<div>y</div>"},
		// Only blank lines (autoestima's and para-siempre's quotes, 808, reality-check).
		"<div>x</div>\n<br>\n<div>y</div>": {"<div>x</div>", "<div><br/></div>", "<div>y</div>"},
		"<p>a</p><p><br></p>":              {"<p>a</p>", "<p><br/></p>"},
		"<div><br></div>":                  {"<div><br/></div>"},
		// After an embed, its line's break and a paragraph break go.
		"<iframe></iframe><br>a":                {"<iframe></iframe>", "<p>a</p>"},
		"<iframe></iframe><br><br><br>a":        {"<iframe></iframe>", "<p><br/>a</p>"},
		"<p><object></object><br><br><br>a</p>": {"<p><object></object></p>", "<p><br/>a</p>"},
		// The same with the <br>s inside inline tags (everybody-plays-the-mime, 882).
		"<iframe></iframe><span><br></span><span><br></span><span>They</span>": {"<iframe></iframe>", "<p><span></span><span></span><span>They</span></p>"},
		"<span>Tres<br><br></span><p></p>":                                     {"<p><span>Tres</span></p>"},
		// Inline tags with no content are part of a run (titulo-censurado).
		"<p>a<br><span></span><br><br>b</p>": {"<p>a</p>", "<p><br/>b</p>"},
		"<p>a<span><br></span><br>b</p>":     {"<p>a</p>", "<p>b</p>"},
		"<p><b>a<br><br></b><br><br>b</p>":   {"<p><b>a<br/><br/></b></p>", "<p><br/>b</p>"},
		// An inline tag holding a block after loose content (como-crear-una-revolucion).
		"No<span><br><blockquote>Es</blockquote></span>": {"<p>No</p>", "<span><blockquote>Es</blockquote></span>"},
		"<span>Tres<br><br></span><br><div>x</div>":      {"<p><span>Tres<br/><br/></span></p>", "<div>x</div>"},
		// No whitespace is left where edge breaks were taken out.
		"<iframe></iframe><br> c": {"<iframe></iframe>", "<p>c</p>"},
		"a<br>\n<br>":             {"<p>a</p>"},
		// Nothing in it.
		"<p></p>\n<!-- x -->\n \n<div> </div><span></span>": nil,
	} {
		got, err := Split(nodes(t, src))
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q:\n got %q\nwant %q", src, got, want)
		}
	}
}

// Split's blocks split again into themselves.
func TestSplitIdempotent(t *testing.T) {
	for _, src := range []string{
		"a<br>\n<br>",
		"<iframe></iframe><br> c",
		"<iframe></iframe>\n<br>\n<br>\n<br>\n x <br>\n<br>\n<br>\n<div>y</div>\n<br>\n",
		"Sigur Ros.<br>\nLa voz.<br>\n<br>\n<br>\nOtro.\n<p> <br> a <br><br> b <br><br> </p>",
		"<div>x</div><br><br>Hay<br><br>nada.<br><br><br><div>y</div><span>Tres<br><br></span><p></p>",
	} {
		once, err := Split(nodes(t, src))
		if err != nil {
			t.Fatal(err)
		}
		twice, err := Split(nodes(t, strings.Join(once, "\n")))
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(once, twice) {
			t.Errorf("%q:\n once %q\ntwice %q", src, once, twice)
		}
	}
}
