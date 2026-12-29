package application

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/leaves"
)

// The hue of a herb and of a spice wherever the two stand side by side; words or a pattern always tell them apart as
// well.
var (
	herbFill  = leaves.Fill{Hue: leaves.Green}
	spiceFill = leaves.Fill{Hue: leaves.Orange, Pattern: "up"}
	white     = leaves.Fill{Hue: leaves.White}
	yellow    = leaves.Fill{Hue: leaves.Yellow}
	red       = leaves.Fill{Hue: leaves.Red}
	orange    = leaves.Fill{Hue: leaves.Orange}
	black     = leaves.Fill{Hue: leaves.Black}
)

// The sizes of the words of a drawing.
const (
	labelPx = 36
	smallPx = 34
	leastPx = 30
)

func rounded(p [2]float64) [2]float64 {
	return [2]float64{math.Round(p[0]*10) / 10, math.Round(p[1]*10) / 10}
}

// curved is a path of moves, lines and curves in numbers of its own, as points of the drawing: M, L, C and Q with
// absolute places, Z to close. to sets a place in the drawing.
func curved(path string, to func(x, y float64) [2]float64) (out [][2]float64) {
	const parts = 12
	fields := strings.Fields(strings.NewReplacer("M", " M ", "L", " L ", "C", " C ", "Q", " Q ", "Z", " Z ", "-", " -").Replace(path))
	var n []float64
	var kind string
	var at [2]float64
	put := func(p [2]float64) { out = append(out, rounded(to(p[0], p[1]))) }
	for _, f := range fields {
		if strings.Contains("MLCQZ", f) {
			kind, n = f, nil
			continue
		}
		v, _ := strconv.ParseFloat(f, 64)
		n = append(n, v)
		switch {
		case (kind == "M" || kind == "L") && len(n) == 2:
			at = [2]float64{n[0], n[1]}
			put(at)
			n = nil
		case kind == "C" && len(n) == 6:
			for i := 1; i <= parts; i++ {
				t := float64(i) / parts
				u := 1 - t
				put([2]float64{u*u*u*at[0] + 3*u*u*t*n[0] + 3*u*t*t*n[2] + t*t*t*n[4], u*u*u*at[1] + 3*u*u*t*n[1] + 3*u*t*t*n[3] + t*t*t*n[5]})
			}
			at, n = [2]float64{n[4], n[5]}, nil
		case kind == "Q" && len(n) == 4:
			for i := 1; i <= parts; i++ {
				t := float64(i) / parts
				u := 1 - t
				put([2]float64{u*u*at[0] + 2*u*t*n[0] + t*t*n[2], u*u*at[1] + 2*u*t*n[1] + t*t*n[3]})
			}
			at, n = [2]float64{n[2], n[3]}, nil
		}
	}
	return out
}

// area is a curved shape with a line round it.
func area(path string, to func(x, y float64) [2]float64, fill leaves.Fill, edge float64) leaves.Poly {
	return leaves.Poly{At: curved(path, to), Fill: &fill, Edge: edge}
}

// stroke is a curved line.
func stroke(path string, to func(x, y float64) [2]float64, wide float64, ink string) leaves.Poly {
	return leaves.Poly{At: curved(path, to), Edge: wide, Ink: ink}
}

// leafAt is one leaf from its stalk outwards, turned by degrees.
func leafAt(x, y, long, wide, turn float64, fill leaves.Fill, vein bool) []leaves.Mark {
	sin, cos := math.Sincos(turn * math.Pi / 180)
	to := func(a, b float64) [2]float64 {
		return [2]float64{x + a*long*cos - b*wide*sin, y + a*long*sin + b*wide*cos}
	}
	out := []leaves.Mark{area("M0 0C.3 -1 .75 -.8 1 0C.75 .8 .3 1 0 0", to, fill, 4)}
	if vein {
		out = append(out, stroke("M0 0L.86 0", to, 3, ""))
	}
	return out
}

