package svg

import "github.com/danielmalka/danielmalka/gen/github"

const width = 1200

// Header renders the 1200x300 banner.
func Header(c Content) ([]byte, error) {
	type star struct {
		X, Y, R int
		Op      string
	}
	type link struct{ X1, Y1, X2, Y2 int }
	// Deterministic constellation: fixed LCG, no math/rand.
	seed := uint32(7)
	next := func(n int) int {
		seed = seed*1664525 + 1013904223
		return int(seed>>8) % n
	}
	var stars []star
	for i := 0; i < 34; i++ {
		x, y := next(width), next(300)
		if x < 700 && y > 100 && y < 250 { // keep the text area clean
			x += 520
		}
		stars = append(stars, star{x, y, 1 + next(3), []string{".35", ".55", ".8"}[next(3)]})
	}
	var links []link
	for i, a := range stars {
		for _, b := range stars[i+1:] {
			dx, dy := a.X-b.X, a.Y-b.Y
			if dx*dx+dy*dy < 150*150 && len(links) < 40 {
				links = append(links, link{a.X, a.Y, b.X, b.Y})
			}
		}
	}
	return render("header", struct {
		Base
		Title, Tagline string
		Stars          []star
		Links          []link
	}{newBase(width, 300, c.Header.Title+". "+c.Header.Tagline), c.Header.Title, c.Header.Tagline, stars, links})
}

// DevHarness renders the dev-harness card.
func DevHarness(c Content, rel github.Release) ([]byte, error) {
	return project("dev-harness", c.DevHarness, rel)
}

// Palco renders the Palco card.
func Palco(c Content, rel github.Release) ([]byte, error) {
	return project("Palco", c.Palco, rel)
}

// project renders a featured project card.
func project(name string, p Project, rel github.Release) ([]byte, error) {
	ls := lines(p.Problem, 108, 48, 116, 30)
	release := ""
	if rel.Tag != "" {
		release = rel.Tag + " · " + rel.Date
	}
	codeY := 116 + (len(ls)-1)*30 + 30
	cw := chipWidth(release, 20, 62)
	alt := name + ". " + p.Problem + " Uso: " + p.Usage
	if release != "" {
		alt += " Último release: " + release
	}
	return render("project", struct {
		Base
		Name, Release, Usage string
		ChipX, ChipW         int
		Lines                []Line
		CodeY                int
	}{newBase(width, codeY+48+36, alt), name, release, p.Usage, width - 48 - cw, cw, ls, codeY})
}
