package importer

import (
	"fmt"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Shape is what must survive the import of a body.
//
// Limits: embeds (iframe, object, embed, video, audio) always stand alone, as
// Split makes them, so a paragraph merged into or split from one is not
// detected. <hr> and the fallback children of an embed count as paragraphs.
type Shape struct {
	Text       string   // whitespace-normalised
	Paragraphs int      // stretches of content between block boundaries or two or more <br>
	Breaks     int      // single <br> with content before and after in the same stretch
	Blank      int      // blank lines that <br>s show, past those a paragraph break stands for
	Media      []string // img, iframe, embed, video, audio, source src and object data, in order
}

// ShapeOf walks a body.
func ShapeOf(body []*html.Node) Shape {
	w := shaper{}
	for _, n := range body {
		w.walk(n)
	}
	w.boundary()
	w.lineEnd()
	w.shape.Text = Text(body...)
	return w.shape
}

type shaper struct {
	shape   Shape
	content bool // the current stretch has content
	brs     int  // <br>s since the last content in this stretch

	// Blank lines follow how a browser lays the body out, where an embed
	// is content in a line like an image, not a block.
	bContent bool // the current run of lines has content
	bBrs     int  // <br>s since the last content in this run of lines
	depth    int  // blocks around the walk; 0 is loose in the body
	inEmbed  int  // embeds around the walk: their insides are not laid out
}

// seen is content: one <br> before it in the stretch is a line break, two or
// more a paragraph break.
func (w *shaper) seen() {
	switch {
	case w.content && w.brs == 1:
		w.shape.Breaks++
	case w.content && w.brs >= 2:
		w.shape.Paragraphs++
	}
	w.content, w.brs = true, 0
}

// boundary ends a stretch.
func (w *shaper) boundary() {
	if w.content {
		w.shape.Paragraphs++
	}
	w.content, w.brs = false, 0
}

// lineContent is content in a run of lines. The <br>s before it show
// blank lines: all of them at the start of the run; after content, those
// past the two of a paragraph break (the margin between paragraphs shows the
// first blank line).
func (w *shaper) lineContent() {
	if w.inEmbed > 0 {
		return
	}
	switch {
	case !w.bContent:
		w.shape.Blank += w.bBrs
	case w.bBrs >= 2:
		w.shape.Blank += w.bBrs - 2
	}
	w.bContent, w.bBrs = true, 0
}

// lineEnd ends a run of lines at a block. n <br>s after its content show n-1
// blank lines; loose in the body, the run becomes a <p> whose margin shows
// one of them.
func (w *shaper) lineEnd() {
	if w.inEmbed > 0 {
		return
	}
	switch {
	case !w.bContent:
		w.shape.Blank += w.bBrs
	case w.bBrs >= 2 && w.depth == 0:
		w.shape.Blank += w.bBrs - 2
	case w.bBrs >= 2:
		w.shape.Blank += w.bBrs - 1
	}
	w.bContent, w.bBrs = false, 0
}

func (w *shaper) walk(n *html.Node) {
	switch n.Type {
	case html.TextNode:
		if strings.TrimSpace(n.Data) != "" {
			w.seen()
			w.lineContent()
		}
	case html.ElementNode:
		if n.DataAtom == atom.Br {
			w.brs++
			if w.inEmbed == 0 {
				w.bBrs++
			}
			return
		}
		if src := mediaSource(n); src != "" {
			w.shape.Media = append(w.shape.Media, src)
		}
		block := !inline[n.DataAtom]
		lines := block && !embeds[n.DataAtom] // a block in the layout
		if block {
			w.boundary()
		}
		if lines {
			w.lineEnd()
			w.depth++
		}
		if media[n.DataAtom] {
			w.seen()
			w.lineContent()
		}
		if embeds[n.DataAtom] {
			w.inEmbed++
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			w.walk(c)
		}
		if embeds[n.DataAtom] {
			w.inEmbed--
		}
		if block {
			w.boundary()
		}
		if lines {
			w.lineEnd()
			w.depth--
		}
	}
}

func mediaSource(n *html.Node) string {
	key := "src"
	switch n.DataAtom {
	case atom.Img, atom.Iframe, atom.Embed, atom.Video, atom.Audio, atom.Source:
	case atom.Object:
		key = "data"
	default:
		return ""
	}
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

// Compare says how got differs from want, or nil.
func Compare(want, got Shape) error {
	switch {
	case want.Text != got.Text:
		return fmt.Errorf("text differs: %s", firstDiff(want.Text, got.Text))
	case want.Paragraphs != got.Paragraphs:
		return fmt.Errorf("%d paragraphs, want %d", got.Paragraphs, want.Paragraphs)
	case want.Breaks != got.Breaks:
		return fmt.Errorf("%d line breaks, want %d", got.Breaks, want.Breaks)
	case want.Blank != got.Blank:
		return fmt.Errorf("%d blank lines, want %d", got.Blank, want.Blank)
	case !slices.Equal(want.Media, got.Media):
		return fmt.Errorf("images and embeds %q, want %q", got.Media, want.Media)
	}
	return nil
}

// firstDiff shows both texts around the first byte where they differ.
func firstDiff(want, got string) string {
	i := 0
	for i < len(want) && i < len(got) && want[i] == got[i] {
		i++
	}
	around := func(s string) string {
		from, to := max(0, i-40), min(len(s), i+40)
		return strings.ToValidUTF8(s[from:to], "")
	}
	return fmt.Sprintf("at byte %d: want …%s…, got …%s…", i, around(want), around(got))
}
