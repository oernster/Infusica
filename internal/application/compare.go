package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"

	"infusica/internal/domain/blends"
	"infusica/internal/domain/workings"
)

// The two things compared and the pages that choose them.
const (
	firstDial  = "compare.first"
	secondDial = "compare.second"
	chooseView = "choose"
	firstOne   = "rosemary"
	secondOne  = "thyme"
)

// compared are all entries by their names, in the order of the dials.
func (b *Book) compared() []*almanac.Thing { return b.either }

func placeOf(all []*almanac.Thing, id string) int {
	return slices.IndexFunc(all, func(t *almanac.Thing) bool { return t.ID == id })
}

func (b *Book) compareRack(r dials.Rack) {
	all := b.compared()
	first, second := upTo(len(all)-1), upTo(len(all)-1)
	first.First, second.First = placeOf(all, firstOne), placeOf(all, secondOne)
	r[firstDial], r[secondDial] = first, second
}

// compareWith is the way to an entry beside another one: thyme; for thyme itself it is rosemary.
func (b *Book) compareWith(label, id string) leaves.Button {
	all := b.compared()
	other := secondOne
	if id == secondOne {
		other = firstOne
	}
	return leaves.Button{Label: label, Act: leaves.To(opened(Compare), leaves.Preset{Dial: firstDial, To: placeOf(all, id)}, leaves.Preset{Dial: secondDial, To: placeOf(all, other)})}
}

func (b *Book) compare(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch {
	case at.View == "":
		return b.sideBySide(d), true
	case at.View == chooseView && (at.ID == firstDial || at.ID == secondDial):
		return b.choice(d, at), true
	case at.View == mixedView:
		return b.blendsWithBoth(at)
	}
	return leaves.Leaf{}, false
}

// told of an entry, line by line; what no source gives says so (FR-032).
func (b *Book) compareLines(id string) [][2]string {
	p := b.Plants.One(id)
	known := func(s string) string { return cmp.Or(s, notKnown) }
	water, fresh, spoon, height := notKnown, notKnown, notKnown, notKnown
	if w, has := b.waterOf(id); has {
		water, fresh = leaves.Exact(w.Fresh)+"%", oneTenth(w.Ratio())+" g"
	}
	if i := slices.IndexFunc(b.Spoons, func(s workings.Spoon) bool { return s.Of == id }); i >= 0 {
		spoon = leaves.With("g")(b.Spoons[i].Grams)
	}
	for _, bed := range b.Garden.Of(id) {
		if bed.Height != "" {
			height, _, _ = strings.Cut(bed.Height, " by")
			break
		}
	}
	home := known(p.Range)
	if p.Homeless() {
		home = "none: people made it"
	}
	return [][2]string{
		{"On the shelf", "a " + b.sortOf(id)}, {"Part eaten", p.Part}, {"Family", known(p.Family)}, {"Life", known(p.Life)}, {"Wild home (Kew)", home}, {"Water in the fresh", water}, {"Fresh for 1 g dried", fresh},
		{"A US teaspoon, dried", spoon}, {"Height", height}, {"Goes into", fmt.Sprintf("%d of our blends", len(blends.With(b.Blends, id)))},
	}
}

