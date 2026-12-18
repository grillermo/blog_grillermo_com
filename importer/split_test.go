package importer

import (
	"slices"
	"testing"
)

func TestSplit(t *testing.T) {
	for src, want := range map[string][]string{
		// Loose text, as most WordPress posts are.
		"Sigur Ros.<br>\nLa voz.<br>\n<br>\nOtro.\n": {"<p>Sigur Ros.<br/>\nLa voz.</p>", "<p>Otro.</p>"},
		"a<br><br><br>b": {"<p>a</p>", "<p>b</p>"},
		`<p class="x">a<br> <!-- c --> <br>b</p>`: {`<p class="x">a</p>`, `<p class="x">b</p>`},
		"<p>a<br>b</p>":  {"<p>a<br/>b</p>"},
		"<p>\n  a  </p>": {"<p>a</p>"},
		// Other elements stay whole.
		"<div>a<br><br>b</div>":                                   {"<div>a<br/><br/>b</div>"},
		"<b>Hola</b> mundo<ul><li>x</li></ul>tail":                {"<p><b>Hola</b> mundo</p>", "<ul><li>x</li></ul>", "<p>tail</p>"},
		`<iframe src="https://www.youtube.com/embed/x"></iframe>`: {`<iframe src="https://www.youtube.com/embed/x"></iframe>`},
		`<img src="/uploads/a.jpg">`:                              {`<p><img src="/uploads/a.jpg"/></p>`},
		"x<span><div>a</div></span>y":                             {"<p>x</p>", "<span><div>a</div></span>", "<p>y</p>"},
		// Double breaks below the top level are not cut.
		"<p><em>a<br><br>b</em></p>": {"<p><em>a<br/><br/>b</em></p>"},
		"<hr>":                       {"<hr/>"},
		// Nothing in it.
		"<p><br><br></p>\n<!-- x -->\n \n<div> </div><span></span>": nil,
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
