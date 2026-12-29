package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"

	"infusica/internal/domain/blends"
)

// The dials of what goes into the blends: which of them stand over the columns, which things have the rows and how
// the rows are sorted.
const (
	columnsDial = "holds.blends"
	rowsDial    = "holds.things"
	sortDial    = "holds.sort"
	columnsEach = 12
	spicesEach  = 8
	herbsEach   = 6
)

// firstColumns are the blends that the page begins with.
var firstColumns = []string{"garam-masala", "hawaij", "ras-el-hanout", "five-spice", "berbere", "red-curry-paste", "herbes-de-provence", "bouquet-garni", "fines-herbes", "italian-seasoning", "chimichurri", "khmeli-suneli"}

// overTheDots are the blends whose sources name an entry, in the order of the pages.
func (b *Book) overTheDots() []blends.Blend {
	var first, rest []blends.Blend
	for _, id := range firstColumns {
		first = append(first, b.holding(id))
	}
	for _, x := range b.Blends {
		if len(x.Holds) > 0 && !slices.Contains(firstColumns, x.ID) {
			rest = append(rest, x)
		}
	}
	return append(first, rest...)
}

// used are the entries of a sort that go into any blend, by how many or by their names.
func (b *Book) used(sort string, named bool) (out []blends.Use) {
	for _, u := range blends.Uses(b.Blends) {
		if b.sortOf(u.Entry) == sort {
			out = append(out, u)
		}
	}
	slices.SortStableFunc(out, func(x, y blends.Use) int {
		by := cmp.Compare(b.entry(x.Entry).Name, b.entry(y.Entry).Name)
		if named {
			return by
		}
		return cmp.Or(cmp.Compare(y.In, x.In), by)
	})
	return out
}

func pagesOf(n, each int) int { return (n + each - 1) / each }

func (b *Book) openedRack(r dials.Rack) {
	r[columnsDial] = upTo(pagesOf(len(b.columns), columnsEach) - 1)
	r[rowsDial] = upTo(max(pagesOf(len(b.used(spice, false)), spicesEach), pagesOf(len(b.used(herb, false)), herbsEach)) - 1)
	r[sortDial] = upTo(1)
}

func cutAt[T any](of []T, page, each int) []T {
	return of[min(page*each, len(of)):min((page+1)*each, len(of))]
}

// overhead is a blend's name as it stands over its column: without what is in brackets behind it.
func overhead(name string) string {
	short, _, _ := strings.Cut(name, " (")
	return short
}

// headOver is how deep the names over some columns stand: deeper where one of them is long.
func (b *Book) headOver(columns []blends.Blend) float64 {
	const usual, deeper, long = 362, 430, 22
	for _, x := range columns {
		if utf8.RuneCountInString(overhead(b.one(blend, x.ID).Name)) > long {
			return deeper
		}
	}
	return usual
}

// whatGoesIn is a dot for each thing that the sources of a blend name (FR-035).
func (b *Book) whatGoesIn(d leaves.Reckoner) leaves.Leaf {
	const rowPx, namePx = 36, 34
	named := d.At(sortDial) == 1
	columns := cutAt(b.columns, d.At(columnsDial), columnsEach)
	head := b.headOver(columns)
	rows := append(cutAt(b.used(spice, named), d.At(rowsDial), spicesEach), cutAt(b.used(herb, named), d.At(rowsDial), herbsEach)...)
	draw := func(r leaves.Room) (out []leaves.Mark) {
		const name, tail, drop, most = 330.0, 100.0, 13.0, 17.0
		each, step := (r.W-name-tail)/float64(len(columns)), min((r.H-head)/float64(len(rows)), 72)
		for i, x := range columns {
			at := name + each*(float64(i)+.5)
			t := b.one(blend, x.ID)
			out = append(out, leaves.Text{Words: overhead(t.Name), X: at + 11, Y: head - 14, Px: namePx, Least: leastPx, Room: head - 14, Up: true}, leaves.Tap{X: at - each/2, W: each, H: head, Act: b.pages.Act(told.Ref(blend + "/" + x.ID))},
				leaves.Line(at-each/2, head, at-each/2, head+step*float64(len(rows)), 1.5, leaves.Grey))
		}
		out = append(out, leaves.Text{Words: "blends", X: r.W, Y: head - 60, Px: leastPx, Anchor: leaves.End}, leaves.Text{Words: "of " + figure(len(b.Blends)), X: r.W, Y: head - 18, Px: leastPx, Anchor: leaves.End})
		for i, u := range rows {
			y := head + step*(float64(i)+.5)
			fill := spiceFill
			if b.sortOf(u.Entry) == herb {
				fill = herbFill
			}
			out = append(out, leaves.Line(0, y-step/2, r.W, y-step/2, 2, leaves.Grey), leaves.Text{Words: b.entry(u.Entry).Name, Y: y + drop, Px: rowPx, Least: leastPx, Looks: leaves.Bold, Room: name - 12}, leaves.Text{Words: figure(u.In), X: r.W - 6, Y: y + drop, Px: 38, Looks: leaves.Bold, Anchor: leaves.End})
			for k, x := range columns {
				if x.Has(u.Entry) {
					out = append(out, leaves.Disc{X: name + each*(float64(k)+.5), Y: y, R: min(most, step*.36), Fill: fill, Edge: 4})
				}
			}
		}
		return out
	}
	spices, herbs := b.used(spice, false), b.used(herb, false)
	say := fmt.Sprintf("%s is named in more blends than anything else; among herbs it is %s.", b.entry(spices[0].Entry).Name, lowered(b.entry(herbs[0].Entry)))
	key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: spiceFill, Words: "a spice"}, {Fill: herbFill, Words: "a herb"}}}
	next := func(label, dial string) leaves.Button {
		most := b.Rack()[dial].Most
		return chosen(label, dial, (d.At(dial)+1)%(most+1))
	}
	order := chosen("Sort by name", sortDial, 1)
	if named {
		order = chosen("Sort by number", sortDial, 0)
	}
	return leaves.Leaf{
		Title: "What goes into them", Kind: compendium.Sourced, Middle: back(Blends),
		Credit: fmt.Sprintf("Counted by us in the sources of %d blends: %s. An empty square means that they do not name it.", len(b.Blends), wiki),
		Wide:   []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Draw{What: draw, Low: int(head) + 38*len(rows), Weight: 1}, pair(2.6, []leaves.Block{says(say)}, []leaves.Block{key})}}},
		Tall:   []leaves.Block{says(say), leaves.Draw{What: draw, Low: int(head) + 56*len(rows), Weight: 1}, key},
		Foot:   []leaves.Button{next("Other blends", columnsDial), next("Other things", rowsDial), order},
	}
}
