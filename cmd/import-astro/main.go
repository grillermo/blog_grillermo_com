// Command import-astro moves blog.grillermo.com's posts from the Astro site
// into blogllermo's database. Frontmatter comes from the Markdown files, bodies
// from the built pages (what visitors saw), split into blocks. Each post is
// then rendered by the theme and compared with its Astro page; a post that
// differs is not kept, and the report says why.
//
//	go run ./cmd/import-astro -dist /tmp/bg-dist -db data/blog.db
//	go run ./cmd/import-astro -sample 6     after an import: posts for the review
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"bloggrillermo/importer"
	site "bloggrillermo/theme"

	"github.com/grillermo/blogllermo/blocks"
	"github.com/grillermo/blogllermo/store"
	"github.com/grillermo/blogllermo/theme"
	"github.com/grillermo/blogllermo/web"
)

// Result is one post's line in the report.
type Result struct {
	Slug      string `json:"slug"`
	Published string `json:"published"`
	Year      int    `json:"year"`
	Style     string `json:"style"` // how the Markdown body breaks lines: p, br or plain
	Blocks    int    `json:"blocks"`
	Error     string `json:"error,omitempty"`
}

type Report struct {
	Imported int      `json:"imported"`
	Failed   int      `json:"failed"`
	Posts    []Result `json:"posts"`
}

type options struct{ content, dist, db, only string }

