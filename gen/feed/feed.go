// Package feed reads the blog RSS and rewrites the marked README block.
package feed

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	StartMarker = "<!-- POSTS:START -->"
	EndMarker   = "<!-- POSTS:END -->"
)

// Post is one feed item; Desc is the plain-text summary (may be empty).
type Post struct{ Title, Link, Desc string }

type rss struct {
	Items []struct {
		Title string `xml:"title"`
		Link  string `xml:"link"`
		Desc  string `xml:"description"`
	} `xml:"channel>item"`
}

// Parse returns up to n posts in feed order.
func Parse(r io.Reader, n int) ([]Post, error) {
	var doc rss
	if err := xml.NewDecoder(r).Decode(&doc); err != nil {
		return nil, fmt.Errorf("feed: %w", err)
	}
	var out []Post
	for _, it := range doc.Items {
		title, link := strings.TrimSpace(it.Title), strings.TrimSpace(it.Link)
		if title == "" || link == "" {
			continue
		}
		out = append(out, Post{title, link, summarize(it.Desc, maxDesc)})
		if len(out) == n {
			break
		}
	}
	if len(out) == 0 {
		return nil, errors.New("feed: no items")
	}
	return out, nil
}

// Fetch downloads and parses the feed at url.
func Fetch(ctx context.Context, url string, n int) ([]Post, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := (&http.Client{Timeout: 30 * time.Second}).Do(req)
	if err != nil {
		return nil, fmt.Errorf("feed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("feed: HTTP %d", resp.StatusCode)
	}
	return Parse(io.LimitReader(resp.Body, 4<<20), n)
}

// ReplaceBlock rewrites what sits between the markers with a Markdown list.
func ReplaceBlock(readme string, posts []Post) (string, error) {
	s := strings.Index(readme, StartMarker)
	e := strings.Index(readme, EndMarker)
	if s < 0 || e < s {
		return "", errors.New("feed: POSTS markers not found in README")
	}
	var b strings.Builder
	b.WriteString(readme[:s+len(StartMarker)])
	b.WriteString("\n")
	for _, p := range posts {
		title := strings.NewReplacer("[", `\[`, "]", `\]`).Replace(p.Title)
		fmt.Fprintf(&b, "- [%s](%s)", title, p.Link)
		if p.Desc != "" {
			fmt.Fprintf(&b, ": %s", escapeMD(p.Desc))
		}
		b.WriteString("\n")
	}
	b.WriteString(readme[e:])
	return b.String(), nil
}

const maxDesc = 160

var tagRE = regexp.MustCompile(`<[^>]*>`)

// summarize strips tags and entities, collapses spaces and cuts at a word boundary with "…".
func summarize(s string, limit int) string {
	s = strings.Join(strings.Fields(html.UnescapeString(tagRE.ReplaceAllString(s, ""))), " ")
	r := []rune(s)
	if len(r) <= limit {
		return s
	}
	cut := string(r[:limit])
	if r[limit] != ' ' {
		if i := strings.LastIndex(cut, " "); i > 0 {
			cut = cut[:i]
		}
	}
	return strings.TrimRight(cut, " ,;:.-") + "…"
}

// escapeMD escapes Markdown and HTML specials so feed text stays inert.
func escapeMD(s string) string {
	return strings.NewReplacer(`\`, `\\`, "`", "\\`", "*", `\*`, "_", `\_`, "[", `\[`, "]", `\]`,
		"<", "&lt;", ">", "&gt;", "&", "&amp;", "|", `\|`).Replace(s)
}