// thePlant is a plant of nobody's that has every part that is named; the places are those of its parts.
func thePlant(x, y, w, h float64) (out []leaves.Mark, at map[string][2]float64) {
	const wide, tall, ground = 560, 900, 690
	s := math.Min(w/wide, h/tall)
	to := func(a, b float64) [2]float64 { return [2]float64{x + w/2 + a*s, y + (h-tall*s)/2 + b*s} }
	disc := func(a, b, r float64, fill leaves.Fill, edge float64) {
		p := to(a, b)
		out = append(out, leaves.Disc{X: p[0], Y: p[1], R: r * s, Fill: fill, Edge: edge})
	}
	put := func(m ...leaves.Mark) { out = append(out, m...) }
	soil := leaves.Fill{Hue: leaves.White, Pattern: "dots"}
	put(area("M-280 690L280 690L280 900L-280 900L-280 690", to, soil, 0), stroke("M-280 690L280 690", to, 5, ""))
	for _, d := range []string{"M-20 690C-60 760 -110 780 -170 850", "M0 690C10 780 -20 820 -30 880", "M-14 700C-50 730 -90 730 -150 730"} {
		put(stroke(d, to, 14*s, ""), stroke(d, to, 7*s, leaves.Yellow))
	}
	put(area("M20 712C70 700 90 740 130 726C170 712 190 750 236 742C262 738 262 786 232 786C190 790 176 770 140 778C100 786 80 762 30 764L20 712", to, orange, 5))
	for _, v := range []float64{76, 128, 184} {
		a, b := to(v, 724), to(v-6, 772)
		put(leaves.Line(a[0], a[1], b[0], b[1], 3, ""))
	}
	put(area("M-20 690C-16 520 -14 330 -8 170L10 170C16 330 20 520 26 690L-20 690", to, herbFill, 5), area("M-20 690C-18 600 -16 520 -15 470L19 470C21 540 24 620 26 690L-20 690", to, leaves.Fill{Hue: leaves.Orange, Pattern: "level"}, 5))
	at = map[string][2]float64{"root": to(-128, 806), "rhizome": to(200, 762), "bark": to(8, 600), "resin": to(8, 640), "stem": to(0, 330), "flower": to(-52, 100), "stigma": to(28, 24), "bud": to(132, 110), "fruit": to(170, 318), "seed": to(220, 306)}
	for i, l := range [][4]float64{{-14, 440, 200, 210}, {16, 440, -24, 190}, {-10, 320, 212, 170}, {12, 300, -34, 150}} {
		p := to(l[0], l[1])
		put(leafAt(p[0], p[1], l[3]*s, 48*s, l[2], herbFill, true)...)
		if i == 0 {
			sin, cos := math.Sincos(l[2] * math.Pi / 180)
			at["leaf"] = [2]float64{p[0] + l[3]*s*.55*cos, p[1] + l[3]*s*.55*sin}
		}
	}
	put(stroke("M0 170C-6 140 -4 120 0 104", to, 6, ""))
	purple := leaves.Fill{Hue: leaves.Purple}
	for turn := 30.0; turn < 360; turn += 60 {
		sin, cos := math.Sincos(turn * math.Pi / 180)
		p := to(14*cos, 80+14*sin)
		put(leafAt(p[0], p[1], 74*s, 26*s, turn, purple, false)...)
	}
	disc(0, 80, 18, yellow, 4)
	for _, d := range []string{"M0 78Q-11 40 -28 22", "M0 78Q0 40 0 22", "M0 78Q11 40 28 22"} {
		put(stroke(d, to, 9*s, ""), stroke(d, to, 5*s, leaves.Red))
	}
	put(stroke("M6 210C60 190 90 180 120 150", to, 6, ""), area("M120 152C92 130 104 84 130 66C158 84 168 128 142 152L120 152", to, purple, 4), stroke("M12 250C90 250 140 250 176 270", to, 6, ""))
	disc(196, 300, 52, red, 5)
	put(area("M196 248C265 248 265 352 196 352L196 248", to, white, 4))
	for _, p := range [][2]float64{{210, 282}, {220, 306}, {208, 326}} {
		disc(p[0], p[1], 9, black, 0)
	}
	return out, at
}

