package application

import (
	"slices"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"
)

// family is a branch of the sprig with the words that are its leaves. The list is the app's own.
type family struct {
	name  string
	words []string
}

var families = []family{
	{"Fresh", []string{"minty", "lemony", "grassy"}}, {"Flowery", []string{"rose", "lavender", "hay"}},
	{"Sweet", []string{"aniseed", "vanilla", "honey"}}, {"Warm", []string{"woody", "nutty", "toasted"}},
	{"Resinous", []string{"pine", "camphor", "smoky"}}, {"Earthy", []string{"mossy", "mushroom", "dusty"}},
	{"Sharp", []string{"sour", "bitter", "onion"}}, {"Felt", []string{"hot", "cooling", "numbing"}},
}

// chosen are the words of the family among some.
func (f family) chosen(marks []string) (out []string) {
	for _, w := range f.words {
		if slices.Contains(marks, w) {
			out = append(out, w)
		}
	}
	return out
}

// sprig is a stem with a branch for each family and on it a leaf for each of its words: a leaf is filled once its word is
// chosen, so that a tasting has a sprig of its own (FR-103).
func sprig(marks []string, px int) leaves.Drawing {
	const (
		each              = 2 // branches at a height, one to each side
		twig, long, wide  = .27, .115, .034
		longMost          = 118
		rise, lean        = .26, 34 // how far a branch climbs, of the room it has; how far its leaves lean
		stem, twigEdge    = 8, 5
		away, down, under = 18, 6, 40
	)
	return func(r leaves.Room) (out []leaves.Mark) {
		deep := r.H / float64(len(families)/each)
		mid, leaf, named := r.W/2, min(r.W*long, longMost, deep*.62), 0.0
		for _, f := range families {
			named = max(named, r.Width(f.name, px, leaves.Bold))
		}
		reach := min(r.W*twig, mid-named-away-leaf*.9)
		out = append(out, leaves.Line(mid, deep*.3, mid, r.H, stem, ""))
		for i, f := range families {
			side, turn := 1.0, 0.0
			anchor := leaves.Start
			if i%each == 0 {
				side, turn, anchor = -1, 180, leaves.End
			}
			foot := deep*float64(i/each) + deep*.82
			climb := deep * rise
			out = append(out, leaves.Line(mid, foot, mid+side*reach, foot-climb, twigEdge, ""))
			have := f.chosen(marks)
			for k, w := range f.words {
				along := float64(k+1) / float64(len(f.words))
				fill := white
				if slices.Contains(have, w) {
					fill = herbFill
				}
				up := -lean * side
				if k%each == 1 { // the middle one hangs
					up = lean * side
				}
				out = append(out, leafAt(mid+side*reach*along*.96, foot-climb*along, leaf, leaf*wide/long, turn+up, fill, true)...)
			}
			x := mid + side*(reach+leaf*.9+away)
			name := leaves.Text{Words: f.name, X: x, Y: foot - climb - down, Px: px, Least: leastPx, Anchor: anchor}
			if len(have) > 0 {
				name.Looks = leaves.Bold
				out = append(out, leaves.Text{Words: count(len(have), "of 3"), X: x, Y: foot - climb - down + under, Px: smallPx, Anchor: anchor})
			}
			out = append(out, name)
		}
		return out
	}
}

