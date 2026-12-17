package svg

import (
	"errors"
	"strconv"
	"strings"

	"github.com/danielmalka/danielmalka/gen/github"
	"github.com/danielmalka/danielmalka/gen/theme"
)

// Langs renders the stacked language bar and its legend. Shares are of the
// top languages shown, so the bar is always full.
func Langs(ls []github.Lang) ([]byte, error) {
	var sum int
	for _, l := range ls {
		sum += l.Bytes
	}
	if sum == 0 {
		return nil, errors.New("svg langs: no language data")
	}
	p := theme.P
	colors := []string{p.Primary, p.Accent, p.Gold, p.Ok, p.Muted}
	const bx, bw = 48, 1104
	type seg struct {
		X, W        int
		Fill        string
		LX, LY      int
		Name, Share string
	}
	var segs []seg
	var alt []string
	x := bx
	for i, l := range ls {
		w := bw * l.Bytes / sum
		if i == len(ls)-1 {
			w = bx + bw - x // rounding remainder, keeps the bar full
		}
		pct := float64(l.Bytes) * 1000 / float64(sum)
		share := strings.Replace(strconv.FormatFloat(float64(int(pct+.5))/10, 'f', 1, 64), ".", ",", 1) + "%"
		segs = append(segs, seg{x, w, colors[i%len(colors)], bx + i%3*368, 148 + i/3*44, l.Name, share})
		alt = append(alt, l.Name+" "+share)
		x += w
	}
	h := 148 + (len(ls)-1)/3*44 + 36
	return render("langs", struct {
		Base
		Segs   []seg
		BX, BW int
	}{newBase(width, h, "Linguagens mais usadas: "+strings.Join(alt, ", ")), segs, bx, bw})
}
