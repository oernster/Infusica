package application

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/cited"

	"infusica/internal/domain/growing"
)

// The views of the garden.
const (
	workView   = "work"
	worksView  = "works"
	plantsView = "plants"
	bedView    = "bed"
	seedsView  = "seeds"
)

// Whose the words of the garden are, by what the data calls the books.
const (
	usdaBook  = "Lowman and Birdseye, Savory Herbs, USDA, 1946"
	kainsBook = "M. G. Kains, Culinary Herbs, 1912"
	bothBooks = usdaBook + "; " + kainsBook + "; both public domain in the United States."
)

func (b *Book) garden(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.heights(), true
	case plantsView:
		return b.bedList(at.From), true
	case bedView:
		return b.inTheGround(at.ID)
	case seedsView:
		return b.ounces(), true
	case worksView:
		return b.list("Gathering and drying", growth, b.all(growth), at.From, back(Garden)), true
	case workView:
		out, has := b.thing(growth, at.ID, b.all(growth), nil)
		if has {
			t := b.one(growth, at.ID)
			if len(cited.Sources(t.Words)) > 1 { // the books name their terms once
				out.Credit = strings.TrimSpace("Words: " + bothBooks + " " + b.pages.Credit(nil, t.Photographs[:min(mostShots, len(t.Photographs))]...))
			}
		}
		return out, has
	}
	return leaves.Leaf{}, false
}

// standing is a plant at the height a book gives it.
type standing struct {
	name, said  string
	least, most float64
}

// stands are the plants with a height, the lowest first. Two savories of one height stand as one.
func (b *Book) stands() (out []standing, many int) {
	for _, bed := range b.Garden.Beds {
		least, most, known := growing.Tall(bed.Height)
		if !known {
			continue
		}
		many++
		s := standing{name: capital(strings.TrimPrefix(bed.Name, "Sweet ")), said: heightSaid(bed.Height), least: least, most: most}
		if i := slices.IndexFunc(out, func(o standing) bool {
			return strings.HasSuffix(o.name, " savory") && strings.HasSuffix(s.name, " savory") && o.said == s.said
		}); i >= 0 {
			out[i].name = "Savory, two kinds"
			continue
		}
		out = append(out, s)
	}
	slices.SortStableFunc(out, func(x, y standing) int {
		return cmp.Or(cmp.Compare(x.most, y.most), cmp.Compare(x.least, y.least), cmp.Compare(x.name, y.name))
	})
	return out, many
}

// heightSaid is a height without what the book says around it.
func heightSaid(s string) string {
	s = strings.TrimPrefix(s, "about ")
	s, _, _ = strings.Cut(s, " in ")
	s, _, _ = strings.Cut(s, " by ")
	return strings.NewReplacer("a foot", "1 ft", " feet", " ft", " foot", " ft", " inches", " in").Replace(s)
}

// theHeights are the plants side by side to one scale; a narrow page has them in two rows, the upper one with a scale
// of its own.
func theHeights(of []standing) leaves.Drawing {
	const inOne, apart, upper, upperTop, top = 1600, 30, .42, 75, 200
	return func(r leaves.Room) []leaves.Mark {
		if r.W > inOne {
			return plantsAt(of, top)(r)
		}
		half := (len(of) + 1) / 2
		one, two := r, r
		one.H = (r.H - apart) * upper
		two.H = r.H - apart - one.H
		return append(plantsAt(of[:half], upperTop)(one), leaves.Shifted(plantsAt(of[half:], top)(two), 0, one.H+apart)...)
	}
}

// plantsAt are some plants in a row over a scale up to top centimetres.
func plantsAt(of []standing, top float64) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const left, under, over, large, step, small, spread = 118.0, 96.0, 40.0, 100, 50.0, 25.0, 5.0
		base := r.H - under
		at := func(cm float64) float64 { return base - (base-over)*cm/top }
		each := step
		if top <= large {
			each = small
		}
		for cm := 0.0; cm <= top; cm += each {
			ink, wide, says := leaves.Grey, 2.0, figure(int(cm))+" cm"
			if cm == 0 {
				ink, wide, says = "", 5, "0"
			}
			out = append(out, leaves.Line(left, at(cm), r.W, at(cm), wide, ink), leaves.Text{Words: says, X: left - 14, Y: at(cm) + 11, Px: leastPx, Anchor: leaves.End})
		}
		wide := (r.W - left) / float64(len(of))
		free, last := 0.0, 0.0 // where the height said before ends and how high it stands
		for i, s := range of {
			x := left + wide*(float64(i)+.5)
			out = append(out, herbAt(x, base, base-at(s.most), wide*.4)...)
			if s.most-s.least > spread {
				out = append(out, leaves.Line(x-wide*.36, at(s.least), x+wide*.36, at(s.least), 4, ""))
			}
			y, half := at(s.most)-14, r.Width(s.said, leastPx, leaves.Bold)/2
			if x-half < free && math.Abs(y-last) < leastPx+4 {
				y = last - leastPx - 6
			}
			free, last = x+half+8, y
			out = append(out, leaves.Text{Words: s.said, X: x, Y: y, Px: leastPx, Looks: leaves.Bold, Anchor: leaves.Middle, Halo: true})
			for n, row := range r.Broken(s.name, leastPx, leaves.Plain, wide-4) {
				out = append(out, leaves.Text{Words: row, X: x, Y: base + 40 + 36*float64(n), Px: leastPx, Anchor: leaves.Middle})
			}
		}
		return out
	}
}