// tasting is the page of one: how it smelled and tasted by hand and in the app's own words (FR-103).
func (b *Book) tasting(e record.Entry) leaves.Leaf {
	const nameLow, nameMost, penLow, penMost, px = 160, 190, 170, 250, 38
	sort := b.mine.SortOf(MyTasting)
	name := []leaves.Block{b.mine.Pen(e, sort.Fields[0], nameLow, nameMost)}
	var pens []leaves.Block
	for _, f := range sort.Some(smell, taste, after) {
		pens = append(pens, b.mine.Pen(e, f, penLow, penMost))
	}
	facts := []leaves.Block{leaves.Lines{Rows: b.mine.Asked(e, sort.Some(on, tastedAs)...), Low: 74, Most: 96}, b.mine.Rating(e)}
	words := "No word is chosen yet."
	if len(e.Marks) > 0 {
		words = capital(leaves.Joined(e.Marks)) + "."
	}
	ways := []leaves.Button{b.seen("Choose words", e, marksView)}
	if of, has := b.mine.Numbered(e.Refs[ofWhat]); has {
		ways = append(ways, b.seen("The "+b.mine.SortOf(of.Sort).One+" it was", of, of.Sort))
	}
	drawn := func(low int) []leaves.Block {
		return []leaves.Block{bar("In words", "one leaf for each word"), leaves.Draw{What: sprig(e.Marks, px), Low: low, Weight: 3}, says(words), leaves.See{Ways: ways}}
	}
	var foot []leaves.Button
	if len(b.mine.All(MyTasting)) > 1 {
		foot = append(foot, leaves.Button{Label: "Side by side", Act: leaves.To(b.mine.Picking(MyTasting, figure(e.No)))})
	}
	out := b.mine.Of(e, sort.Title, append(foot, b.mine.Deleting(e)...)...)
	out.Wide = []leaves.Column{{Share: 1, Blocks: flat(name, pens)}, {Share: 1, Blocks: flat(facts, drawn(420))}}
	out.Tall = flat(name, facts[:1], []leaves.Block{facts[1]}, pens[:1], []leaves.Block{pair(1, pens[1:2], pens[2:])}, drawn(420))
	return out
}

// tasteWords is the page the words for a taste and a smell are chosen on.
func (b *Book) tasteWords(e record.Entry) leaves.Leaf {
	const first, low, most, px = 220, 90, 112, 40
	here := b.mine.Link(marksView, e.No, "")
	var rows []leaves.Block
	for _, f := range families {
		of := leaves.Choices{Across: len(f.words), Family: f.name, First: first, Low: low, Most: most}
		for _, w := range f.words {
			of.Of = append(of.Of, leaves.Button{Label: w, On: slices.Contains(e.Marks, w), Act: leaves.Write(func() leaves.Link { return b.mine.Change(e.Marked(w), here) })})
		}
		rows = append(rows, of)
	}
	var foot []leaves.Button
	if len(e.Marks) > 0 {
		foot = append(foot, leaves.Button{Label: "Clear them all", Act: leaves.Write(func() leaves.Link {
			none := e
			none.Marks = nil
			return b.mine.Change(none, here)
		})})
	}
	out := b.mine.Leaf("Words for it", "Infusica's own list, no standard. Words of your own go in the boxes, by hand.", leaves.Button{}, append(foot, b.seen("Done", e, MyTasting))...)
	return beside(out, 1.1, rows, []leaves.Block{leaves.Draw{What: sprig(e.Marks, px), Low: 520, Weight: 3}, says("Tap a word and its leaf fills; tap it again to take it back. They are for smell and taste alike; the last row is what the mouth feels.")})
}

// everyTasting is the list of them all, by day or by rating.
func (b *Book) everyTasting(at leaves.Link) leaves.Leaf {
	const each = 9
	all, order, sort := b.mine.All(MyTasting), "the latest first", b.goes("Sort by rating", tastedView, bestTasting)
	if at.With == bestTasting {
		all, order, sort = diary.ByRating(all), "the best first", b.goes("Sort by day", tastedView, "")
	}
	out := b.mine.Leaf("My tastings", "", leaves.Button{}, b.begins("New tasting", MyTasting))
	if len(all) == 0 {
		return both(out, leaves.Name{Name: "No tasting yet"}, says("Begin one here or on the page of a jar or a trial."))
	}
	if len(all) > 1 {
		out.Foot = append(out.Foot, sort, leaves.Button{Label: "Side by side", Act: leaves.To(b.mine.Picking(MyTasting, ""))})
	}
	part := leaves.PartOf(len(all), each, at.From)
	out.Listing = leaves.Listing{Rows: len(all), Wide: each, Tall: each}
	return both(out, bar("Tastings, "+order, figure(len(all))), leaves.Entries{Rows: b.mine.Kept(all[part.From:part.To], taste, b.mine.Opens)})
}
