package svg

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/danielmalka/danielmalka/gen/github"
)

var update = flag.Bool("update", false, "rewrite golden files")

func fixtureWeeks() [][]github.Day {
	levels := []string{"NONE", "FIRST_QUARTILE", "SECOND_QUARTILE", "THIRD_QUARTILE", "FOURTH_QUARTILE"}
	start := time.Date(2025, 12, 21, 0, 0, 0, 0, time.UTC) // a Sunday
	var weeks [][]github.Day
	for w := 0; w < 53; w++ {
		var wk []github.Day
		for wd := 0; wd < 7; wd++ {
			dt := start.AddDate(0, 0, w*7+wd)
			wk = append(wk, github.Day{Date: dt.Format("2006-01-02"), Level: levels[(w*7+wd*3+w)%5], Count: ((w*7 + wd*3 + w) % 5) * ((w*7 + wd*3 + w) % 5), Weekday: wd})
		}
		weeks = append(weeks, wk)
	}
	return weeks
}

var (
	fixtureStats = github.Stats{Repos: 12, Stars: 1234, Followers: 56, Contribs: 2345, PRs: 78, Issues: 9}
	fixtureLangs = []github.Lang{{Name: "Go", Bytes: 620000}, {Name: "PHP", Bytes: 240000}, {Name: "Python", Bytes: 80000}, {Name: "Shell", Bytes: 40000}, {Name: "SQL", Bytes: 20000}}
)

func fixtureCards(t *testing.T) map[string]func() ([]byte, error) {
	t.Helper()
	raw, err := os.ReadFile("testdata/content.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var c Content
	if err := yaml.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	return map[string]func() ([]byte, error){
		"header":           func() ([]byte, error) { return Header(c) },
		"devharness":       func() ([]byte, error) { return DevHarness(c, "v1.6.0", "2026-12-10") },
		"agendador":        func() ([]byte, error) { return Agendador(c, "", "Go") },
		"agendador-nolang": func() ([]byte, error) { return Agendador(c, "", "") },
		"heatmap":          func() ([]byte, error) { return Heatmap(fixtureWeeks(), 1234) },
		"heatmap-3d":       func() ([]byte, error) { return Heatmap3D(fixtureWeeks(), 1234) },
		"stats":            func() ([]byte, error) { return Stats(fixtureStats) },
		"langs":            func() ([]byte, error) { return Langs(fixtureLangs) },
		"title-sobre":      func() ([]byte, error) { return Title(Sections[0]) },
		"title-contato":    func() ([]byte, error) { return Title(Sections[7]) },
		"btn-site":         func() ([]byte, error) { return Buttons[1].Render() },
		"btn-curriculo":    func() ([]byte, error) { return Buttons[3].Render() },
	}
}

var (
	fontFace = regexp.MustCompile(`@font-face\{font-family:'([^']+)'`)
	fontSize = regexp.MustCompile(`font-size="(\d+)"`)
)

// Every embedded family must be used by some text, and every used family embedded.
func TestFontsMatchUsage(t *testing.T) {
	families := map[string]string{"t": "Outfit", "b": "Plus Jakarta Sans", "m": "JetBrains Mono"}
	for name, fn := range fixtureCards(t) {
		got, err := fn()
		if err != nil {
			t.Fatal(err)
		}
		embedded := map[string]bool{}
		for _, m := range fontFace.FindAllSubmatch(got, -1) {
			embedded[string(m[1])] = true
		}
		for key, fam := range families {
			used := bytes.Contains(got, []byte(`class="`+key+`"`))
			if used != embedded[fam] {
				t.Errorf("%s: %s used=%v embedded=%v", name, fam, used, embedded[fam])
			}
		}
	}
}

// Text below 20px at the 1200px viewBox is unreadable on a phone.
func TestMinFontSize(t *testing.T) {
	for name, fn := range fixtureCards(t) {
		got, err := fn()
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range fontSize.FindAllSubmatch(got, -1) {
			if n, _ := strconv.Atoi(string(m[1])); n < 20 {
				t.Errorf("%s: font-size %d < 20", name, n)
			}
		}
		if !strings.HasPrefix(name, "btn-") && !strings.Contains(string(got), `viewBox="0 0 1200 `) { // buttons are natural-size
			t.Errorf("%s: viewBox is not 1200 wide", name)
		}
	}
}

func TestGolden(t *testing.T) {
	cards := fixtureCards(t)
	for name, fn := range cards {
		t.Run(name, func(t *testing.T) {
			got, err := fn()
			if err != nil {
				t.Fatal(err)
			}
			again, _ := fn()
			if !bytes.Equal(got, again) {
				t.Fatal("two renders differ")
			}
			path := filepath.Join("testdata", name+".svg")
			if *update {
				if err := os.WriteFile(path, got, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("%v (run with -update)", err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("%s differs from golden (run with -update to accept)", name)
			}
		})
	}
}

func TestEscapeAndPlaceholder(t *testing.T) {
	var c Content
	c.Header.Title = `Tom & "Jerry" <b>`
	b, err := Header(c)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(b, []byte("<b>")) || !bytes.Contains(b, []byte("&amp;")) {
		t.Error("text is not XML-escaped")
	}
	if !IsPlaceholder("TODO(malka): x") || IsPlaceholder("done") {
		t.Error("IsPlaceholder")
	}
}

func TestAllSectionsAndButtons(t *testing.T) {
	for i, sec := range Sections {
		b, err := Title(sec)
		if err != nil || !bytes.Contains(b, []byte(`aria-label="`+sec.Num+" / "+sec.Name+`"`)) || sec.Num != fmt.Sprintf("%02d", i+1) {
			t.Errorf("section %v: err=%v", sec, err)
		}
		if bytes.Contains(b, []byte(`class="b"`)) || bytes.Contains(b, []byte(`class="m"`)) {
			t.Errorf("%s uses a font other than Outfit", sec.Slug)
		}
	}
	for _, bt := range Buttons {
		if _, err := bt.Render(); err != nil {
			t.Error(err)
		}
	}
}

func TestStatsFormatAndLangsEdge(t *testing.T) {
	if ptInt(1234567) != "1.234.567" || ptInt(12) != "12" || ptInt(0) != "0" || ptInt(1000) != "1.000" {
		t.Error("ptInt")
	}
	if _, err := Langs(nil); err == nil {
		t.Error("empty langs must fail so the previous SVG is kept")
	}
	b, err := Heatmap3D(nil, 0) // no data renders an empty chart, not a panic
	if err != nil || !bytes.Contains(b, []byte("</svg>")) {
		t.Errorf("empty 3d: %v", err)
	}
}
