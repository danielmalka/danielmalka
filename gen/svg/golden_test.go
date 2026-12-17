package svg

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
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

func TestGolden(t *testing.T) {
	raw, err := os.ReadFile("testdata/content.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var c Content
	if err := yaml.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	cards := map[string]func() ([]byte, error){
		"header":     func() ([]byte, error) { return Header(c) },
		"about":      func() ([]byte, error) { return About(c) },
		"devharness": func() ([]byte, error) { return DevHarness(c, "v1.6.0", "2026-12-10") },
		"agendador":  func() ([]byte, error) { return Agendador(c, "", "Go") },
		"stack":      func() ([]byte, error) { return Stack(c) },
		"contact":    func() ([]byte, error) { return Contact(c) },
		"leadership": func() ([]byte, error) { return Leadership(c) },
		"decide":     func() ([]byte, error) { return Decide(c) },
		"heatmap":    func() ([]byte, error) { return Heatmap(fixtureWeeks(), 1234) },
	}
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
	c.About = `Tom & "Jerry" <b>`
	b, err := About(c)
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
