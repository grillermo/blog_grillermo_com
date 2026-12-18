package main

import (
	"bytes"
	"flag"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	site "bloggrillermo/theme"

	"github.com/grillermo/blogllermo/store"
	"github.com/grillermo/blogllermo/theme"
	"github.com/grillermo/blogllermo/web"
)

var update = flag.Bool("update", false, "rewrite testdata/golden from what the pages are now")

type fixture struct {
	post   *store.Post
	blocks []string
}

// fixtures are three posts shaped like the imported ones: an untitled
// WordPress one with <br>s, one with every field, and the newest.
func fixtures() []fixture {
	at := func(s string) time.Time {
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			panic(err)
		}
		return t
	}
	musica := store.Term{Name: "musica", Slug: "musica"}
	return []fixture{
		{&store.Post{Slug: "sigur-ros", PublishedAt: at("2005-11-25T10:26:00Z"), UpdatedAt: at("2005-11-25T10:26:00Z"),
			Fields: map[string]string{"title": "", "wpId": "1001"}},
			[]string{"<p>Sigur Ros es lo de hoy.<br/>La voz me recuerda a los Flaming Lips.</p>", "<p>Me hace lagrimear tantito.</p>"}},
		{&store.Post{Slug: "hero", PublishedAt: at("2020-07-16T01:45:11Z"), UpdatedAt: at("2020-12-24T02:46:38Z"),
			Fields:  map[string]string{"title": "Meditación trascendental 101", "heroImage": "/uploads/2020/07/hero.jpg", "updated": "2020-12-24T02:46:38Z", "wpId": "2001"},
			TermsBy: map[string][]store.Term{"categories": {musica, {Name: "vida-privada", Slug: "vida-privada"}}}},
			[]string{"<p>Respira.</p>", `<div style="color:#cc0000;">Rojo</div>`}},
		{&store.Post{Slug: "lanza-que-tiembla", PublishedAt: at("2026-05-27T05:37:00Z"), UpdatedAt: at("2026-05-27T05:37:00Z"),
			Fields: map[string]string{"title": "lanza que tiembla"}, TermsBy: map[string][]store.Term{"categories": {musica}}},
			[]string{"<p>Tomo el cartón atrapado\nen sábanas amarillas</p>", "<p>El imperio de mis pies<br/>\ncrece en un rio</p>"}},
	}
}

// site serves the theme over a fresh database holding the fixtures.
func testSite(t *testing.T) http.Handler {
	t.Helper()
	th, err := theme.Load(site.FS)
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "blog.db"), th.Loc)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	for _, f := range fixtures() {
		if _, err := st.SavePost(f.post, f.blocks); err != nil {
			t.Fatal(err)
		}
	}
	auth, err := web.NewAuth("golden@example.com", "unused", "")
	if err != nil {
		t.Fatal(err)
	}
	return web.New(web.Options{Store: st, Auth: auth, Theme: func() (*theme.Theme, error) { return th, nil }, UploadsDir: t.TempDir()}).Handler()
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

// The pages a visitor gets must not change unless on purpose. After a
// deliberate change: go test -run TestGolden -update, then read the diff.
func TestGolden(t *testing.T) {
	h := testSite(t)
	for _, pg := range []struct {
		path, file string
		status     int
		ctype      string
	}{
		{"/", "home.html", 200, "text/html"},
		{"/blog/", "archive.html", 200, "text/html"},
		{"/blog/sigur-ros/", "post-untitled.html", 200, "text/html"},
		{"/blog/hero/", "post-hero.html", 200, "text/html"},
		{"/category/musica/", "category.html", 200, "text/html"},
		{"/about", "about.html", 200, "text/html"},
		{"/journal", "journal.html", 200, "text/html"},
		{"/styleguide", "styleguide.html", 200, "text/html"},
		{"/nope", "404.html", 404, "text/html"},
		{"/rss.xml", "rss.xml", 200, "application/rss+xml"},
		{"/sitemap-index.xml", "sitemap-index.xml", 200, "application/xml"},
		{"/sitemap-0.xml", "sitemap-0.xml", 200, "application/xml"},
	} {
		rec := get(h, pg.path)
		if rec.Code != pg.status {
			t.Errorf("%s: %d, want %d", pg.path, rec.Code, pg.status)
			continue
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, pg.ctype) {
			t.Errorf("%s: Content-Type %q, want %s", pg.path, ct, pg.ctype)
		}
		got := rec.Body.Bytes()
		for _, leak := range []string{"data-bl-", `class="bl-`, "/_bl/", "admin.css"} {
			if strings.Contains(string(got), leak) {
				t.Errorf("%s: a visitor's page contains %q", pg.path, leak)
			}
		}
		file := filepath.Join("testdata", "golden", pg.file)
		if *update {
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("%v (run go test -run TestGolden -update once)", err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from %s; if that is on purpose, rerun with -update and review the diff", pg.path, file)
		}
	}
}

// Paths the Astro site answered, with what they answer now (index D4 lists the changes).
func TestRoutes(t *testing.T) {
	h := testSite(t)
	for path, want := range map[string]string{
		"/blog/hero":      "301 /blog/hero/",
		"/hero":           "301 /blog/hero/",
		"/hero/":          "301 /blog/hero/",
		"/blog":           "301 /blog/",
		"/about/":         "301 /about",
		"/journal/":       "301 /journal",
		"/styleguide/":    "301 /styleguide",
		"/posts/hero":     "404 ",
		"/tags/musica":    "404 ",
		"/category/nope/": "404 ",
		"/robots.txt":     "200 ",
		"/favicon.ico":    "200 ",
		"/_astro/ClientRouter.astro_astro_type_script_index_0_lang.BNzrhtr9.js": "200 ",
	} {
		rec := get(h, path)
		if got := strconv.Itoa(rec.Code) + " " + rec.Header().Get("Location"); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
}
