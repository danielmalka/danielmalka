package svg

import (
	"fmt"
	"strconv"

	"github.com/danielmalka/danielmalka/gen/github"
	"github.com/danielmalka/danielmalka/gen/theme"
)

var months = []string{"jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez"}

// mix blends two #RRGGBB colors; t in [0,1].
func mix(a, b string, t float64) string {
	var ar, ag, ab, br, bg, bb int
	fmt.Sscanf(a, "#%02x%02x%02x", &ar, &ag, &ab)
	fmt.Sscanf(b, "#%02x%02x%02x", &br, &bg, &bb)
	f := func(x, y int) int { return int(float64(x) + (float64(y)-float64(x))*t + .5) }
	return fmt.Sprintf("#%02X%02X%02X", f(ar, br), f(ag, bg), f(ab, bb))
}

// Heatmap renders the year calendar: void-soft, primary, accent.
func Heatmap(weeks [][]github.Day, total int) ([]byte, error) {
	p := theme.P
	levels := map[string]string{
		"NONE": p.VoidSoft, "FIRST_QUARTILE": mix(p.VoidSoft, p.Primary, .55), "SECOND_QUARTILE": p.Primary,
		"THIRD_QUARTILE": mix(p.Primary, p.Accent, .5), "FOURTH_QUARTILE": p.Accent,
	}
	ramp := []string{levels["NONE"], levels["FIRST_QUARTILE"], levels["SECOND_QUARTILE"], levels["THIRD_QUARTILE"], levels["FOURTH_QUARTILE"]}
	const x0, y0, step, cell = 72, 100, 19, 16
	type c struct {
		X, Y int
		Fill string
	}
	type label struct {
		X, Y int
		Text string
	}
	var cells []c
	var ml []label
	lastLabel, lastMonth := -10, -1
	for wi, w := range weeks {
		if len(w) == 0 {
			continue
		}
		if m := mustMonth(w[0].Date); m != lastMonth && wi-lastLabel >= 3 {
			ml = append(ml, label{x0 + wi*step, 88, months[m-1]})
			lastLabel = wi
			lastMonth = m
		}
		for _, d := range w {
			fill, ok := levels[d.Level]
			if !ok {
				fill = levels["NONE"]
			}
			cells = append(cells, c{x0 + wi*step, y0 + d.Weekday*step, fill})
		}
	}
	dl := []label{{x0 - 12, y0 + 1*step + 12, "seg"}, {x0 - 12, y0 + 3*step + 12, "qua"}, {x0 - 12, y0 + 5*step + 12, "sex"}}
	alt := strconv.Itoa(total) + " contribuições no último ano"
	return render("heatmap", struct {
		Base
		Total   int
		Cells   []c
		Months  []label
		Days    []label
		Ramp    []string
		LegendX int
		Cell    int
	}{newBase(width, 290, alt, "bm"), total, cells, ml, dl, ramp, width - 72 - 5*step - 90, cell})
}

func mustMonth(date string) int {
	m, err := strconv.Atoi(date[5:7])
	if err != nil || m < 1 || m > 12 {
		return 1
	}
	return m
}
