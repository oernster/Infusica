package application

import (
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"

	"infusica/internal/domain/own"
)

// blended is a blend as it stands beside others: what stands over its bar, what is said at the end of that line and its
// parts.
type blended struct {
	head  ink.Words
	says  string
	parts []record.Ingredient
}

// tableHead is how high the line of names over the parts is.
const tableHead = 58

// names are the parts of some blends together, each once.
func namesIn(of []blended) []string {
	lists := make([][]record.Ingredient, len(of))
	for i, one := range of {
		lists[i] = one.parts
	}
	return own.Together(lists...)
}

// cutBars are blends one over the other, each a bar of one length cut into the shares of its parts. A part has the same
// fill and the same number in all of them.
func cutBars(of []blended) leaves.Drawing {
	const (
		headPx, head, apart = 40, 58, 26
		tag, tagTall, tagPx = 46, 46, 34
		wider, round        = 22, 10 // what a second figure takes; what a part is wider than its number
	)
	names := namesIn(of)
	return func(r leaves.Room) (out []leaves.Mark) {
		each := (r.H - apart*float64(len(of)-1)) / float64(len(of))
		y := 0.0
		for _, one := range of {
			end := r.Width(one.says, smallPx, leaves.Plain)
			out = append(out, headed(one.head, 0, y+head-18, r.W-end-apart, headPx), leaves.Text{Words: one.says, X: r.W, Y: y + head - 18, Px: smallPx, Anchor: leaves.End})
			top, deep, at := y+head, each-head-fillEdge, fillEdge/2.
			long := r.W - fillEdge
			out = append(out, leaves.Box(at, top, long, deep, white, fillEdge))
			for i, n := range names {
				s := own.ShareOf(n, one.parts)
				if !s.Known {
					continue
				}
				w, tag := long*s.Percent/100, float64(tag+wider*(len(figure(i+1))-1))
				out = append(out, leaves.Box(at, top, w, deep, fillOf(i), fillEdge))
				if w >= tag+round && deep >= tagTall {
					mid, half := at+w/2, float64(tagTall)/2
					out = append(out, leaves.Box(mid-tag/2, top+deep/2-half, tag, tagTall, white, 3), leaves.Text{Words: figure(i + 1), X: mid, Y: top + deep/2 + 12, Px: tagPx, Looks: leaves.Bold, Anchor: leaves.Middle})
				}
				at += w
			}
			y += each + apart
		}
		return out
	}
}

// barKey says of each part of some blends which fill and number it has and what share it is of each of them (FR-103). It
// has so many rows; where there are more parts the last says how many.
func barKey(of []blended, heads []string, most int) leaves.Drawing {
	const (
		swatch, apart, first = 40, 16, .44 // first is the share of the width before the columns
		namePx, down         = 36, 12
		headUp, line, rule   = 20, 5, 2
	)
	names := namesIn(of)
	return func(r leaves.Room) (out []leaves.Mark) {
		left := r.W * first
		each, step := (r.W-left)/float64(len(of)), (r.H-tableHead)/float64(min(most, len(names)))
		right := func(col int) float64 { return left + each*float64(col+1) - apart/2 }
		for i, h := range heads {
			out = append(out, leaves.Text{Words: h, X: right(i), Y: tableHead - headUp, Px: smallPx, Least: leastPx, Looks: leaves.Bold, Anchor: leaves.End, Room: each - apart, Cut: true})
		}
		out = append(out, leaves.Line(0, tableHead-line, r.W, tableHead-line, line, ""))
		for i, n := range names {
			y := tableHead + step*float64(i)
			mid := y + step/2
			if i == most-1 && len(names) > most {
				return append(out, leaves.Text{Words: "and " + count(len(names)-i, "more parts"), X: swatch + apart, Y: mid + down, Px: namePx})
			}
			out = append(out, leaves.Box(2, mid-swatch/2, swatch, swatch, fillOf(i), 3),
				leaves.Text{Words: figure(i+1) + ". " + n, X: swatch + apart, Y: mid + down, Px: namePx, Least: leastPx, Room: left - swatch - apart - apart, Cut: true},
				leaves.Line(0, y+step, r.W, y+step, rule, leaves.Grey))
			for k, one := range of {
				says, looks := "not in it", leaves.Slanted
				if s := own.ShareOf(n, one.parts); s.Known {
					says, looks = percentOf(s.Percent), leaves.Bold
				} else if own.Holds(n, one.parts) {
					says = "no weight"
				}
				out = append(out, leaves.Text{Words: says, X: right(k), Y: mid + down, Px: smallPx, Least: leastPx, Looks: looks, Anchor: leaves.End, Room: each - apart})
			}
		}
		return out
	}
}

// keyed is barKey as a block, with room for each part.
func keyed(of []blended, rows int, heads ...string) leaves.Block {
	const low, most = 48, 74
	n := min(rows, len(namesIn(of)))
	return leaves.Draw{What: barKey(of, heads, rows), Low: tableHead + low*n, Most: tableHead + most*n, Weight: 1}
}
