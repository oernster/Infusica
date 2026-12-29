package application

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
)

// otherFill is that of what the app has no page of.
var otherFill = leaves.Fill{Hue: leaves.White, Pattern: "cross"}

// kindFill is the fill of something of the reader's by what it is: a herb, a spice or neither that the app knows.
func (b *Book) kindFill(name string) leaves.Fill {
	switch t := b.meant(name); {
	case t == nil:
		return otherFill
	case b.sortOf(t.ID) == herb:
		return herbFill
	}
	return spiceFill
}

// kindKey says what the fills of the jars are.
var kindKey = leaves.Key{Across: 3, Rows: []leaves.Keyed{{Fill: herbFill, Words: "a herb"}, {Fill: spiceFill, Words: "a spice"}, {Fill: otherFill, Words: "no page of that name"}}}

// levelOf is where the level of a jar is among levels; -1 where nobody wrote it down.
func levelOf(e record.Entry) int {
	return slices.IndexFunc(levels, func(l howFull) bool { return l.name == e.Facts[level] })
}

// jarSays is a jar in a few words: in what form it is and how much is left, each where it was written down.
func jarSays(e record.Entry) string {
	var out []string
	if f := e.Facts[inForm]; f != "" {
		out = append(out, f)
	}
	if at := levelOf(e); at >= 0 {
		out = append(out, levels[at].says)
	}
	return cmp.Or(strings.Join(out, ", "), "how much is "+leaves.NotWritten)
}

// drawnIn is a jar with what is left in it.
func (b *Book) drawnIn(g glass, e record.Entry) []leaves.Mark {
	at := levelOf(e)
	if at < 0 {
		return g.filled(white, 0, false)
	}
	return g.filled(b.kindFill(e.Facts[what]), levels[at].part, true)
}

// jarsOn are jars standing on boards, so many across. Labelled ones have their names on them; the others stand over
// their names. A tap on a jar opens its page (FR-101).
func (b *Book) jarsOn(all []record.Entry, across, down int, labelled bool) leaves.Drawing {
	const (
		board, by, apart = 10, 42, 14
		wide, slim       = .74, .82 // of the room a jar has and of its own height
		wordsPx          = 34
	)
	under := float64(board + by*2 + 4)
	if !labelled {
		under += by // a name may take two lines
	}
	return func(r leaves.Room) (out []leaves.Mark) {
		cw, ch := r.W/float64(across), r.H/float64(down)
		for row := range (len(all) + across - 1) / across {
			y := ch*float64(row+1) - under
			out = append(out, leaves.Box(0, y, r.W, board, black, 0))
		}
		for i, e := range all {
			x, y := cw*float64(i%across), ch*float64(i/across)
			high := ch - under - apart
			w := math.Min(cw*wide, high*slim)
			g := glass{x: x + (cw-w)/2, y: y + apart, w: w, h: high}
			out = append(out, b.drawnIn(g, e)...)
			var lines []string
			bold := 0
			if labelled {
				out = append(out, g.labelled(b.mine.Head(e), r)...)
				if form := e.Facts[inForm]; form != "" {
					lines = append(lines, form)
				}
			} else if pen := b.mine.Head(e); len(pen.Strokes) > 0 && e.Facts[what] == "" { // named by the pen alone
				out = append(out, leaves.Hand{Strokes: pen.Strokes, X: x + apart/2, Y: y + ch - under + board + apart/2, W: cw - apart, H: by*2 - apart, Most: 1, Middled: true})
				lines, bold = []string{"", ""}, 2
			} else {
				name := b.mine.Called(e)
				if len(pen.Strokes) > 0 {
					name = e.Facts[what]
				}
				_, lines = inRows(r, name, cw-apart, wordsPx, 2)
				bold = len(lines)
			}
			switch at := levelOf(e); {
			case at < 0 && labelled:
				lines = append(lines, "level not written")
			case at < 0:
				lines = append(lines, "not written")
			case labelled:
				lines = append(lines, levels[at].says)
			default:
				lines = append(lines, levels[at].short)
			}
			for k, words := range lines {
				looks := leaves.Plain
				if k < bold {
					looks = leaves.Bold
				}
				out = append(out, leaves.Text{Words: words, X: x + cw/2, Y: y + ch - under + board + 34 + by*float64(k), Px: wordsPx, Least: leastPx, Looks: looks, Anchor: leaves.Middle, Room: cw - apart, Cut: true})
			}
			out = append(out, leaves.Tap{X: x, Y: y, W: cw, H: ch, Act: b.mine.Opens(e)})
		}
		return out
	}
}

// onShelf are the jars by their names; those that are by what is left have the emptiest first and those of which nobody
// wrote it down last.
func (b *Book) onShelf(sort string) []record.Entry {
	all := b.mine.All(MyJar)
	slices.SortStableFunc(all, func(x, y record.Entry) int {
		return cmp.Compare(strings.ToLower(cmp.Or(x.Facts[what], b.mine.Called(x))), strings.ToLower(cmp.Or(y.Facts[what], b.mine.Called(y))))
	})
	if sort == byLeft {
		slices.SortStableFunc(all, func(x, y record.Entry) int { return cmp.Compare(levelOf(y), levelOf(x)) })
	}
	return all
}

