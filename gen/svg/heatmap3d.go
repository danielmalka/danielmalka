package svg

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/danielmalka/danielmalka/gen/github"
	"github.com/danielmalka/danielmalka/gen/theme"
)

// Axonometric grid: u steps one week, v steps one weekday; cu/cv are the bar
// footprint (80% of a step, leaving a gap). Integers keep the SVG small.
const (
	ux, uy   = 18, 4
	vx, vy   = -9, 5
	cux, cuy = 14, 3
	cvx, cvy = -7, 4
	maxBar   = 110
)

// ramp3d maps t in [0,1] to void-soft -> primary -> accent.
func ramp3d(t float64) string {
	p := theme.P
	if t < .5 {
		return mix(p.VoidSoft, p.Primary, t*2)
	}
	return mix(p.Primary, p.Accent, (t-.5)*2)
}

// Heatmap3D renders the year as 3D bars: top, left and right faces, with the
// height proportional to the day's contribution count.
func Heatmap3D(weeks [][]github.Day, total int) ([]byte, error) {
	type bar struct {
		Key, W  int
		Pts     [3]string // top, left, right
		Fills   [3]string
		HasSide bool
	}
	maxCount := 0
	for _, w := range weeks {
		for _, d := range w {
			maxCount = max(maxCount, d.Count)
		}
	}
	const ox, oy = 152, 40 + maxBar + 40
	p := theme.P
	var bars []bar
	for wi, w := range weeks {
		for _, d := range w {
			t := 0.0
			if maxCount > 0 {
				t = float64(d.Count) / float64(maxCount)
			}
			h := 0
			if d.Count > 0 {
				h = max(3, int(t*maxBar+.5))
			}
			x, y := ox+wi*ux+d.Weekday*vx, oy+wi*uy+d.Weekday*vy
			top := ramp3d(t)
			if d.Count == 0 {
				top = p.VoidSoft
			}
			b := bar{Key: wi*uy + d.Weekday*vy, W: wi, HasSide: h > 0}
			// Corners of the footprint, lifted by h: A back, B right, C front, D left.
			ax, ay := x, y-h
			bx, by := x+cux, y+cuy-h
			cx, cy := bx+cvx, by+cvy
			dx, dy := x+cvx, y+cvy-h
			b.Pts[0] = fmt.Sprintf("%d,%d %d,%d %d,%d %d,%d", ax, ay, bx, by, cx, cy, dx, dy)
			b.Fills[0] = top
			if h > 0 {
				b.Pts[1] = fmt.Sprintf("%d,%d %d,%d %d,%d %d,%d", dx, dy, cx, cy, cx, cy+h, dx, dy+h)
				b.Pts[2] = fmt.Sprintf("%d,%d %d,%d %d,%d %d,%d", cx, cy, bx, by, bx, by+h, cx, cy+h)
				b.Fills[1], b.Fills[2] = mix(top, p.Void, .3), mix(top, p.Void, .55)
			}
			bars = append(bars, b)
		}
	}
	// Painter's algorithm: back (small screen y) first; ties by week.
	sort.SliceStable(bars, func(i, j int) bool {
		if bars[i].Key != bars[j].Key {
			return bars[i].Key < bars[j].Key
		}
		return bars[i].W < bars[j].W
	})
	var ramp []string
	for i := 0; i < 5; i++ {
		ramp = append(ramp, ramp3d(float64(i)/4))
	}
	if maxCount == 0 {
		ramp[0] = p.VoidSoft
	}
	const height = oy + (52*uy + 6*vy) + 60 + 48
	legendX := width - 48 - 48 - 118
	return render("heatmap3d", struct {
		Base
		Total   int
		Bars    []bar
		Ramp    []string
		LegendX int
		Cell    int
		LegendY int
		Max     string
	}{newBase(width, height, strconv.Itoa(total)+" contribuições no último ano, em barras 3D"), total, bars, ramp, legendX, 17, height - 52, strconv.Itoa(maxCount)})
}
