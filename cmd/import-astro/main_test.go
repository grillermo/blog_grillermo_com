package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	site "bloggrillermo/theme"

	"github.com/grillermo/blogllermo/store"
	"github.com/grillermo/blogllermo/theme"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func astroPage(header, body string) string {
	return `<!doctype html><html><head><title>x</title></head><body><main><article><div class="hero-image"></div><div class="prose"><div class="title">` +
		header + "</div>\n" + body + "</div></article></main></body></html>"
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	content, dist, db := filepath.Join(dir, "content"), filepath.Join(dir, "dist"), filepath.Join(dir, "data", "blog.db")
	body := "Sigur Ros.<br>\nLa voz.<br>\n<br>\nOtro.\n"
	writeFile(t, filepath.Join(content, "sigur-ros.md"), "---\ntitle: \"\"\npubDate: 2005-11-25T10:26:00.000Z\ncategories:\n  - musica\n  - \" \"\nwpId: 1001\n---\n\n"+body)
	writeFile(t, filepath.Join(dist, "blog", "sigur-ros", "index.html"), astroPage(
		`<div class="date"><time datetime="2005-11-25T10:26:00.000Z">Nov 25, 2005</time></div><h1></h1><div class="categories"><a href="/category/musica/" class="category-tag">musica</a></div><hr>`, body))
	// Astro showed this one a day later than its pubDate gives in Mexico City: the check must catch it.
	writeFile(t, filepath.Join(content, "wrong-date.md"), "---\ntitle: \"Hola\"\npubDate: 2010-01-02T12:00:00.000Z\n---\nHola.\n")
	writeFile(t, filepath.Join(dist, "blog", "wrong-date", "index.html"), astroPage(`<div class="date"><time>Jan 3, 2010</time></div><h1>Hola</h1><hr>`, "<p>Hola.</p>"))

	rep, err := run(options{content: content, dist: dist, db: db})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 1 || rep.Failed != 1 || rep.Posts[0].Error != "" || rep.Posts[0].Style != "br" || rep.Posts[0].Year != 2005 || rep.Posts[0].Blocks != 2 ||
		!strings.Contains(rep.Posts[1].Error, "header") {
		t.Fatalf("%+v", rep)
	}

	th, err := theme.Load(site.FS)
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(db, th.Loc)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	p, err := st.PostBySlug("sigur-ros")
	if err != nil {
		t.Fatal(err)
	}
	if p.Draft || p.Field("wpId") != "1001" || len(p.Terms("categories")) != 1 || p.Terms("categories")[0].Slug != "musica" {
		t.Fatalf("%+v", p)
	}
	if p, err := st.PostBySlug("wrong-date"); err == nil && p != nil {
		t.Fatal("a post that failed the check was kept")
	}
}

// A file name with percent-encoding is served without its "%" signs, as Astro built it.
func TestRunPercentSlug(t *testing.T) {
	dir := t.TempDir()
	content, dist, db := filepath.Join(dir, "content"), filepath.Join(dir, "dist"), filepath.Join(dir, "blog.db")
	writeFile(t, filepath.Join(content, "rana%e2%99%aa.md"), "---\ntitle: \"Rana\"\npubDate: 2010-01-02T12:00:00.000Z\n---\nCroac.\n")
	writeFile(t, filepath.Join(dist, "blog", "ranae299aa", "index.html"), astroPage(`<div class="date"><time>Jan 2, 2010</time></div><h1>Rana</h1><hr>`, "<p>Croac.</p>"))
	rep, err := run(options{content: content, dist: dist, db: db})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Imported != 1 || rep.Posts[0].Slug != "ranae299aa" {
		t.Fatalf("%+v", rep)
	}
	th, err := theme.Load(site.FS)
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(db, th.Loc)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, err := st.PostBySlug("ranae299aa"); err != nil {
		t.Fatal(err)
	}
	st.Close()

	// -only with a slug no post has is an error, not an empty success.
	if _, err := run(options{content: content, dist: dist, db: db, only: "rana%e2%99%aa"}); err == nil || !strings.Contains(err.Error(), "no post with slug") {
		t.Fatalf("got %v", err)
	}
}

func TestStyle(t *testing.T) {
	for body, want := range map[string]string{
		"<p>uno</p>\n<p>dos</p>": "p",
		"<p class=x>uno</p>":     "p",
		"uno<br>\ndos":           "br",
		"<object><param name=x></object>\nfoo<br>\nbar": "br",
		"<object><param name=x></object>\nfoo":          "plain",
		"plain text":                                    "plain",
	} {
		if got := style(body); got != want {
			t.Errorf("style(%q) = %q, want %q", body, got, want)
		}
	}
}

func TestSpread(t *testing.T) {
	rs := make([]Result, 10)
	for i := range rs {
		rs[i].Slug = string(rune('a' + i))
	}
	var got []string
	for _, r := range spread(rs, 3) {
		got = append(got, r.Slug)
	}
	if strings.Join(got, "") != "bfi" { // indexes 1, 5, 8
		t.Fatalf("%v", got)
	}
}
