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
	Media      []string // img, iframe, embed, video, audio, source src and object data, in order
}

// ShapeOf walks a body.
func ShapeOf(body []*html.Node) Shape {
	w := shaper{}
	for _, n := range body {
		w.walk(n)
	}
	w.boundary()
	w.shape.Text = Text(body...)
	return w.shape
}

type shaper struct {
	shape   Shape
	content bool // the current stretch has content
	brs     int  // <br>s since the last content in this stretch
}

func (w *shaper) seen() {
	if w.content && w.brs == 1 {
		w.shape.Breaks++
	}
	w.content, w.brs = true, 0
}

func (w *shaper) boundary() {
	if w.content {
		w.shape.Paragraphs++
	}
	w.content, w.brs = false, 0
}

func (w *shaper) walk(n *html.Node) {
	switch n.Type {
	case html.TextNode:
		if strings.TrimSpace(n.Data) != "" {
			w.seen()
		}
	case html.ElementNode:
		if n.DataAtom == atom.Br {
			w.brs++
			if w.brs == 2 {
				w.boundary()
			}
			return
		}
		if src := mediaSource(n); src != "" {
			w.shape.Media = append(w.shape.Media, src)
		}
		block := !inline[n.DataAtom]
		if block {
			w.boundary()
		}
		if media[n.DataAtom] {
			w.seen()
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			w.walk(c)
		}
		if block {
			w.boundary()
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
