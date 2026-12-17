package svg

import (
	"bytes"
	"flag"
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
			wk = append(wk, github.Day{Date: dt.Format("2006-01-02"), Level: levels[(w*7+wd*3+w)%5], Weekday: wd})
		}
		weeks = append(weeks, wk)
	}
	return weeks
}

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
		if !strings.Contains(string(got), `viewBox="0 0 1200 `) {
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
