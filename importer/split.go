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

// embeds are media a browser lays out in a line, like an image, though
// Split makes each a block of its own.
var embeds = map[atom.Atom]bool{
	atom.Iframe: true, atom.Embed: true, atom.Object: true, atom.Video: true, atom.Audio: true,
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
	// afterEmbed: the last block was an embed, which a browser lays out in a
	// line. An inline tag holding a block is also laid out in a line, but the
	// <br>s after it are not adjusted the same way: no post has loose content
	// right after one, and if one did, Compare would report its blank lines.
	afterEmbed := false
	// add splits the children of a <p>, or with p nil a run of loose nodes
	// that gets a <p> of its own.
	add := func(p *html.Node, kids []*html.Node) error {
		var attrs []html.Attribute
		if p != nil {
			attrs = p.Attr
		}
		pieces := cutAtBreaks(kids)
		for i, piece := range pieces {
			el := element("p", attrs, piece)
			if p == nil && i == 0 && afterEmbed {
				// The embed's line ended at the first <br>; a second
				// was a paragraph break, which the margin shows.
				brs := edgeBreaks(el, true)
				dropBreaks(brs[:min(2, len(brs))])
			}
			if p == nil && i == len(pieces)-1 && hasContent(el) {
				brs := edgeBreaks(el, false)
				dropBreaks(brs[:marginBreaks(len(brs))])
			}
			trimEdges(el)
			switch {
			case hasContent(el):
			case !hasBr(el):
				continue
			case p == nil:
				// Only blank lines between blocks: a <div> shows them without
				// the margins of a <p>.
				el.Data, el.DataAtom = "div", atom.Div
			}
			var b strings.Builder
			if err := html.Render(&b, el); err != nil {
				return err
			}
			out = append(out, b.String())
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
		// <br>s that end loose content, before this tag.
		tail := -1
		if hasContent(run...) {
			tail = len(edgeBreaks(element("p", nil, run), false))
		}
		if err := add(nil, run); err != nil {
			return nil, err
		}
		run = nil
		afterEmbed = embeds[n.DataAtom]
		if inline[n.DataAtom] && tail >= 0 && tail < 2 {
			// An inline tag holding a block goes on the line of the loose
			// content before it: its first <br>s end that line, and with
			// the content's own they make a paragraph break, which the
			// margin of the content's <p> shows.
			n = clone(n)
			brs := edgeBreaks(n, true)
			dropBreaks(brs[:min(len(brs), 2-tail)])
		}
		if n.DataAtom == atom.P {
			if err := add(n, children(n)); err != nil {
				return nil, err
			}
			continue
		}
		if !hasContent(n) && !hasBr(n) {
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
// whitespace, comments and inline tags with no content between them (a <br>
// inside one counts), and content on both sides. The margin
// between the two paragraphs stands for the blank line the first two <br>s
// made; any more <br>s start the next piece, so their blank lines still show.
// Breaks with content on one side only are no cut: they stay.
func cutAtBreaks(nodes []*html.Node) [][]*html.Node {
	var pieces [][]*html.Node
	var cur []*html.Node
	for i := 0; i < len(nodes); {
		if !breaksOnly(nodes[i]) {
			cur = append(cur, nodes[i])
			i++
			continue
		}
		j := i
		var brs []*html.Node
		for j < len(nodes) && (isBlank(nodes[j]) || isEmptyInline(nodes[j])) {
			brs = appendBreaks(brs, nodes[j])
			j++
		}
		if len(brs) >= 2 && hasContent(cur...) && hasContent(nodes[j:]...) {
			// <br>s that end an inline tag before the run belong to it,
			// and stay there: past the first, each shows a blank line.
			cut := 2
			if len(edgeBreaks(element("p", nil, cur), false)) > 0 {
				cut = 1
			}
			pieces = append(pieces, cur)
			cur = slices.Clone(brs[cut:])
		} else {
			cur = append(cur, nodes[i:j]...)
		}
		i = j
	}
	return append(pieces, cur)
}

// edgeBreaks are the <br>s at the start (or the end) of n's content, at any
// depth, outermost in first: the ones nearest the edge come first.
func edgeBreaks(n *html.Node, start bool) []*html.Node {
	var brs []*html.Node
	var walk func(n *html.Node) bool // false once content is reached
	walk = func(n *html.Node) bool {
		c := n.LastChild
		if start {
			c = n.FirstChild
		}
		for ; c != nil; c = next(c, start) {
			switch {
			case isBr(c):
				brs = append(brs, c)
			case isBlank(c):
			case c.Type == html.ElementNode && inline[c.DataAtom] && !media[c.DataAtom]:
				if !walk(c) {
					return false
				}
			default:
				return false
			}
		}
		return true
	}
	walk(n)
	return brs
}

func next(n *html.Node, forward bool) *html.Node {
	if forward {
		return n.NextSibling
	}
	return n.PrevSibling
}

// marginBreaks is how many of the n <br>s that end loose text go: the margin
// of the <p> made for it shows one blank line, and a lone <br> left at the
// end would show nothing.
func marginBreaks(n int) int {
	switch {
	case n < 2:
		return 0
	case n == 2:
		return 2
	}
	return 1
}

// dropBreaks takes brs out of their tree.
func dropBreaks(brs []*html.Node) {
	for _, br := range brs {
		br.Parent.RemoveChild(br)
	}
}

// element is <tag attrs>kids</tag>, kids cloned.
func element(tag string, attrs []html.Attribute, kids []*html.Node) *html.Node {
	p := &html.Node{Type: html.ElementNode, Data: tag, DataAtom: atom.Lookup([]byte(tag)), Attr: slices.Clone(attrs)}
	for _, k := range kids {
		p.AppendChild(clone(k))
	}
	return p
}

// trimEdges takes whitespace off both ends of el's text, dropping text nodes
// left empty.
func trimEdges(el *html.Node) {
	for f := el.FirstChild; f != nil && f.Type == html.TextNode; f = el.FirstChild {
		if f.Data = strings.TrimLeft(f.Data, " \t\r\n"); f.Data != "" {
			break
		}
		el.RemoveChild(f)
	}
	for l := el.LastChild; l != nil && l.Type == html.TextNode; l = el.LastChild {
		if l.Data = strings.TrimRight(l.Data, " \t\r\n"); l.Data != "" {
			break
		}
		el.RemoveChild(l)
	}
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

// appendBreaks appends the <br>s in n, n included, in order.
func appendBreaks(brs []*html.Node, n *html.Node) []*html.Node {
	if isBr(n) {
		return append(brs, n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		brs = appendBreaks(brs, c)
	}
	return brs
}

// isEmptyInline: an inline tag with no content, maybe holding <br>s.
func isEmptyInline(n *html.Node) bool {
	return n.Type == html.ElementNode && inline[n.DataAtom] && !hasContent(n)
}

// breaksOnly: a <br>, or an inline tag holding <br>s and no content.
func breaksOnly(n *html.Node) bool { return isEmptyInline(n) && hasBr(n) }

func isBr(n *html.Node) bool { return n.Type == html.ElementNode && n.DataAtom == atom.Br }

// hasBr: a <br> among nodes, at any depth. A <br> with no text shows a blank line.
func hasBr(nodes ...*html.Node) bool {
	for _, n := range nodes {
		if isBr(n) || hasBr(children(n)...) {
			return true
		}
	}
	return false
}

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
