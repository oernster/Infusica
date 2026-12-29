package application

import (
	"slices"
	"unicode/utf8"

	"remarkablepro-common/application/leaves"
)

// frontNote is what the foot of the front page says of the network (NFR-NET-001).
const frontNote = "All these pages are built in. A full article is fetched from Wikipedia only when you ask for one."

// Front is a herb and a spice of the day over the subjects, the reader's own under the other twelve
// (FR-001, FR-019).
func (b *Book) Front() leaves.Front {
	of := func(id string) leaves.Drawing { return b.pages.Beside(id) }
	pairs := over(b.pages.Picture(corianderLeaf), b.pages.Picture(corianderSeed))
	f := leaves.Front{Note: frontNote}
	f.Heading, f.Name, f.Under, f.Words, f.Picture, f.Link = b.dayOf(herb)
	f.Second.Heading, f.Second.Name, f.Second.Under, f.Second.Words, f.Second.Picture, f.Second.Link = b.dayOf(spice)
	for i, d := range []struct {
		count string
		draw  leaves.Drawing
	}{
		{b.many(herb, "herbs"), of("basil")}, {b.many(spice, "spices"), of("sesame")}, {count(len(b.Pairs), "pairs"), pairs}, {b.many(blend, "blends"), of("blend-panch-phoron")},
		{b.many(chilli, "names"), of("chilli-trinidad-moruga-scorpion")}, {b.many(molecule, "molecules"), of("sage")}, {count(len(b.Garden.Plants()), "plants to grow"), of("chives")}, {b.many(place, "places"), b.miniWorld},
		{count(len(b.Almanac.Recipes.All()), "recipes"), of("mortar")}, {count(len(b.Almanac.Moments.All()), "moments"), of("place-akrotiri-prehistoric-city")}, {"any two side by side", over(b.pages.Picture("rosemary"), b.pages.Picture("thyme"))}, {"7 tools", fourTools}, {"yours to write", someJars},
	} {
		f.Tiles = append(f.Tiles, leaves.Tile{Name: subjects[i], Count: d.count, Draw: d.draw})
	}
	return f
}

// dayOf is the entry of the day of one shelf.
func (b *Book) dayOf(sort string) (heading, name, under string, words []string, picture leaves.Picture, link leaves.Link) {
	ref, t := b.pages.Daily(b.today(), sort)
	heading = capital(sort) + " of the day"
	if t == nil {
		return heading, "", "", nil, leaves.Picture{}, leaves.Link{}
	}
	room, _ := b.pages.Link(ref)
	return heading, t.Name, t.Under, inBox(t.Says()), b.pages.Face(t), room.Link
}

// In the box of a thing of the day has room a sentence of so many letters, looked for among the first few that
// tell what the thing is.
const boxLetters, boxAmong = 95, 2

// inBox is the first of some sentences that has room in a box, the first of all where none has.
func inBox(of []string) []string {
	at := max(0, slices.IndexFunc(of[:min(boxAmong, len(of))], func(s string) bool { return utf8.RuneCountInString(s) <= boxLetters }))
	return of[at : at+1]
}

// miniWorld is the map with the places as red dots.
func (b *Book) miniWorld(r leaves.Room) []leaves.Mark {
	out := []leaves.Mark{b.coasts(r, everywhere, 1)}
	for _, d := range b.Dots {
		x, y := pixel(everywhere, r, d)
		out = append(out, leaves.Disc{X: x, Y: y, R: 6, Fill: red, Edge: 1})
	}
	return out
}

// fourTools are the marks of four tools: shares, a ball cut small and a scale of heat.
func fourTools(r leaves.Room) (out []leaves.Mark) {
	at := 0.0
	for i, s := range []float64{.42, .24, .16, .12, .06} {
		out = append(out, leaves.Box(at, r.H*.06, r.W*s, r.H*.3, leaves.Fill{Hue: []string{leaves.Yellow, leaves.Orange, leaves.Green, leaves.Red, leaves.Cyan}[i]}, 4))
		at += r.W * s
	}
	big := r.H * .19
	out = append(out, leaves.Disc{X: big + 4, Y: r.H * .72, R: big, Fill: yellow, Edge: 5})
	for i := range 12 {
		out = append(out, leaves.Disc{X: r.W*.46 + float64(i%4)*big*.62, Y: r.H*.58 + float64(i/4)*big*.72, R: big * .26, Fill: yellow, Edge: 3})
	}
	for i := range 5 {
		n := float64(i)
		out = append(out, leaves.Box(r.W*(.8+n*.042), r.H*(.86-.08*n), r.W*.032, r.H*(.05+.08*n), red, 3))
	}
	return out
}

// someJars are a row of jars, some fuller than others: what stands for the reader's own pages.
func someJars(r leaves.Room) (out []leaves.Mark) {
	const board, slim, apart = 8, .8, .28
	high := r.H - board
	wide := high * slim
	step := wide * (1 + apart)
	many := int(r.W / step)
	left := (r.W - step*float64(many) + wide*apart) / 2
	out = append(out, leaves.Box(0, high, r.W, board, black, 0))
	for i := range many {
		fill := herbFill
		if i%2 == 1 {
			fill = spiceFill
		}
		out = append(out, glass{x: left + step*float64(i), y: 0, w: wide, h: high}.filled(fill, levels[i%(len(levels)-1)].part, true)...)
	}
	return out
}
