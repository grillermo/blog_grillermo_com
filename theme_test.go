package main

import (
	"bytes"
	"html/template"
	"strings"
	"testing"
	"time"

	site "bloggrillermo/theme"

	"github.com/grillermo/blogllermo/store"
	"github.com/grillermo/blogllermo/theme"
)

func loadTheme(t *testing.T) *theme.Theme {
	t.Helper()
	th, err := theme.Load(site.FS)
	if err != nil {
		t.Fatal(err)
	}
	return th
}

func render(t *testing.T, th *theme.Theme, name string, p *theme.Page) string {
	t.Helper()
	p.Site = &th.Config.Site
	var b bytes.Buffer
	if err := th.Render(&b, name, p); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// hero is a post with every field the theme shows.
func hero(th *theme.Theme) *store.Post {
	return &store.Post{ID: 7, Slug: "hero", URL: "/blog/hero/",
		PublishedAt: time.Date(2020, 7, 16, 1, 45, 11, 0, time.UTC).In(th.Loc),
		Fields:      map[string]string{"title": "Hola", "updated": "2020-12-24T02:46:38Z", "heroImage": "/uploads/2020/07/a.jpg"},
		TermsBy:     map[string][]store.Term{"categories": {{Taxonomy: "categories", Slug: "musica", Name: "musica"}}}}
}

// A post page as the Astro BlogPost layout drew it; the editor only for the admin.
func TestPostPage(t *testing.T) {
	th := loadTheme(t)
	page := func(admin bool) string {
		return render(t, th, "post", &theme.Page{Path: "/blog/hero/", Admin: admin, Post: hero(th), Blocks: []template.HTML{"<p>Hola.</p>"}})
	}
	v := page(false)
	for _, want := range []string{
		`<link rel="canonical" href="https://blog.grillermo.com/blog/hero/" />`,
		"<title>Hola</title>",
		`<img src="/uploads/2020/07/a.jpg" alt="" />`,
		// 01:45 UTC is the evening before in Mexico City, where the Astro site was built.
		`<time datetime="2020-07-16T01:45:11.000Z">Jul 15, 2020</time>`,
		`<div class="last-updated-on">Last updated on <time datetime="2020-12-24T02:46:38.000Z">Dec 23, 2020</time></div>`,
		"<h1>Hola</h1>",
		`<div class="categories"><a href="/category/musica/" class="category-tag">musica</a></div>`,
		"<hr />",
		"<p>Hola.</p>",
	} {
		if !strings.Contains(v, want) {
			t.Fatalf("visitor page lacks %q:\n%s", want, v)
		}
	}
	if strings.Index(v, "<hr />") > strings.Index(v, "<p>Hola.</p>") {
		t.Fatalf("the body must follow the .title block:\n%s", v)
	}
	for _, leak := range []string{"data-bl-", `class="bl-`, "/_bl/", "admin.css", "admin-bar"} {
		if strings.Contains(v, leak) {
			t.Fatalf("visitor page contains %q", leak)
		}
	}
	a := page(true)
	for _, want := range []string{`data-bl-post="7"`, `data-bl-field="title"`, `data-bl-image-field="heroImage"`, `data-bl-date-field="updated"`,
		`data-bl-terms="categories"`, `data-bl-term-picker="categories"`, `data-bl-add="description"`, "data-bl-composer", "admin.css", "admin-bar"} {
		if !strings.Contains(a, want) {
			t.Fatalf("admin page lacks %q:\n%s", want, a)
		}
	}
}

// A post with only a title and a body, as most old posts are: an empty
// .hero-image (as Astro drew it), no "Last updated", no categories.
func TestSparsePost(t *testing.T) {
	th := loadTheme(t)
	p := &store.Post{ID: 8, Slug: "sparse", URL: "/blog/sparse/",
		PublishedAt: time.Date(2015, 4, 6, 11, 10, 0, 0, time.UTC).In(th.Loc),
		Fields:      map[string]string{"title": "~_~"}}
	v := render(t, th, "post", &theme.Page{Path: "/blog/sparse/", Post: p, Blocks: []template.HTML{"<p>I can feel it</p>"}})
	if !strings.Contains(v, `<div class="hero-image">`) {
		t.Fatalf("sparse post lacks the empty .hero-image:\n%s", v)
	}
	for _, absent := range []string{"<img", `class="last-updated-on"`, `class="categories"`} {
		if strings.Contains(v, absent) {
			t.Fatalf("sparse post contains %q:\n%s", absent, v)
		}
	}
}

// An "updated" that is not a date draws no "Last updated on Jan 1, 0001".
func TestUnreadableUpdated(t *testing.T) {
	th := loadTheme(t)
	p := hero(th)
	p.Fields["updated"] = "nope"
	v := render(t, th, "post", &theme.Page{Path: "/blog/hero/", Post: p})
	if strings.Contains(v, "Last updated") {
		t.Fatalf("an unreadable updated date was drawn:\n%s", v)
	}
}

func TestListAndFixedPages(t *testing.T) {
	th := loadTheme(t)
	p := hero(th)
	for name, wants := range map[string][]string{
		"home":       {"<title>Grillerblog</title>", `<h1 class="post-title">Hola</h1>`, "<p>Hola.</p>", `<a href="/blog/">Older posts →</a>`},
		"archive":    {`<a href="/blog/hero/">`, `<img src="/uploads/2020/07/a.jpg" alt="" loading="lazy" />`, `<h4 class="title">Hola</h4>`, `<p class="date"><time datetime="2020-07-16T01:45:11.000Z">Jul 15, 2020</time></p>`},
		"term":       {"<title>musica — Grillerblog</title>", "<h1>musica</h1>", "<p>1 post</p>", `<span class="title">Hola</span>`},
		"about":      {"<title>About Me</title>", "<h1>About Me</h1>", "Lorem ipsum dolor sit amet, consectetur adipiscing elit"},
		"journal":    {"<title>Journal | Brook</title>", "No posts found."},
		"styleguide": {"<title>Styleguide | Brook</title>"},
		"404":        {"<title>404 - Page Not Found | Brook</title>"},
	} {
		html := render(t, th, name, &theme.Page{Path: "/", Post: p, Posts: []*store.Post{p}, Blocks: []template.HTML{"<p>Hola.</p>"},
			Term: &store.Term{Taxonomy: "categories", Slug: "musica", Name: "musica"}})
		for _, want := range wants {
			if !strings.Contains(html, want) {
				t.Errorf("%s lacks %q:\n%s", name, want, html)
			}
		}
	}
}

func TestFeed(t *testing.T) {
	th := loadTheme(t)
	untitled := &store.Post{Slug: "1001", URL: "/blog/1001/", PublishedAt: time.Date(2005, 11, 25, 10, 26, 0, 0, time.UTC), Fields: map[string]string{"title": ""}}
	var b bytes.Buffer
	if err := th.RenderFeed(&b, theme.Feed{Site: &th.Config.Site, Entries: []theme.FeedEntry{{Post: hero(th)}, {Post: untitled}}}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"<channel><title>Grillerblog</title><description>Writings</description><link>https://blog.grillermo.com/</link>",
		"<item><title>Hola</title><link>https://blog.grillermo.com/blog/hero/</link>",
		"<pubDate>Thu, 16 Jul 2020 01:45:11 GMT</pubDate><category>musica</category></item>",
		"<item><link>https://blog.grillermo.com/blog/1001/</link>",
	} {
		if !strings.Contains(b.String(), want) {
			t.Fatalf("feed lacks %q:\n%s", want, b.String())
		}
	}
}