func (b *Book) sideBySide(d leaves.Reckoner) leaves.Leaf {
	all := b.compared()
	x, y := all[d.At(firstDial)], all[d.At(secondDial)]
	table := leaves.Table{Heads: []string{"", x.Name, y.Name}, Shares: []float64{.8, 1, 1}, Low: 50, Most: 110}
	right := b.compareLines(y.ID)
	for i, l := range b.compareLines(x.ID) {
		if l[1] != notKnown || right[i][1] != notKnown {
			table.Rows = append(table.Rows, []string{l[0], l[1], right[i][1]})
		}
	}
	n := len(blends.With(b.Blends, x.ID, y.ID))
	say := fmt.Sprintf("They meet in %d of our %d blends.", n, len(b.Blends))
	if p, q := b.Plants.One(x.ID), b.Plants.One(y.ID); p.Family != "" && p.Family == q.Family {
		say += " Both are of the family " + p.Family + "."
	}
	if x == y {
		say = "This is one thing beside itself: change the first or the second."
	}
	pictures, names, heads := leaves.Split{Weight: 1}, leaves.Split{}, leaves.Split{Weight: 1}
	for _, t := range []*almanac.Thing{x, y} {
		shown := []leaves.Block{leaves.Note{Words: noPhotograph}}
		if face := b.pages.Face(t); face.Has() {
			shown = []leaves.Block{leaves.Shot{Picture: face, Low: 210, Weight: 1}}
		}
		pictures.Parts = append(pictures.Parts, leaves.Column{Share: 1, Blocks: shown})
		name := []leaves.Block{leaves.Name{Name: t.Name, Under: t.Under, Px: 52}}
		names.Parts = append(names.Parts, leaves.Column{Share: 1, Blocks: name})
		heads.Parts = append(heads.Parts, leaves.Column{Share: 1, Blocks: shown}, leaves.Column{Share: 1.2, Blocks: name})
	}
	if x != y && b.pages.Face(x).Has() && b.pages.Face(x) == b.pages.Face(y) { // one photograph for both
		pictures.Parts, heads.Parts = pictures.Parts[:1], slices.Delete(heads.Parts, 2, 3)
	}
	ways := []leaves.Button{{Label: "About " + lowered(x), Act: b.pages.Act(b.refTo(x.ID))}}
	if x != y {
		ways = append(ways, leaves.Button{Label: "About " + lowered(y), Act: b.pages.Act(b.refTo(y.ID))})
		if n > 0 {
			ways = append(ways, way("Blends with both", Compare, mixedView, x.ID+joiner+y.ID))
		}
	}
	rest := []leaves.Block{table, says(say), leaves.See{Ways: ways}}
	return leaves.Leaf{
		Title: x.Name + " beside " + lowered(y), Kind: compendium.Sourced, Credit: strings.TrimSpace("Plants: " + kew + "; water and weights: " + usda + "; height: old books, public domain. " + eachOwn),
		Foot: []leaves.Button{way("Change the first", Compare, chooseView, firstDial), way("Change the second", Compare, chooseView, secondDial)},
		Wide: []leaves.Column{{Share: 1, Blocks: flat([]leaves.Block{heads}, rest)}}, Tall: flat([]leaves.Block{pictures, names}, rest),
	}
}

// choice is the page that one of the two is chosen on; With has only the herbs or only the spices listed.
func (b *Book) choice(d leaves.Reckoner, at leaves.Link) leaves.Leaf {
	l := compendium.List{Title: "Choose the first", Credit: "Plant names: " + kew + ".", Middle: back(Compare)}
	if at.ID == secondDial {
		l.Title = "Choose the second"
	}
	for _, o := range []struct{ label, with string }{{"All", ""}, {"Herbs", herb}, {"Spices", spice}} {
		to := leaves.At(Compare, chooseView, at.ID)
		to.With = o.with
		button := leaves.Button{Label: o.label, On: at.With == o.with}
		if !button.On {
			button.Act = leaves.To(to)
		}
		l.Foot = append(l.Foot, button)
	}
	for i, t := range b.compared() {
		sort := b.sortOf(t.ID)
		if at.With != "" && at.With != sort {
			continue
		}
		row := leaves.Item{Name: t.Name, Under: t.Under, End: sort, Act: leaves.To(opened(Compare), leaves.Preset{Dial: at.ID, To: i})}
		if i == d.At(at.ID) {
			row.End = "chosen"
		}
		l.Rows = append(l.Rows, row)
	}
	return l.Leaf(at.From)
}

// blendsWithBoth are the blends that two entries go into.
func (b *Book) blendsWithBoth(at leaves.Link) (leaves.Leaf, bool) {
	ids := strings.Split(at.ID, joiner)
	if len(ids) != 2 || b.entry(ids[0]) == nil || b.entry(ids[1]) == nil {
		return leaves.Leaf{}, false
	}
	var of []*almanac.Thing
	for _, x := range blends.With(b.Blends, ids...) {
		of = append(of, b.one(blend, x.ID))
	}
	out := b.list("Blends with both", blend, of, at.From, back(Compare), bar(b.entry(ids[0]).Name+" and "+lowered(b.entry(ids[1])), figure(len(of))))
	out.Called = "Blends with " + lowered(b.entry(ids[0])) + " and " + lowered(b.entry(ids[1]))
	return out, len(of) > 0
}
