package importer

import (
	"bytes"
	"errors"
	"fmt"
	"time"

	"go.yaml.in/yaml/v3"
)

// Front is a post's frontmatter. Dates stay strings, as written
// ("2020-07-16T01:45:11.000Z"), quoted or not.
type Front struct {
	Title       string   `yaml:"title"`
	Description string   `yaml:"description"`
	PubDate     string   `yaml:"pubDate"`
	UpdatedDate string   `yaml:"updatedDate"`
	HeroImage   string   `yaml:"heroImage"`
	Categories  []string `yaml:"categories"`
	WpID        *int     `yaml:"wpId"`
}

// Published is pubDate as a time.
func (f Front) Published() time.Time {
	t, _ := time.Parse(time.RFC3339, f.PubDate)
	return t
}

// Updated is updatedDate as a time, the zero time when there is none.
func (f Front) Updated() time.Time {
	t, _ := time.Parse(time.RFC3339, f.UpdatedDate)
	return t
}

// ReadFront splits a Markdown post into its frontmatter and the rest. pubDate
// is required; both dates must be RFC 3339.
func ReadFront(md []byte) (Front, string, error) {
	var f Front
	rest, ok := bytes.CutPrefix(md, []byte("---\n"))
	if !ok {
		return f, "", errors.New("no frontmatter")
	}
	head, body, ok := bytes.Cut(rest, []byte("\n---\n"))
	if !ok {
		return f, "", errors.New("the frontmatter is not closed")
	}
	if err := yaml.Unmarshal(head, &f); err != nil {
		return f, "", err
	}
	if _, err := time.Parse(time.RFC3339, f.PubDate); err != nil {
		return f, "", fmt.Errorf("pubDate %q: %w", f.PubDate, err)
	}
	if f.UpdatedDate != "" {
		if _, err := time.Parse(time.RFC3339, f.UpdatedDate); err != nil {
			return f, "", fmt.Errorf("updatedDate %q: %w", f.UpdatedDate, err)
		}
	}
	return f, string(body), nil
}
