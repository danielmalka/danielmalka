// Package svg renders the profile cards from text/template with embedded fonts.
package svg

import (
	"bytes"
	"embed"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"strings"
	"text/template"
	"unicode/utf8"

	"github.com/danielmalka/danielmalka/gen/theme"
)

//go:embed templates/*.tmpl fonts/*.woff2
var assets embed.FS

// Font keys used by templates as CSS classes: t=title, b=body, m=mono.
var fontFiles = []struct {
	key, family, file string
	weight            int
}{
	{"t", "Outfit", "fonts/outfit-600.woff2", 600},
	{"b", "Plus Jakarta Sans", "fonts/jakarta-400.woff2", 400},
	{"m", "JetBrains Mono", "fonts/jbmono-500.woff2", 500},
}

// fontCSS embeds only the requested fonts (GitHub cannot load external fonts).
func fontCSS(keys string) string {
	var b strings.Builder
	for _, f := range fontFiles {
		if !strings.Contains(keys, f.key) {
			continue
		}
		raw, err := assets.ReadFile(f.file)
		if err != nil {
			panic(err) // embedded at build time
		}
		fmt.Fprintf(&b, "@font-face{font-family:'%s';font-weight:%d;src:url(data:font/woff2;base64,%s) format('woff2')}",
			f.family, f.weight, base64.StdEncoding.EncodeToString(raw))
	}
	return b.String()
}

// Base is embedded by every view and drives the shared <svg> header.
type Base struct {
	W, H    int
	Alt     string
	FontCSS string
	C       theme.Palette
}

func newBase(w, h int, alt, fonts string) Base {
	return Base{W: w, H: h, Alt: alt, FontCSS: fontCSS(fonts), C: theme.P}
}

// Line is one wrapped text line with its baseline.
type Line struct {
	X, Y int
	Text string
}

// wrap breaks s into lines of at most n runes on spaces.
func wrap(s string, n int) []string {
	var out []string
	cur := ""
	for _, w := range strings.Fields(s) {
		if cur != "" && utf8.RuneCountInString(cur)+1+utf8.RuneCountInString(w) > n {
			out = append(out, cur)
			cur = w
			continue
		}
		if cur != "" {
			cur += " "
		}
		cur += w
	}
	if cur != "" {
		out = append(out, cur)
	}
	return out
}

func lines(s string, n, x, y0, step int) []Line {
	var out []Line
	for i, t := range wrap(s, n) {
		out = append(out, Line{x, y0 + i*step, t})
	}
	return out
}

// IsPlaceholder reports whether text is an unanswered TODO(malka) marker.
func IsPlaceholder(s string) bool { return strings.HasPrefix(s, "TODO(malka)") }

var tmpl = template.Must(template.New("").Funcs(template.FuncMap{
	"esc": func(s string) string {
		var b bytes.Buffer
		_ = xml.EscapeText(&b, []byte(s))
		return b.String()
	},
	"add":  func(a, b int) int { return a + b },
	"sub":  func(a, b int) int { return a - b },
	"mul":  func(a, b int) int { return a * b },
	"todo": IsPlaceholder,
}).ParseFS(assets, "templates/*.tmpl"))

func render(name string, data any) ([]byte, error) {
	var b bytes.Buffer
	if err := tmpl.ExecuteTemplate(&b, name, data); err != nil {
		return nil, fmt.Errorf("svg %s: %w", name, err)
	}
	return b.Bytes(), nil
}

// chipWidth estimates a chip width at size px; pct is the average glyph width in % of size.
func chipWidth(s string, size, pct int) int {
	return utf8.RuneCountInString(s)*size*pct/100 + 34
}
