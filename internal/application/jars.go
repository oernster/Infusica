package application

import (
	"math"
	"strings"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
)

// howFull is how much is left in a jar: the name a reader chooses, what stands under the jar, the same under a small one
// and the part of it that is filled in the drawing.
type howFull struct {
	name, says, short string
	part              float64
}

var levels = []howFull{
	{"full", "full", "full", 1}, {"three quarters", "three quarters left", "¾ left", .75}, {"half", "half left", "half left", .5},
	{"a quarter", "a quarter left", "¼ left", .25}, {"a little", "a little left", "a little left", .08}, {noneLeft, "empty", "empty", 0},
}

// noneLeft is the level of a jar that has nothing in it.
const noneLeft = "empty"

func levelNames() (out []string) {
	for _, l := range levels {
		out = append(out, l.name)
	}
	return out
}

// glass is a jar of glass as it is drawn, its lid and all in a box.
type glass struct{ x, y, w, h float64 }

const (
	lidPart   = .12 // of the height
	lidMost   = .22 // of the width
	lidIn     = .1  // of the width, from each side
	wallThick = 11
	glassEdge = 5
	fillEdge  = 4
)

// lid is how high the lid is.
func (g glass) lid() float64 { return math.Min(g.h*lidPart, g.w*lidMost) }

// shoulder is how much is cut from the upper corners of the glass; the lower ones lose half of it.
func (g glass) shoulder() float64 {
	const part, most = .12, 36
	return math.Min(g.w*part, most)
}

// inside is where what the jar holds stands when it is full.
func (g glass) inside() (x, y, w, h float64) {
	top := g.y + g.lid() + g.shoulder()
	return g.x + wallThick, top, g.w - wallThick - wallThick, g.y + g.h - wallThick - top
}

// bare is the jar with nothing in it.
func (g glass) bare() []leaves.Mark {
	c, top, right, foot := g.shoulder(), g.y+g.lid(), g.x+g.w, g.y+g.h
	low := c / 2
	fill := white
	return []leaves.Mark{
		leaves.Poly{At: [][2]float64{{g.x + c, top}, {right - c, top}, {right, top + c}, {right, foot - low}, {right - low, foot}, {g.x + low, foot}, {g.x, foot - low}, {g.x, top + c}}, Fill: &fill, Edge: glassEdge},
		leaves.Box(g.x+g.w*lidIn, g.y, g.w*(1-lidIn-lidIn), g.lid(), black, 0),
	}
}

// filled is the jar with a part of it filled; one that nobody wrote the level of has a question mark in it.
func (g glass) filled(fill leaves.Fill, part float64, known bool) []leaves.Mark {
	const markPx, up = 64, .16
	out := g.bare()
	x, y, w, h := g.inside()
	if !known {
		return append(out, leaves.Text{Words: "?", X: x + w/2, Y: y + h*up + markPx/2, Px: markPx, Looks: leaves.Bold, Anchor: leaves.Middle})
	}
	if part > 0 {
		out = append(out, leaves.Box(x, y+h*(1-part), w, h*part, fill, fillEdge))
	}
	return out
}

// labelled is the label on the jar with a name on it, typed on up to two lines or by hand.
func (g glass) labelled(name ink.Words, r leaves.Room) []leaves.Mark {
	const wide, high, down, by, air = .84, .36, .3, 1.16, 14
	const highMost, pxPart, pxLow, pxMost = 196, .36, 40, 72
	_, top, _, tall := g.inside()
	x, w := g.x+g.w*(1-wide)/2, g.w*wide
	y, h := top+tall*down, math.Min(tall*high, highMost)
	out := []leaves.Mark{leaves.Box(x, y, w, h, white, 3)}
	if len(name.Strokes) > 0 {
		return append(out, leaves.Hand{Strokes: name.Strokes, X: x + air, Y: y + air/2, W: w - air - air, H: h - air, Most: 2, Middled: true})
	}
	px, rows := inRows(r, name.Typed, w-air-air, int(math.Min(math.Max(h*pxPart, pxLow), pxMost)), 2)
	step := float64(px) * by
	first := y + h/2 - step*float64(len(rows)-1)/2 + float64(px)*.36
	for i, words := range rows {
		out = append(out, leaves.Text{Words: words, X: x + w/2, Y: first + step*float64(i), Px: px, Least: leastPx, Looks: leaves.Bold, Anchor: leaves.Middle, Room: w - air - air, Cut: true})
	}
	return out
}

