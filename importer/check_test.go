package importer

import (
	"slices"
	"strings"
	"testing"
)

func TestShape(t *testing.T) {
	for src, want := range map[string]Shape{
		"a<br>b<br><br>c":                               {Text: "a b c", Paragraphs: 2, Breaks: 1},
		"<p>a</p><p>b<br>c</p>":                         {Text: "a b c", Paragraphs: 2, Breaks: 1},
		"<p><br>a<br></p>":                              {Text: "a", Paragraphs: 1},
		"<div>a<div>b</div>c</div>":                     {Text: "a b c", Paragraphs: 3},
		"a<hr>b":                                        {Text: "a b", Paragraphs: 3},
		"<p><em>a<br><br>b</em></p>":                    {Text: "a b", Paragraphs: 2},
		`<audio controls><source src="/s.mp3"></audio>`: {Paragraphs: 1, Media: []string{"/s.mp3"}},
		`x<img src="/a.jpg"><iframe src="/v"></iframe><object data="/f.swf"></object>`: {Text: "x", Paragraphs: 3, Media: []string{"/a.jpg", "/v", "/f.swf"}},
	} {
		got := ShapeOf(nodes(t, src))
		if got.Text != want.Text || got.Paragraphs != want.Paragraphs || got.Breaks != want.Breaks || !slices.Equal(got.Media, want.Media) {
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
		"images":      {Text: "uno dos tres", Paragraphs: 2, Breaks: 1},
	} {
		if err := Compare(base, got); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", want, err)
		}
	}
}
