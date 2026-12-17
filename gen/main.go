// Command gen builds the profile SVGs (header, titles, buttons, open source, stats, langs, heatmaps) and the README posts block.
// The README prose is hand-written Markdown, not generated.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/danielmalka/danielmalka/gen/feed"
	"github.com/danielmalka/danielmalka/gen/github"
	"github.com/danielmalka/danielmalka/gen/svg"
)

const login = "danielmalka"

var allCards = []string{"header", "titles", "buttons", "opensource", "stats", "langs", "heatmap", "heatmap-3d", "posts"}

type options struct {
	only, content, out, readme, apiURL, feedURL string
	now                                         time.Time
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	o := options{now: time.Now()}
	fs := flag.NewFlagSet("gen", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&o.only, "only", strings.Join(allCards, ","), "comma-separated cards to build")
	fs.StringVar(&o.content, "content", "../profile/content.yaml", "manual texts")
	fs.StringVar(&o.out, "out", "../profile", "SVG output directory")
	fs.StringVar(&o.readme, "readme", "../README.md", "README with the POSTS block")
	fs.StringVar(&o.apiURL, "api", github.DefaultURL, "GraphQL endpoint")
	fs.StringVar(&o.feedURL, "feed", "https://danlemos.com.br/rss", "RSS feed")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return build(o, stdout, stderr)
}

// build runs the selected cards. A failing card never touches its previous
// output; the exit code is 1 if any card failed.
func build(o options, stdout, stderr io.Writer) int {
	var c svg.Content
	raw, err := os.ReadFile(o.content)
	if err == nil {
		err = yaml.Unmarshal(raw, &c)
	}
	if err != nil {
		fmt.Fprintln(stderr, "content:", err)
		return 1
	}
	known := map[string]bool{}
	for _, n := range allCards {
		known[n] = true
	}
	var cards []string
	for _, n := range strings.Split(o.only, ",") {
		if n = strings.TrimSpace(n); !known[n] {
			fmt.Fprintf(stderr, "unknown card %q\n", n)
			return 2
		}
		cards = append(cards, n)
	}

	var prof *github.Profile // fetched once, on first use
	var profErr error
	profile := func() (*github.Profile, error) {
		if prof == nil && profErr == nil {
			cl := &github.Client{URL: o.apiURL, Token: os.Getenv("GITHUB_TOKEN")}
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			prof, profErr = cl.Fetch(ctx, login, o.now.AddDate(-1, 0, 0), o.now)
		}
		return prof, profErr
	}

	failed := false
	for _, name := range cards {
		files, err := buildCard(name, c, profile, o)
		for f, data := range files {
			if err == nil {
				err = os.WriteFile(f, data, 0o644)
			}
		}
		if err != nil {
			failed = true
			fmt.Fprintf(stderr, "%s: %v (previous output kept)\n", name, err)
			continue
		}
		fmt.Fprintln(stdout, "ok", name)
	}
	if failed {
		return 1
	}
	return 0
}

// buildCard renders everything for a card in memory, so nothing is written on failure.
func buildCard(name string, c svg.Content, profile func() (*github.Profile, error), o options) (map[string][]byte, error) {
	out := func(file string, b []byte, err error) (map[string][]byte, error) {
		if err != nil {
			return nil, err
		}
		return map[string][]byte{filepath.Join(o.out, file): b}, nil
	}
	switch name {
	case "header":
		b, err := svg.Header(c)
		return out("header.svg", b, err)
	case "titles", "buttons":
		files := map[string][]byte{}
		render := func(file string, fn func() ([]byte, error)) error {
			b, err := fn()
			files[filepath.Join(o.out, file)] = b
			return err
		}
		if name == "titles" {
			for _, s := range svg.Sections {
				if err := render(s.File(), func() ([]byte, error) { return svg.Title(s) }); err != nil {
					return nil, err
				}
			}
		} else {
			for _, b := range svg.Buttons {
				if err := render(b.File(), b.Render); err != nil {
					return nil, err
				}
			}
		}
		return files, nil
	case "stats", "langs", "heatmap-3d":
		p, err := profile()
		if err != nil {
			return nil, err
		}
		var b []byte
		switch name {
		case "stats":
			b, err = svg.Stats(p.Stats)
		case "langs":
			b, err = svg.Langs(p.Langs)
		default:
			b, err = svg.Heatmap3D(p.Weeks, p.Total)
		}
		return out(name+".svg", b, err)
	case "heatmap":
		p, err := profile()
		if err != nil {
			return nil, err
		}
		b, err := svg.Heatmap(p.Weeks, p.Total)
		return out("heatmap.svg", b, err)
	case "opensource":
		p, err := profile()
		if err != nil {
			return nil, err
		}
		dh, err := svg.DevHarness(c, p.ReleaseTag, p.ReleaseDate)
		if err != nil {
			return nil, err
		}
		ag, err := svg.Agendador(c, p.AgendadorDes, p.AgendadorLng)
		if err != nil {
			return nil, err
		}
		return map[string][]byte{
			filepath.Join(o.out, "opensource-devharness.svg"): dh,
			filepath.Join(o.out, "opensource-agendador.svg"):  ag,
		}, nil
	case "posts":
		posts, err := feed.Fetch(context.Background(), o.feedURL, 5)
		if err != nil {
			return nil, err
		}
		cur, err := os.ReadFile(o.readme)
		if err != nil {
			return nil, err
		}
		next, err := feed.ReplaceBlock(string(cur), posts)
		return out2(o.readme, []byte(next), err)
	}
	return nil, fmt.Errorf("unknown card %q", name)
}

func out2(file string, b []byte, err error) (map[string][]byte, error) {
	if err != nil {
		return nil, err
	}
	return map[string][]byte{file: b}, nil
}