// inRows is some words in bold on up to so many lines of a width, as large as goes on them up to px.
func inRows(r leaves.Room, words string, w float64, px, most int) (int, []string) {
	for ; ; px-- {
		var rows []string
		now, fits := "", true
		for _, word := range strings.Fields(words) {
			longer := strings.TrimSpace(now + " " + word)
			if r.Width(longer, px, leaves.Bold) <= w || now == "" {
				now = longer
			} else {
				rows, now = append(rows, now), word
			}
			fits = fits && r.Width(word, px, leaves.Bold) <= w
		}
		rows = append(rows, now)
		if fits && len(rows) <= most {
			return px, rows
		}
		if px <= leastPx {
			head := rows[:min(most, len(rows))]
			if len(rows) > most { // the drawing leaves out what does not go on the last line
				head[most-1] = strings.Join(rows[most-1:], " ")
			}
			return px, head
		}
	}
}

// headed is a name on a line, typed or by hand.
func headed(w ink.Words, x, y, room float64, px int) leaves.Mark {
	const over, high, most = 42, 46, .6
	if len(w.Strokes) > 0 {
		return leaves.Hand{Strokes: ink.FirstLine(w.Strokes), X: x, Y: y - over, W: room, H: high, Most: most}
	}
	return leaves.Text{Words: w.Typed, X: x, Y: y, Px: px, Least: leastPx, Looks: leaves.Bold, Room: room, Cut: true}
}

// chevron points to the page that a tap on a row opens, its tip at x and y.
func chevron(x, y float64) leaves.Mark {
	const back, half = 13, 14
	return leaves.Poly{At: [][2]float64{{x - back, y - half}, {x, y}, {x - back, y + half}}, Edge: 5}
}

// layer is a part of a blend as it lies in the jar: its name, what is said under it, its weight and its share.
type layer struct {
	name, under, weight, share string
	part                       float64 // of all that is weighed; 0 for one that is not
	fill                       leaves.Fill
	act                        leaves.Act
}

// layers are a blend in its jar, the first part at the top, each led to a line that tells of it and that a tap changes
// (FR-100).
func layers(of []layer) leaves.Drawing {
	const (
		wideMost, widePart = 340, .27
		rowMost, lead      = 128, 96
		swatch, apart      = 40, 18
		weightAt, shareAt  = 190, 48 // from the right edge to the end of each
		namePx, underPx    = 38, 32
		rule, reach        = 2, 6
	)
	return func(r leaves.Room) []leaves.Mark {
		g := glass{x: glassEdge, y: 0, w: math.Min(wideMost, r.W*widePart), h: r.H - glassEdge}
		out := g.bare()
		x, y, w, h := g.inside()
		each := math.Min(rowMost, r.H/float64(len(of)))
		row := (r.H - each*float64(len(of))) / 2
		left := g.x + g.w + lead
		for _, l := range of {
			mid := row + each/2
			if l.part > 0 {
				deep := h * l.part
				out = append(out, leaves.Box(x, y, w, deep, l.fill, fillEdge),
					leaves.Poly{At: [][2]float64{{x + w, y + deep/2}, {g.x + g.w + lead/4, y + deep/2}, {left - lead/4, mid}, {left - reach, mid}}, Edge: 3})
				y += deep
			}
			box := l.fill
			if l.part == 0 {
				box = white
			}
			words := left + swatch + apart
			nameAt := mid + 13
			if l.under != "" {
				nameAt = mid - 4
			}
			room := r.W - words - weightAt - r.Width(l.weight, namePx, leaves.Bold) - apart
			out = append(out, leaves.Box(left, mid-swatch/2, swatch, swatch, box, 3),
				leaves.Text{Words: l.name, X: words, Y: nameAt, Px: namePx, Least: leastPx, Looks: leaves.Bold, Room: room, Cut: true},
				leaves.Text{Words: l.under, X: words, Y: mid + 34, Px: underPx, Least: leastPx, Room: room},
				leaves.Text{Words: l.weight, X: r.W - weightAt, Y: mid + 13, Px: namePx, Looks: leaves.Bold, Anchor: leaves.End},
				leaves.Text{Words: l.share, X: r.W - shareAt, Y: mid + 13, Px: smallPx, Anchor: leaves.End},
				leaves.Line(left, row+each, r.W, row+each, rule, leaves.Grey))
			if l.act.Does() {
				out = append(out, chevron(r.W-reach, mid), leaves.Tap{X: left, Y: row, W: r.W - left, H: each, Act: l.act})
			}
			row += each
		}
		return out
	}
}