// shelved is the shelf to look at (FR-101).
func (b *Book) shelved(at leaves.Link) leaves.Leaf {
	const wideAcross, wideDown, tallAcross, tallDown = 6, 2, 4, 3
	const each = wideAcross * wideDown
	all, order, sort := b.onShelf(at.With), "by name", b.goes("Sort by what is left", shelfView, byLeft)
	if at.With == byLeft {
		order, sort = "the emptiest first", b.goes("Sort by name", shelfView, "")
	}
	out := b.mine.Leaf("My shelf", "", leaves.Button{}, b.begins("New jar", MyJar))
	if len(all) == 0 {
		return both(out, leaves.Name{Name: "The shelf is empty"}, says("Put a jar on it: what it is, whole or ground, where it came from, the day it was opened and what is left."))
	}
	out.Foot = append(out.Foot, b.goes("What can I make?", pantryView, ""))
	if len(all) > 1 {
		out.Foot = append(out.Foot, sort)
	}
	part := leaves.PartOf(len(all), each, at.From)
	page := func(across, down int) []leaves.Block {
		return []leaves.Block{bar(diary.Count(len(all), "jar, ", "jars, ")+order, "tap a jar to open it"), leaves.Draw{What: b.jarsOn(all[part.From:part.To], across, down, true), Low: 380 * down, Weight: 1}, kindKey}
	}
	out.Listing = leaves.Listing{Rows: len(all), Wide: each, Tall: each}
	out.Wide, out.Tall = []leaves.Column{{Share: 1, Blocks: page(wideAcross, wideDown)}}, page(tallAcross, tallDown)
	return out
}

// jar is the page of one (FR-101).
func (b *Book) jar(e record.Entry) leaves.Leaf {
	const labelLow, labelMost, noticeLow, noticeMost = 180, 210, 210, 330
	sort := b.mine.SortOf(MyJar)
	ask := []string{what, inForm, cameFrom, opened1}
	if e.Facts[opened1] == wasOpened {
		ask = append(ask, on)
	}
	facts := []leaves.Block{leaves.Lines{Title: "Tap a line to change it", Low: 78, Most: 100, Rows: b.mine.Asked(e, sort.Some(ask...)...)}}
	drawn := func(low int) leaves.Block {
		return leaves.Draw{Low: low, Weight: 2, What: func(r leaves.Room) []leaves.Mark {
			const slim = .8
			w := math.Min(r.H*slim, r.W)
			g := glass{x: (r.W - w) / 2, y: 0, w: w, h: r.H - glassEdge}
			return append(b.drawnIn(g, e), g.labelled(b.mine.Head(e), r)...)
		}}
	}
	left := func(across int) leaves.Block {
		return b.chooses(e, level, across, "What is left? Tap how full it is.")
	}
	pens := []leaves.Block{b.mine.Pen(e, sort.Fields[0], labelLow, labelMost), b.mine.Pen(e, sort.Some(notice)[0], noticeLow, noticeMost)}
	note := leaves.Note{Words: "Infusica says of no jar that it is still good, nor when it will not be."}
	var ways []leaves.Block
	if t := b.meant(e.Facts[what]); t != nil {
		see := []leaves.Button{b.to("About "+lowered(t), b.refTo(t.ID))}
		for _, m := range b.mine.All(MyBlend) {
			if slices.ContainsFunc(m.Lines, func(i record.Ingredient) bool { return b.meant(i.Name) == t }) {
				see = append(see, b.seen("It goes into "+shortName(b.mine.Called(m)), m, MyBlend))
				break
			}
		}
		ways = append(ways, leaves.See{Ways: see})
	}
	out := b.mine.Of(e, sort.Title, append([]leaves.Button{b.tastes(e)}, b.mine.Deleting(e)...)...)
	out.Wide = []leaves.Column{{Share: .8, Blocks: []leaves.Block{drawn(440), left(2), note}}, {Share: 1, Blocks: flat(facts, pens, ways)}}
	out.Tall = flat([]leaves.Block{pair(.8, []leaves.Block{drawn(560)}, flat(facts, pens[:1])), left(3)}, pens[1:], ways, []leaves.Block{note})
	return out
}

// tastes begins a tasting of something of the reader's: a jar or a trial.
func (b *Book) tastes(e record.Entry) leaves.Button {
	return leaves.Button{Label: "Taste it", Act: leaves.Write(func() leaves.Link {
		now, _ := b.mine.Numbered(e.No)
		name := b.mine.Head(now)
		if len(name.Strokes) == 0 {
			name = ink.Words{Typed: b.mine.Called(now)}
		}
		return b.mine.Page(b.mine.Add(record.Entry{Sort: MyTasting}.Writing(diary.Name, name).Linked(ofWhat, e.No)))
	})}
}
