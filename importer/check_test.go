package importer

import (
	"slices"
	"strings"
	"testing"
)

func TestShape(t *testing.T) {
	for src, want := range map[string]Shape{
		"a<br>b<br><br>c":           {Text: "a b c", Paragraphs: 2, Breaks: 1},
		"<p>a</p><p>b<br>c</p>":     {Text: "a b c", Paragraphs: 2, Breaks: 1},
		"<p><br>a<br></p>":          {Text: "a", Paragraphs: 1, Blank: 1},
		"a<br><br><br>b":            {Text: "a b", Paragraphs: 2, Blank: 1},
		"<p>a<br><br>b<br><br></p>": {Text: "a b", Paragraphs: 2, Blank: 1},
		"a<br><br><br><div>b</div>": {Text: "a b", Paragraphs: 2, Blank: 1},
		// An embed is content in a line: after it, two <br>s are the paragraph break.
		`<iframe src="/v"></iframe><br><br><br>a`: {Text: "a", Paragraphs: 2, Blank: 1, Media: []string{"/v"}},
		// An embed's fallback is not laid out: its <br>s show no blank lines.
		`<object data="/f">x<br><br>y</object>`:         {Text: "x y", Paragraphs: 2, Media: []string{"/f"}},
		"<div><br></div><br>":                           {Blank: 2},
		"<div>a<div>b</div>c</div>":                     {Text: "a b c", Paragraphs: 3},
		"a<hr>b":                                        {Text: "a b", Paragraphs: 3},
		"<p><em>a<br><br>b</em></p>":                    {Text: "a b", Paragraphs: 2},
		`<audio controls><source src="/s.mp3"></audio>`: {Paragraphs: 1, Media: []string{"/s.mp3"}},
		`x<img src="/a.jpg"><iframe src="/v"></iframe><object data="/f.swf"></object>`: {Text: "x", Paragraphs: 3, Media: []string{"/a.jpg", "/v", "/f.swf"}},
	} {
		got := ShapeOf(nodes(t, src))
		if got.Text != want.Text || got.Paragraphs != want.Paragraphs || got.Breaks != want.Breaks || got.Blank != want.Blank || !slices.Equal(got.Media, want.Media) {
			t.Errorf("%q: %+v, want %+v", src, got, want)
		}
	}
}

// Splitting never changes a body's shape.
func TestSplitKeepsShape(t *testing.T) {
	for _, src := range []string{
		"Sigur Ros.<br>\nLa voz.<br>\n<br>\nOtro.\n<p>Más<br><br>y más</p><div>a<br><br>b</div>",
		`<span style="color:red">Rojo</span><br><br><b>x</b><br>y<ul><li>1</li></ul> fin `,
		`<p>&nbsp;</p><p><img src="/a.jpg"><br><br>pie</p>`,
		`a<br><object data="/f"><embed src="/e"></object><br>b`,
		// The blank lines of 889, autoestima, 808 and reality-check.
		"step.<br><br><br>It’s you.<br>It’s me.<br><br>Mis",
		`<div>S<br><br>Self<br></div><br><div>quote<br></div><br><br><span>H</span>ay<br><br>nada.<br><br><div>Compra</div>`,
		"<p>Esta</p><p><br></p><p><br><object data=\"/f\"></object></p><p></p>",
		"<div>Lo mejor</div><div><br></div><p></p>",
		"a<br><br><br><div>b</div>c<br><br><br><br>",
		"<p>VON BONDIES<br><br><object data=\"/f\"></object></p>",
		"<iframe src=\"/v\"></iframe><span><br></span><span><br></span><span>They</span><br>",
		"<span>Tres<br><br></span><p></p><span>x<br></span><br><br><br>",
		"<p>a<br><span></span><br><br><br>b<span><br><br></span><br><span><br></span>c</p>",
		"<p><b>a<br><br></b><br><br>b<i>c<br></i><br><br>d</p>",
		"No<span><br><blockquote>Es</blockquote></span>x<br><span><br><br><blockquote>y</blockquote></span>",
		"x<br><br><br><iframe src=\"/v\"></iframe><br><br><br>y<iframe src=\"/w\"></iframe><br>z",
	} {
		blocks, err := Split(nodes(t, src))
		if err != nil {
			t.Fatal(err)
		}
		before, after := ShapeOf(nodes(t, src)), ShapeOf(nodes(t, strings.Join(blocks, "\n")))
		if err := Compare(before, after); err != nil {
			t.Errorf("%q → %q: %v", src, blocks, err)
		}
	}
}

func TestCompare(t *testing.T) {
	base := Shape{Text: "uno dos tres", Paragraphs: 2, Breaks: 1, Media: []string{"/a.jpg"}}
	if err := Compare(base, base); err != nil {
		t.Fatal(err)
	}
	for want, got := range map[string]Shape{
		"text":        {Text: "uno dos", Paragraphs: 2, Breaks: 1, Media: []string{"/a.jpg"}},
		"paragraphs":  {Text: "uno dos tres", Paragraphs: 3, Breaks: 1, Media: []string{"/a.jpg"}},
		"line breaks": {Text: "uno dos tres", Paragraphs: 2, Media: []string{"/a.jpg"}},
		"blank lines": {Text: "uno dos tres", Paragraphs: 2, Breaks: 1, Blank: 1, Media: []string{"/a.jpg"}},
		"images":      {Text: "uno dos tres", Paragraphs: 2, Breaks: 1},
	} {
		if err := Compare(base, got); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}
