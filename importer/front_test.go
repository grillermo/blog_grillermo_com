package importer

import (
	"testing"
	"time"
)

func TestReadFront(t *testing.T) {
	f, body, err := ReadFront([]byte("---\ntitle: \"Meditación\"\npubDate: 2020-07-16T01:45:11.000Z\nupdatedDate: \"2020-12-24T02:46:38.000Z\"\nheroImage: \"/uploads/2020/07/a.jpg\"\ncategories:\n  - musica\n  - vida-privada\nwpId: 2001\n---\n\nHola.<br>\n"))
	if err != nil {
		t.Fatal(err)
	}
	if f.Title != "Meditación" || f.HeroImage != "/uploads/2020/07/a.jpg" || len(f.Categories) != 2 || f.WpID == nil || *f.WpID != 2001 || body != "\nHola.<br>\n" {
		t.Fatalf("%+v %q", f, body)
	}
	if !f.Published().Equal(time.Date(2020, 7, 16, 1, 45, 11, 0, time.UTC)) || !f.Updated().Equal(time.Date(2020, 12, 24, 2, 46, 38, 0, time.UTC)) {
		t.Fatalf("dates %v %v", f.Published(), f.Updated())
	}
	f, _, err = ReadFront([]byte("---\ntitle: \"\"\npubDate: \"2005-11-25T10:26:00.000Z\"\ncategories: []\n---\nx"))
	if err != nil || f.Title != "" || f.WpID != nil || len(f.Categories) != 0 || !f.Updated().IsZero() {
		t.Fatalf("%+v %v", f, err)
	}
	for _, bad := range []string{"no frontmatter", "---\ntitle: x\n", "---\ntitle: x\n---\n", "---\npubDate: yesterday\n---\n", "---\npubDate: 2020-01-01T00:00:00Z\nupdatedDate: soon\n---\n"} {
		if _, _, err := ReadFront([]byte(bad)); err == nil {
			t.Errorf("%q read", bad)
		}
	}
}
