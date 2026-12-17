package svg

import "github.com/danielmalka/danielmalka/gen/theme"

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
	}{newBase(width, 300, c.Header.Title+". "+c.Header.Tagline, "tb"), c.Header.Title, c.Header.Tagline, stars, links})
}

// About renders the short "Sobre" card.
func About(c Content) ([]byte, error) {
	ls := lines(c.About, 100, 48, 62, 32)
	return render("about", struct {
		Base
		Lines []Line
	}{newBase(width, 62+(len(ls)-1)*32+44, c.About, "b"), ls})
}

// DevHarness renders the featured project card.
func DevHarness(c Content, releaseTag, releaseDate string) ([]byte, error) {
	ls := lines(c.DevHarness.Problem, 112, 48, 112, 28)
	release := ""
	if releaseTag != "" {
		release = releaseTag + " · " + releaseDate
	}
	codeY := 112 + (len(ls)-1)*28 + 30
	cw := chipWidth(release, 15, 62)
	alt := "dev-harness. " + c.DevHarness.Problem + " Uso: " + c.DevHarness.Usage
	if release != "" {
		alt += " Último release: " + release
	}
	return render("devharness", struct {
		Base
		Release, Usage string
		ChipX, ChipW   int
		Lines          []Line
		CodeY          int
	}{newBase(width, codeY+44+36, alt, "tbm"), release, c.DevHarness.Usage, width - 48 - cw, cw, ls, codeY})
}

// Agendador renders the smaller project card. GitHub's description wins;
// the content.yaml text is the fallback and may be a TODO placeholder.
func Agendador(c Content, ghDesc, lang string) ([]byte, error) {
	desc := ghDesc
	if desc == "" {
		desc = c.Agendador.Description
	}
	cw := chipWidth(lang, 14, 62)
	return render("agendador", struct {
		Base
		Lang         string
		Placeholder  bool
		ChipX, ChipW int
		Lines        []Line
	}{newBase(width, 140, "agendador-go. "+desc, "tbm"), lang, IsPlaceholder(desc), width - 48 - cw, cw, lines(desc, 110, 48, 104, 24)})
}

// Stack renders the chip row.
func Stack(c Content) ([]byte, error) {
	type chip struct {
		X, W int
		Text string
	}
	var chips []chip
	x, alt := 1, "Stack:"
	for i, s := range c.Stack {
		w := chipWidth(s, 18, 55)
		chips = append(chips, chip{x, w, s})
		x += w + 12
		if i > 0 {
			alt += ","
		}
		alt += " " + s
	}
	return render("stack", struct {
		Base
		Chips []chip
	}{newBase(x-12+1, 88, alt, "b"), chips})
}

type tile struct {
	X, W  int
	Title string
	Lines []Line
	Todo  bool
}

type tiles struct {
	Base
	Tiles                             []tile
	Fill, Stroke, StrokeOp, TitleFill string
	BodyFill                          string
	TitleY, TitleSize, BodySize       int
}

func threeTiles(h int, alt string, items [][2]string, titleY, bodyY int) tiles {
	p := theme.P
	t := tiles{Base: newBase(width, h, alt, "tb"), Fill: p.VoidElevated, Stroke: p.BorderHex, StrokeOp: p.BorderAlpha,
		TitleFill: p.Text, BodyFill: p.Muted, TitleY: titleY, TitleSize: 22, BodySize: 15}
	w := (width - 2*24) / 3
	for i, it := range items {
		x := i * (w + 24)
		t.Tiles = append(t.Tiles, tile{x, w, it[0], lines(it[1], 38, x+24, bodyY, 22), IsPlaceholder(it[0]) || IsPlaceholder(it[1])})
	}
	return t
}

// Contact renders three intent tiles.
func Contact(c Content) ([]byte, error) {
	var items [][2]string
	alt := "Fale comigo:"
	for _, x := range c.Contact {
		items = append(items, [2]string{x.Title, x.Hint})
		alt += " " + x.Title + " (" + x.Hint + ")."
	}
	t := threeTiles(130, alt, items, 52, 84)
	t.TitleFill = theme.P.Accent
	return render("tiles", t)
}

// Decide renders the three "Como decido" cards.
func Decide(c Content) ([]byte, error) {
	var items [][2]string
	alt := "Como decido:"
	for _, x := range c.Decide {
		items = append(items, [2]string{x.Title, x.Line})
		alt += " " + x.Title + ". " + x.Line
	}
	return render("tiles", threeTiles(170, alt, items, 56, 90))
}

// Leadership renders the gold band with three lines.
func Leadership(c Content) ([]byte, error) {
	p := theme.P
	t := threeTiles(170, "Liderança:", nil, 0, 0)
	t.Fill, t.Stroke, t.StrokeOp, t.BodyFill, t.TitleFill = p.VoidElevated, p.Gold, ".45", p.Text, p.Gold
	w := (width - 2*24) / 3
	for i, s := range c.Leadership {
		x := i * (w + 24)
		t.Tiles = append(t.Tiles, tile{x, w, "", lines(s, 38, x+24, 52, 26), IsPlaceholder(s)})
		t.Alt += " " + s
	}
	t.BodySize = 17
	return render("tiles", t)
}
