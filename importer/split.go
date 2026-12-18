package importer

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// inline elements join loose text into a paragraph; any other element is a
// block of its own.
var inline = map[atom.Atom]bool{
	atom.A: true, atom.Abbr: true, atom.B: true, atom.Bdi: true, atom.Bdo: true, atom.Br: true,
	atom.Cite: true, atom.Code: true, atom.Data: true, atom.Del: true, atom.Dfn: true, atom.Em: true,
	atom.Font: true, atom.I: true, atom.Img: true, atom.Ins: true, atom.Kbd: true, atom.Label: true,
	atom.Mark: true, atom.Q: true, atom.S: true, atom.Samp: true, atom.Small: true, atom.Span: true,
	atom.Strike: true, atom.Strong: true, atom.Sub: true, atom.Sup: true, atom.Time: true,
	atom.Tt: true, atom.U: true, atom.Var: true, atom.Wbr: true,
}

// closesP are the elements whose start tag closes an open <p>: inside a <p>
// a browser would end the paragraph there and re-parse it into pieces.
var closesP = map[atom.Atom]bool{
	atom.Address: true, atom.Article: true, atom.Aside: true, atom.Blockquote: true,
	atom.Center: true, atom.Details: true, atom.Div: true, atom.Dl: true, atom.Fieldset: true,
	atom.Figure: true, atom.Footer: true, atom.Form: true, atom.H1: true, atom.H2: true,
	atom.H3: true, atom.H4: true, atom.H5: true, atom.H6: true, atom.Header: true, atom.Hr: true,
	atom.Main: true, atom.Menu: true, atom.Nav: true, atom.Ol: true, atom.P: true, atom.Pre: true,
	atom.Section: true, atom.Table: true, atom.Ul: true,
}

// holdsBlock: some element inside n, at any depth, would close an open <p>.
// An inline tag holding one cannot go into a paragraph, so it is a block of
// its own, unchanged.
func holdsBlock(n *html.Node) bool {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && (closesP[c.DataAtom] || holdsBlock(c)) {
			return true
		}
	}
	return false
}

// media are elements that are content without any text.
var media = map[atom.Atom]bool{
	atom.Img: true, atom.Iframe: true, atom.Embed: true, atom.Object: true,
	atom.Video: true, atom.Audio: true, atom.Hr: true,
}

// Split turns a post body (the nodes after .title in .prose) into blocks, each
// one element's HTML.
func Split(body []*html.Node) ([]string, error) {
	var out []string
	var run []*html.Node
	add := func(attrs []html.Attribute, kids []*html.Node) error {
		for _, piece := range cutAtBreaks(kids) {
			if !hasContent(piece...) {
				continue
			}
			s, err := paragraph(attrs, piece)
			if err != nil {
				return err
			}
			out = append(out, s)
		}
		return nil
	}
	for _, n := range body {
		switch {
		case n.Type == html.TextNode || n.Type == html.ElementNode && inline[n.DataAtom] && !holdsBlock(n):
			run = append(run, n)
			continue
		case n.Type != html.ElementNode: // comments
			continue
		}
		if err := add(nil, run); err != nil {
			return nil, err
		}
		run = nil
		if n.DataAtom == atom.P {
			if err := add(n.Attr, children(n)); err != nil {
				return nil, err
			}
			continue
		}
		if !hasContent(n) {
			continue
		}
		var b strings.Builder
		if err := html.Render(&b, n); err != nil {
			return nil, err
		}
		out = append(out, b.String())
	}
	if err := add(nil, run); err != nil {
		return nil, err
	}
	return out, nil
}

// cutAtBreaks cuts nodes where two or more <br> follow one another, with only
// whitespace and comments between them; the <br>s of the cut are dropped.
func cutAtBreaks(nodes []*html.Node) [][]*html.Node {
	var pieces [][]*html.Node
	var cur []*html.Node
	for i := 0; i < len(nodes); {
		if !isBr(nodes[i]) {
			cur = append(cur, nodes[i])
			i++
			continue
		}
		j, brs := i, 0
		for j < len(nodes) && (isBr(nodes[j]) || isBlank(nodes[j])) {
			if isBr(nodes[j]) {
				brs++
			}
			j++
		}
		if brs >= 2 {
			pieces = append(pieces, cur)
			cur = nil
		} else {
			cur = append(cur, nodes[i:j]...)
		}
		i = j
	}
	return append(pieces, cur)
}

// paragraph renders <p attrs>kids</p>, trimming whitespace at both ends.
// kids must not be empty (Split only passes pieces with content).
func paragraph(attrs []html.Attribute, kids []*html.Node) (string, error) {
	if len(kids) == 0 {
		return "", nil
	}
	p := &html.Node{Type: html.ElementNode, Data: "p", DataAtom: atom.P, Attr: slices.Clone(attrs)}
	for _, k := range kids {
		p.AppendChild(clone(k))
	}
	if f := p.FirstChild; f.Type == html.TextNode {
		f.Data = strings.TrimLeft(f.Data, " \t\r\n")
	}
	if l := p.LastChild; l.Type == html.TextNode {
		l.Data = strings.TrimRight(l.Data, " \t\r\n")
	}
	var b strings.Builder
	err := html.Render(&b, p)
	return b.String(), err
}

func clone(n *html.Node) *html.Node {
	c := &html.Node{Type: n.Type, DataAtom: n.DataAtom, Data: n.Data, Namespace: n.Namespace, Attr: slices.Clone(n.Attr)}
	for k := n.FirstChild; k != nil; k = k.NextSibling {
		c.AppendChild(clone(k))
	}
	return c
}

func children(n *html.Node) []*html.Node {
	var out []*html.Node
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		out = append(out, c)
	}
	return out
}

func isBr(n *html.Node) bool { return n.Type == html.ElementNode && n.DataAtom == atom.Br }

// isBlank: whitespace-only text, or a comment.
func isBlank(n *html.Node) bool {
	return n.Type == html.CommentNode || n.Type == html.TextNode && strings.TrimSpace(n.Data) == ""
}

// hasContent: some text that is not whitespace, or an image, embed or rule.
func hasContent(nodes ...*html.Node) bool {
	for _, n := range nodes {
		switch {
		case n.Type == html.TextNode && strings.TrimSpace(n.Data) != "":
			return true
		case n.Type == html.ElementNode && media[n.DataAtom]:
			return true
		case n.Type == html.ElementNode && hasContent(children(n)...):
			return true
		}
	}
	return false
}