// barOf is a level bar with its name, how long it is and what stands at its end.
type barOf struct {
	Name, Says string
	Value      float64
	Fill       leaves.Fill
}

// barLow and barMost are how much room a bar has.
const barLow, barMost = 54, 100

// bars are level bars over a common scale up to high; share is how much of the width their names have.
func bars(rows []barOf, high, share float64) leaves.Draw {
	return leaves.Draw{Low: barLow * len(rows), Most: barMost * len(rows), Weight: 1, What: func(r leaves.Room) (out []leaves.Mark) {
		const deepest, drop, apart, edge = 58, 13, 12, 3
		step, left, tail := r.H/float64(len(rows)), r.W*share, 0.0
		for _, b := range rows {
			tail = math.Max(tail, r.Width(b.Says, labelPx, leaves.Bold)+apart+apart)
		}
		for i, b := range rows {
			y := step * (float64(i) + .5)
			out = append(out, leaves.Text{Words: b.Name, Y: y + drop, Px: labelPx, Least: leastPx, Room: left - apart})
			deep := math.Min(step-14, deepest)
			long := math.Max(edge, (r.W-left-tail)*b.Value/high)
			out = append(out, leaves.Box(left, y-deep/2, long, deep, b.Fill, edge), leaves.Text{Words: b.Says, X: left + long + apart, Y: y + drop, Px: labelPx, Looks: leaves.Bold})
		}
		return out
	}}
}

// sign is a line of a key that shows a mark as it stands on the chart.
type sign struct {
	Shape leaves.Shape
	Fill  leaves.Fill
	Bar   bool
	Words string
}

// signs are a key of marks, so many across.
func signs(across int, rows ...sign) leaves.Draw {
	const each, wide, deep, edge, r, words, drop = 52.0, 58, 38, 3, 15, 72, 12
	down := (len(rows) + across - 1) / across
	return leaves.Draw{Low: int(each) * down, Most: int(each) * down, What: func(room leaves.Room) (out []leaves.Mark) {
		w := room.W / float64(across)
		for i, s := range rows {
			x, y := w*float64(i/down), each*float64(i%down)
			if s.Bar {
				out = append(out, leaves.Box(x, y+6, wide, deep, s.Fill, edge))
			} else {
				out = append(out, leaves.Dot(x+wide/2, y+each/2, s.Shape, s.Fill.Hue, r)...)
			}
			out = append(out, leaves.Text{Words: s.Words, X: x + words, Y: y + each/2 + drop, Px: smallPx, Least: leastPx, Room: w - words - 10})
		}
		return out
	}}
}

// over is some drawings one over the other where the room is taller than wide, else side by side.
// One that is not held is left out.
func over(of ...leaves.Picture) leaves.Drawing {
	const gap, flat = 12, .75
	of = slices.Compact(slices.DeleteFunc(slices.Clone(of), func(p leaves.Picture) bool { return !p.Has() }))
	return func(r leaves.Room) (out []leaves.Mark) {
		if r.H < r.W*flat {
			return leaves.Beside(of...)(r)
		}
		each := (r.H - gap*float64(len(of)-1)) / float64(len(of))
		for i, p := range of {
			out = append(out, leaves.Photo{Picture: p, Y: (each + gap) * float64(i), W: r.W, H: each})
		}
		return out
	}
}

// inside is a drawing in the middle of its room, with so much of it left free at each side and over and under it.
func inside(of leaves.Drawing, aside, above float64) leaves.Drawing {
	return func(r leaves.Room) []leaves.Mark {
		within := r
		within.W, within.H = r.W*(1-2*aside), r.H*(1-2*above)
		return leaves.Shifted(of(within), r.W*aside, r.H*above)
	}
}
