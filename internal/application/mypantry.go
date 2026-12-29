package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"

	"infusica/internal/domain/blends"
)

// The parts of a blend that its source has to name before the app says what a shelf lacks of it: of a blend with one or
// two named the rest is only not told.
const leastNamed = 3

// held are the herbs and spices of the app that the jars are of, those with an empty jar left out; others are what the
// jars hold that count for none; unsaid is how many do not say what they hold.
func (b *Book) held() (of []*almanac.Thing, others []string, unsaid int) {
	for _, e := range b.onShelf("") {
		switch t := b.meant(e.Facts[what]); {
		case e.Facts[level] == noneLeft || t != nil && slices.Contains(of, t):
		case t != nil:
			of = append(of, t)
		case e.Facts[what] == "":
			unsaid++
		default:
			others = append(others, e.Facts[what])
		}
	}
	return of, others, unsaid
}

// besideTheShelf are the blends of the app, those that lack the least first.
func (b *Book) besideTheShelf(things []*almanac.Thing) []blends.Wanting {
	return blends.Beside(b.Blends, leastNamed,
		func(id string) bool {
			return slices.ContainsFunc(things, func(t *almanac.Thing) bool { return t.ID == id })
		},
		func(kind string) bool {
			return slices.ContainsFunc(things, func(t *almanac.Thing) bool { return strings.Contains(strings.ToLower(t.Name), kind) })
		})
}

// partCalled is a part of a blend of the app within a sentence; one whose kind the source does not tell is called what
// the source calls it.
func (b *Book) partCalled(id string) string {
	if t := b.entry(id); t != nil {
		return lowered(t)
	}
	return id
}

// The marks of a part that is on the shelf and of one that is missing.
var (
	hereFill  = herbFill
	wantsFill = white
)

// The marks of a part beside its blend.
const markRadius, markEdge = 15, 4

// partMark is that of a part about a place: a disc for one on the shelf, an empty square for one that is missing.
func partMark(x, y float64, here bool) leaves.Mark {
	if here {
		return leaves.Disc{X: x, Y: y, R: markRadius, Fill: hereFill, Edge: markEdge}
	}
	return leaves.Box(x-markRadius, y-markRadius, markRadius+markRadius, markRadius+markRadius, wantsFill, markEdge)
}

// shelfKey says what the two marks are.
func shelfKey(r leaves.Room) (out []leaves.Mark) {
	const after, down, apart = 34, 12, 70
	x := float64(markRadius + markEdge)
	for _, k := range []struct {
		here bool
		says string
	}{{true, "on your shelf"}, {false, "missing"}} {
		out = append(out, partMark(x, r.H/2, k.here), leaves.Text{Words: k.says, X: x + after, Y: r.H/2 + down, Px: labelPx})
		x += after + r.Width(k.says, labelPx, leaves.Plain) + apart
	}
	return out
}

// lacking are blends as rows: a mark for each part, a disc for one on the shelf and an empty square for one that is
// missing, over what is missing in words. A tap opens the blend (FR-101).
func (b *Book) lacking(of []blends.Wanting, rows int) leaves.Drawing {
	const (
		step                = 40
		namePx, underPx     = 40, smallPx
		up, down, reach     = 12, 32, 6
		rule, apart, atEnd  = 2, 20, 34
		namesMost           = 4
		allHere, alsoNeeded = "you have them all", "; it takes %s too"
	)
	return func(r leaves.Room) (out []leaves.Mark) {
		each := r.H / float64(rows)
		for i, w := range of {
			y := each * float64(i)
			mid := y + each/2
			marks := float64(step * w.Named())
			too := ""
			if len(w.Others) > 0 {
				too = strings.Replace(alsoNeeded, "%s", leaves.Joined(w.Others), 1)
			}
			under := allHere + too
			if len(w.Lacks) > 0 {
				lacks := make([]string, len(w.Lacks))
				for k, id := range w.Lacks {
					lacks[k] = b.partCalled(id)
				}
				for most := namesMost; most > 1; most-- { // as many names as go on the line
					if under = "missing: " + fewOf(lacks, most) + too; r.Width(under, leastPx, leaves.Plain) <= r.W-atEnd-apart {
						break
					}
				}
			}
			out = append(out, leaves.Text{Words: b.one(blend, w.ID).Name, X: 0, Y: mid - up, Px: namePx, Least: leastPx, Looks: leaves.Bold, Room: r.W - marks - atEnd - apart},
				leaves.Text{Words: under, X: 0, Y: mid + down, Px: underPx, Least: leastPx, Room: r.W - atEnd - apart},
				leaves.Line(0, y+each, r.W, y+each, rule, leaves.Grey), chevron(r.W-reach, mid),
				leaves.Tap{X: 0, Y: y, W: r.W, H: each, Act: leaves.To(leaves.At(Blends, blendView, w.ID))})
			for k := range w.Named() {
				x, at := r.W-atEnd-marks+step*(float64(k)+.5), mid-up-namePx*.35
				out = append(out, partMark(x, at, k < len(w.Has)))
			}
		}
		return out
	}
}

// pantry are the blends of the app beside the reader's shelf (FR-101).
func (b *Book) pantry(from int) leaves.Leaf {
	const down, across, low = 7, 2, 94
	const each = down * across
	things, others, unsaid := b.held()
	of := b.besideTheShelf(things)
	out := b.mine.Leaf("From my shelf", "What goes in: "+wiki+". "+diary.Stays, b.goes("My shelf", shelfView, ""))
	if len(of) == 0 {
		out.Foot = []leaves.Button{b.begins("New jar", MyJar)}
		return both(out, leaves.Name{Name: "Nothing to go by yet"}, says("Put some jars on your shelf and say which herb or spice each one is. This page then has the blends you have the parts for and names what is missing for the rest."))
	}
	whole := 0
	for _, w := range of {
		if len(w.Lacks) == 0 {
			whole++
		}
	}
	out.Listing = leaves.Listing{Rows: len(of), Wide: each, Tall: each}
	part := leaves.PartOf(len(of), each, from)
	here := of[part.From:part.To]
	have := diary.Count(whole, "blend has every part on your shelf", "blends have every part on your shelf")
	if whole == 0 {
		have = "Every blend lacks something yet"
	}
	over := bar(have, "fewest missing first")
	key := leaves.Draw{What: shelfKey, Low: keyHigh, Most: keyHigh}
	tell := []string{"An empty jar counts for nothing; plain cinnamon means any. Blends with fewer than three parts named are left out, as are those that nothing on your shelf goes into."}
	if len(others) > 0 {
		tell = append(tell, "Not counted, having no page here: "+stopped(within(others)))
	}
	if unsaid > 0 {
		tell = append(tell, diary.Count(unsaid, "jar does not say what is in it, so it counts for none.", "jars do not say what is in them, so they count for none."))
	}
	half := min(down, len(here))
	drawn := func(some []blends.Wanting, rows int) []leaves.Block {
		if len(some) == 0 {
			return nil
		}
		return []leaves.Block{leaves.Draw{What: b.lacking(some, rows), Low: low * rows, Weight: 1}}
	}
	out.Wide = []leaves.Column{{Share: 1, Blocks: []leaves.Block{over, pair(1, drawn(here[:half], down), drawn(here[half:], down)), key, says(tell...)}}}
	out.Tall = flat([]leaves.Block{over}, drawn(here, len(here)), []leaves.Block{key, says(tell...)})
	return out
}