func main() {
	log.SetFlags(0)
	var o options
	flag.StringVar(&o.content, "content", "astro/src/content/blog", "the Markdown posts")
	flag.StringVar(&o.dist, "dist", "", "the built Astro site, with blog/<slug>/index.html (required)")
	flag.StringVar(&o.db, "db", "data/blog.db", "the database to import into, created if missing")
	flag.StringVar(&o.only, "only", "", "import only this slug, as the live URL serves it (no %)")
	report := flag.String("report", "import-report.json", "where the report goes")
	sample := flag.Int("sample", 0, "print N imported posts per body style, spread over the years, from -report; imports nothing")
	flag.Parse()
	if *sample > 0 {
		if err := printSample(*report, *sample); err != nil {
			log.Fatal(err)
		}
		return
	}
	if o.dist == "" {
		log.Fatal("-dist is required: the built Astro site")
	}
	rep, err := run(o)
	if err != nil {
		log.Fatal(err)
	}
	out, _ := json.MarshalIndent(rep, "", "  ")
	if err := os.WriteFile(*report, append(out, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("imported %d, failed %d; report in %s\n", rep.Imported, rep.Failed, *report)
	if rep.Failed > 0 {
		os.Exit(1)
	}
}

// run imports every post (or o.only) and checks each against its Astro page.
func run(o options) (*Report, error) {
	th, err := theme.Load(site.FS)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(o.db), 0o755); err != nil {
		return nil, err
	}
	st, err := store.Open(o.db, th.Loc)
	if err != nil {
		return nil, err
	}
	defer st.Close()
	auth, err := web.NewAuth("import@localhost", "unused", "")
	if err != nil {
		return nil, err
	}
	h := web.New(web.Options{Store: st, Auth: auth, Theme: func() (*theme.Theme, error) { return th, nil }, UploadsDir: os.TempDir()}).Handler()

	files, err := filepath.Glob(filepath.Join(o.content, "*.md"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no posts in %s", o.content)
	}
	rep := &Report{}
	for _, file := range files {
		slug := slugOf(file)
		if o.only != "" && slug != o.only {
			continue
		}
		r, err := importPost(st, h, file, o.dist, slug)
		if err != nil {
			r.Error = err.Error()
			rep.Failed++
			log.Printf("FAIL %s: %v", slug, err)
			if _, err := st.DB().Exec("DELETE FROM posts WHERE slug = ?", slug); err != nil {
				return nil, err
			}
		} else {
			rep.Imported++
		}
		rep.Posts = append(rep.Posts, r)
	}
	if o.only != "" && len(rep.Posts) == 0 {
		return nil, fmt.Errorf("no post with slug %q in %s", o.only, o.content)
	}
	return rep, nil
}

func importPost(st *store.Store, h http.Handler, file, dist, slug string) (Result, error) {
	r := Result{Slug: slug}
	md, err := os.ReadFile(file)
	if err != nil {
		return r, err
	}
	f, body, err := importer.ReadFront(md)
	if err != nil {
		return r, fmt.Errorf("frontmatter: %w", err)
	}
	published := f.Published()
	r.Published, r.Year, r.Style = f.PubDate, published.Year(), style(body)

	built, err := os.ReadFile(filepath.Join(dist, "blog", slug, "index.html"))
	if err != nil {
		return r, err
	}
	astro, err := importer.ReadPage(built)
	if err != nil {
		return r, fmt.Errorf("the Astro page: %w", err)
	}
	htmls, err := importer.Split(astro.Body)
	if err != nil {
		return r, err
	}
	r.Blocks = len(htmls)
	for i, b := range htmls {
		if parts, err := blocks.Split(b); err != nil || len(parts) != 1 {
			return r, fmt.Errorf("block %d is not one element (%v): %.100q", i, err, b)
		}
	}

	p := &store.Post{Slug: slug, PublishedAt: published, UpdatedAt: published,
		Fields: map[string]string{"title": f.Title}, TermsBy: map[string][]store.Term{}}
	if f.UpdatedDate != "" {
		p.UpdatedAt = f.Updated()
		p.Fields["updated"] = f.UpdatedDate
	}
	if f.Description != "" {
		p.Fields["description"] = f.Description
	}
	if f.HeroImage != "" {
		p.Fields["heroImage"] = f.HeroImage
	}
	if f.WpID != nil {
		p.Fields["wpId"] = strconv.Itoa(*f.WpID)
	}
	for _, c := range f.Categories {
		if c = strings.TrimSpace(c); c != "" {
			p.TermsBy["categories"] = append(p.TermsBy["categories"], store.Term{Name: c, Slug: c})
		}
	}
	if _, err := st.SavePost(p, htmls); err != nil {
		return r, err
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/blog/"+slug+"/", nil))
	if rec.Code != http.StatusOK {
		return r, fmt.Errorf("GET /blog/%s/: %d", slug, rec.Code)
	}
	ours, err := importer.ReadPage(rec.Body.Bytes())
	if err != nil {
		return r, fmt.Errorf("our page: %w", err)
	}
	if a, o := importer.Text(astro.Header), importer.Text(ours.Header); a != o {
		return r, fmt.Errorf("header %q, Astro showed %q", o, a)
	}
	if err := importer.Compare(importer.ShapeOf(astro.Body), importer.ShapeOf(ours.Body)); err != nil {
		return r, err
	}
	return r, nil
}

// slugOf is a post's slug as Astro built it: the file name without ".md" and
// without "%" (a file named celos-celos-cantaba-la-rana%e2%99%aa.md is served at
// /blog/celos-celos-cantaba-la-ranae299aa/; the encoded URL is a 404).
func slugOf(file string) string {
	return strings.ReplaceAll(strings.TrimSuffix(filepath.Base(file), ".md"), "%", "")
}

// pTag is an opening <p> tag, with or without attributes (not <param>, <pre>…).
var pTag = regexp.MustCompile(`(?i)<p[\s>]`)

// style is how a Markdown body breaks its lines: with <p>, with <br>, or plain text.
func style(body string) string {
	switch {
	case pTag.MatchString(body):
		return "p"
	case strings.Contains(body, "<br"):
		return "br"
	}
	return "plain"
}

// printSample prints n imported posts per style, oldest to newest, spread evenly.
func printSample(report string, n int) error {
	data, err := os.ReadFile(report)
	if err != nil {
		return err
	}
	var rep Report
	if err := json.Unmarshal(data, &rep); err != nil {
		return err
	}
	by := map[string][]Result{}
	for _, r := range rep.Posts {
		if r.Error == "" {
			by[r.Style] = append(by[r.Style], r)
		}
	}
	for _, s := range []string{"br", "p", "plain"} {
		rs := by[s]
		sort.SliceStable(rs, func(i, j int) bool { return rs[i].Published < rs[j].Published })
		for _, r := range spread(rs, n) {
			fmt.Printf("%s\t%d\t%s\n", s, r.Year, r.Slug)
		}
	}
	return nil
}

// spread picks n of rs, evenly spaced: the middle of each of n equal stretches.
func spread(rs []Result, n int) []Result {
	if len(rs) <= n {
		return rs
	}
	out := make([]Result, n)
	for i := range n {
		out[i] = rs[(2*i+1)*len(rs)/(2*n)]
	}
	return out
}