// herbAt is a stem with leaves, alike for all: only its height is the plant's own.
func herbAt(x, base, long, half float64) []leaves.Mark {
	const pair, narrow, tip, slope = 62, .34, 26, 28
	out := []leaves.Mark{leaves.Line(x, base, x, base-long, 7, "")}
	n := max(2, int(long/pair))
	for i := range n {
		y, size := base-long*(float64(i)+.55)/float64(n), half*(1-.45*float64(i)/float64(n))
		for _, turn := range []float64{-slope, 180 + slope} {
			out = append(out, leafAt(x, y, size, size*narrow, turn, herbFill, false)...)
		}
	}
	return append(out, leafAt(x, base-long+tip, tip+8, 12, -90, herbFill, false)...)
}

// heights is the page that the garden opens on (FR-057).
func (b *Book) heights() leaves.Leaf {
	of, many := b.stands()
	say := fmt.Sprintf("%d herbs at the height that one old book gives them; a bar across a stem is its lesser figure. All are drawn alike: only the height is a plant's own.", many)
	plants := len(b.Garden.Plants())
	more := says(fmt.Sprintf("Two American books, 1912 and 1946, tell how %d plants of this app are grown. Their months are for the United States.", plants))
	return leaves.Leaf{
		Title: "The garden", Kind: compendium.Sourced, Credit: "Heights: " + usdaBook + ", public domain. Centimetres are worked out from feet and inches.",
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Draw{What: theHeights(of), Low: 700, Weight: 1}, pair(1, []leaves.Block{says(say)}, []leaves.Block{more})}}},
		Tall: []leaves.Block{leaves.Draw{What: theHeights(of), Low: 1000, Weight: 1}, says(say + " The upper row has a scale of its own."), more},
		Foot: []leaves.Button{way(fmt.Sprintf("The %d plants", plants), Garden, plantsView, ""), way("Seeds in an ounce", Garden, seedsView, ""), way("Gathering and drying", Garden, worksView, "")},
	}
}

func (b *Book) bedList(from int) leaves.Leaf {
	l := compendium.List{Title: "Plants of the garden", Credit: bothBooks, Middle: back(Garden)}
	for _, id := range b.Garden.Plants() {
		t := b.entry(id)
		var years []string
		for _, bed := range b.Garden.Of(id) {
			years = append(years, yearOf(bed))
		}
		l.Rows = append(l.Rows, leaves.Item{Name: t.Name, End: leaves.Joined(years), Picture: b.pages.Face(t), Act: leaves.To(leaves.At(Garden, bedView, id))})
	}
	return l.Leaf(from)
}

// yearOf is the year of the book of a bed, the last word of its name.
func yearOf(bed growing.Bed) string { return bed.Book[strings.LastIndex(bed.Book, " ")+1:] }

// bedEntries are the pages of the ground, for Find.
func (b *Book) bedEntries() (out []leaves.Entry) {
	for _, id := range b.Garden.Plants() {
		out = append(out, leaves.Entry{Name: b.groundTitle(id), Under: "a page of " + subjects[Garden-1], Link: leaves.At(Garden, bedView, id)})
	}
	return out
}

func (b *Book) groundTitle(id string) string { return b.entry(id).Name + " in the ground" }

var soil = leaves.Fill{Hue: leaves.Orange, Pattern: "dots"}

// The width of the ground drawn in centimetres; how wide the room for it is near enough, in landscape and in portrait.
const (
	bedWide, bedNear   = 390, 245
	bedRoom, bedNarrow = 1020, 840
)

// twoRows is how high a drawing of a bed has to be to show two of its rows.
func twoRows(rows, room, wide float64) int {
	const around, foot, least, most = 24, 72, 330, 540
	return int(max(least, min(most, foot+(rows+around)*room/wide)))
}

