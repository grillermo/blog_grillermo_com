// Package importer moves blog.grillermo.com's posts out of the Astro site:
// frontmatter from the Markdown files, bodies from the built pages (what
// visitors saw), split into blogllermo blocks; then checks the result against
// the Astro page.
package importer

import (
	"bytes"
	"errors"
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Page is what the import reads from a post page: the header (.prose > .title)
// and the body, every node after the header inside .prose. Astro's pages and
// the theme's have the same structure.
type Page struct {
	Header *html.Node
	Body   []*html.Node
}

// ReadPage finds .prose in a whole post page.
func ReadPage(src []byte) (*Page, error) {
	doc, err := html.Parse(bytes.NewReader(src))
	if err != nil {
		return nil, err
	}
	prose := find(doc, func(n *html.Node) bool { return n.DataAtom == atom.Div && hasClass(n, "prose") })
	if prose == nil {
		return nil, errors.New("no div.prose")
	}
	p := &Page{}
	for c := prose.FirstChild; c != nil; c = c.NextSibling {
		switch {
		case p.Header != nil:
			p.Body = append(p.Body, c)
		case c.Type == html.ElementNode && hasClass(c, "title"):
			p.Header = c
		}
	}
	if p.Header == nil {
		return nil, errors.New("no .title in .prose")
	}
	return p, nil
}

// Text is the text of nodes, each text node apart from the next and every run
// of whitespace (non-breaking spaces too) one space. Comments are not text.
func Text(nodes ...*html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			b.WriteString(n.Data)
			b.WriteByte(' ')
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	for _, n := range nodes {
		walk(n)
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func find(n *html.Node, match func(*html.Node) bool) *html.Node {
	if n.Type == html.ElementNode && match(n) {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if f := find(c, match); f != nil {
			return f
		}
	}
	return nil
}

func hasClass(n *html.Node, class string) bool {
	for _, a := range n.Attr {
		if a.Key == "class" && slices.Contains(strings.Fields(a.Val), class) {
			return true
		}
	}
	return false
}