// theBed is a bed from above, to scale: its rows with a plant or a seed at each of its places.
func theBed(rows, apart, seeds, wide float64) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const edge, foot, inside, first, plant, narrow, rule = 5.0, 60.0, 14.0, 12.0, 9.0, 3.2, 50.0
		s := (r.W - edge - edge) / wide
		out = append(out, leaves.Box(0, 0, r.W, r.H-foot, soil, 4))
		air := 3 * s
		if apart > 0 {
			air = (plant + 1) * s
		}
		for y := s * first; y <= r.H-foot-air; y += s * rows {
			out = append(out, leaves.Line(inside, y, r.W-inside, y, 16, leaves.White), leaves.Line(inside, y, r.W-inside, y, 3, ""))
			switch {
			case apart > 0:
				for x := inside + s*apart*.3; x < r.W-s*(plant+2); x += s * apart {
					for turn := 0.0; turn < 360; turn += 60 {
						out = append(out, leafAt(x, y, s*plant, s*narrow, turn, herbFill, false)...)
					}
				}
			case seeds > 0:
				for x := inside + s*3; x < r.W-inside-10; x += s * growing.Foot / seeds {
					out = append(out, leaves.Disc{X: x, Y: y, R: 8, Fill: yellow, Edge: 3})
				}
			}
		}
		each := "each line is a row"
		if apart > 0 {
			each = "each star is a plant"
		} else if seeds > 0 {
			each = "each dot is a seed"
		}
		y := r.H - 30
		return append(out, leaves.Line(inside, y, inside+s*rule, y, 6, ""), leaves.Text{Words: "50 cm; " + each, X: inside + s*rule + 12, Y: y + 12, Px: leastPx})
	}
}

// inCM is a length as a book prints it with the same in centimetres.
func inCM(printed string, cm []float64) string {
	if len(cm) == 0 {
		return printed
	}
	near := func(v float64) string {
		const large = 10 // from here on to a whole centimetre, as near as a book's inches are
		if v >= large {
			v = math.Round(v)
		}
		return leaves.Num(v)
	}
	from, to := near(cm[0]), near(cm[len(cm)-1])
	if from == to {
		return fmt.Sprintf("%s (%s cm)", printed, from)
	}
	return fmt.Sprintf("%s (%s to %s cm)", printed, from, to)
}

func bedFacts(bed growing.Bed) leaves.Facts {
	var out [][2]string
	for _, f := range [][2]string{
		{"Life", bed.Life}, {"Start", bed.Start}, {"Rows apart", inCM(bed.Rows, bed.RowsCM)}, {"Plants apart", inCM(bed.Apart, bed.ApartCM)}, {"Seeds to a foot", bed.SeedsPerFoot}, {"Deep", inCM(bed.Depth, bed.DepthCM)}, {"Height", bed.Height},
	} {
		if f[1] != "" {
			out = append(out, f)
		}
	}
	return leaves.Facts{Rows: out}
}

// seedsOf is the middle of what a book prints as the seeds for a foot of row; 0 for none.
func seedsOf(bed growing.Bed) float64 {
	from, to, more := strings.Cut(bed.SeedsPerFoot, " to ")
	a, known := number(from)
	if !known {
		return 0
	}
	if b, is := number(to); more && is {
		return (a + b) / 2
	}
	return a
}

// inTheGround is a plant as each of the books has it, one bed for each (FR-058).
func (b *Book) inTheGround(id string) (leaves.Leaf, bool) {
	beds := b.Garden.Of(id)
	if len(beds) == 0 {
		return leaves.Leaf{}, false
	}
	t, all := b.entry(id), b.Garden.Plants()
	next := all[(slices.Index(all, id)+1)%len(all)]
	out := leaves.Leaf{
		Title: b.groundTitle(id), Kind: compendium.Sourced, Middle: way("List", Garden, plantsView, ""), Matter: b.matter(id), Credit: bothBooks,
		Foot: []leaves.Button{b.to(t.Name, b.refTo(id)), way("Seeds in an ounce", Garden, seedsView, ""), way("Next plant", Garden, bedView, next)},
	}
	if len(beds) == 1 {
		out.Credit = map[string]string{"1946": usdaBook, "1912": kainsBook}[yearOf(beds[0])] + ", public domain in the United States."
	}
	drawn := false
	for _, bed := range beds {
		rows, spaced := growing.Middle(bed.RowsCM)
		apart, set := growing.Middle(bed.ApartCM)
		how := "sown in place"
		if set {
			how = "plants set apart"
		}
		head := bar("The book of "+yearOf(bed), how)
		facts, words := bedFacts(bed), says(spoken(bed.Words)...)
		if !spaced {
			note := leaves.Note{Words: "No bed is drawn: this book gives no distance between its rows."}
			out.Wide = append(out.Wide, leaves.Column{Share: 1, Blocks: []leaves.Block{head, facts, words, note}})
			out.Tall = append(out.Tall, head, facts, words, note)
			continue
		}
		drawn = true
		draw := leaves.Draw{What: theBed(rows, apart, seedsOf(bed), bedWide), Low: twoRows(rows, bedRoom, bedWide), Most: 640, Weight: 1}
		narrow := draw
		narrow.What, narrow.Low = theBed(rows, apart, seedsOf(bed), bedNear), twoRows(rows, bedNarrow, bedNear)
		out.Wide = append(out.Wide, leaves.Column{Share: 1, Blocks: []leaves.Block{head, draw, facts, words}})
		out.Tall = append(out.Tall, head, leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1.2, Blocks: []leaves.Block{narrow}}, {Share: 1, Blocks: []leaves.Block{facts}}}}, words)
	}
	if drawn {
		out.Credit += " Beds drawn to one scale, from above."
	}
	return out, true
}
