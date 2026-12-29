package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"

	"infusica/internal/domain/plants"
)

// The views of the herbs and of the spices.
const (
	herbView   = "herb"
	spiceView  = "spice"
	sortView   = "sort"
	partView   = "part"
	familyView = "family"
	regionView = "place"
	grownView  = "grown"
	mixedView  = "blends"
	tiedView   = "all"
	ruleView   = "rule"
)

// shelf is what tells the two shelves apart.
type shelf struct {
	of         leaves.Subject
	sort, many string
}

var shelves = []shelf{{Herbs, herb, "herbs"}, {Spices, spice, "spices"}}

func (s shelf) way(label, view, id string) leaves.Button { return way(label, s.of, view, id) }

// kept are the entries of a shelf by their names.
func (b *Book) kept(sort string) []*almanac.Thing { return slices.Clone(b.inOrder[sort]) }

// byName, byPart and byFamily are the ways a shelf is sorted.
const (
	byName   = "By name"
	byPart   = "By part eaten"
	byFamily = "By family"
	byPlace  = "By place"
)

func (b *Book) shelf(s shelf, at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.cards(s, at.From), true
	case sortView:
		return compendium.List{Title: "Sort the " + s.many, Credit: "Families and wild homes: " + kew + ".", Middle: back(s.of), Rows: []leaves.Item{
			{Name: byName, Line: "with their photographs", Act: leaves.To(opened(s.of))}, {Name: byPart, Line: "leaf, seed, root and the rest", Act: leaves.To(leaves.At(s.of, partView, ""))},
			{Name: byFamily, Line: "how many are of each family of plants", Act: leaves.To(leaves.At(s.of, familyView, ""))}, {Name: byPlace, Line: "where the plant grows wild, in the words of Kew", Act: leaves.To(leaves.At(s.of, regionView, ""))},
		}}.Leaf(0), true
	case partView:
		return b.sorted(s, at.From, capital(s.many)+" by part", byPart, func(p plants.Plant) string { return p.Part }), true
	case regionView:
		return b.sorted(s, at.From, capital(s.many)+" by place", byPlace, func(p plants.Plant) string {
			switch {
			case p.Asked == "":
				return notKnown
			case p.Homeless():
				return "no wild home"
			}
			return shorter(p.Range)
		}), true
	case familyView:
		return b.families(s), true
	case s.sort:
		return b.single(s, at.ID)
	case grownView:
		return b.grown(s, at.ID)
	case mixedView:
		return b.goesInto(s, at.ID, at.From)
	case tiedView:
		return b.tied(s, at.ID, at.From)
	case ruleView:
		return b.rule(), s.sort == herb
	}
	return leaves.Leaf{}, false
}

const cardsShown = 12

// cards are the photographs of a shelf by name (FR-020).
func (b *Book) cards(s shelf, from int) leaves.Leaf {
	all, last := b.pictured(b.kept(s.sort))
	part := leaves.PartOf(len(all), cardsShown, from)
	here := all[part.From:part.To]
	var cards []leaves.Card
	for _, t := range here {
		cards = append(cards, b.card(s.sort, t, t.Under))
	}
	over := bar(fmt.Sprintf("%d %s by name, %s", len(all), s.many, last), here[0].Name+" to "+here[len(here)-1].Name)
	return leaves.Leaf{
		Title: subjects[s.of-1], Kind: compendium.Sourced, Credit: eachOwn, Listing: leaves.Listing{Rows: len(all), Wide: cardsShown, Tall: cardsShown},
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{over, leaves.Grid{Cards: cards, Across: 4, Low: 270, Most: cardMost}}}}, Tall: []leaves.Block{over, leaves.Grid{Cards: cards, Across: 3, Low: 350, Most: cardMost}},
		Foot: []leaves.Button{s.way("Sort", sortView, ""), s.way(byPart, partView, ""), s.way(byFamily, familyView, "")},
	}
}

// card is a thing with its photograph; one that has none says so.
func (b *Book) card(sort string, t *almanac.Thing, under ...string) leaves.Card {
	c := leaves.Card{Name: t.Name, Picture: b.pages.Face(t), Under: under, Act: b.pages.Act(told.Ref(sort + "/" + t.ID))}
	return orNone(c)
}

// orNone says on a card without a photograph that there is none.
func orNone(c leaves.Card) leaves.Card {
	if !c.Picture.Has() {
		c.Says = []string{noPhotograph}
	}
	return c
}

// pictured are some things with those that have a photograph first, each half in the order it was in; last says so of the
// others in a few words and is empty where there are none.
func (b *Book) pictured(of []*almanac.Thing) (all []*almanac.Thing, last string) {
	var without []*almanac.Thing
	for _, t := range of {
		if b.pages.Face(t).Has() {
			all = append(all, t)
		} else {
			without = append(without, t)
		}
	}
	if len(without) > 0 {
		last = fmt.Sprintf("%d without a photograph last", len(without))
	}
	return append(all, without...), last
}

// cardMost is how high a photograph of a page of cards may be, however few they are.
const cardMost = 420

// shorter is a wild home that a row of a list has room for: without what stands in brackets, then without its last parts,
// which it says are left out. The page of the plant has it whole.
func shorter(home string) string {
	const room, more = 48, " and more"
	for {
		from, to := strings.Index(home, " ("), strings.Index(home, ")")
		if from < 0 || to < from {
			break
		}
		home = home[:from] + home[to+1:]
	}
	if utf8.RuneCountInString(home) <= room {
		return home
	}
	for utf8.RuneCountInString(home) > room-len(more) {
		at := max(strings.LastIndex(home, ", "), strings.LastIndex(home, " and "), strings.LastIndex(home, " to "))
		home = home[:at]
	}
	return home + more
}

// deepRows is how many rows with two lines under their name a portrait page has.
const deepRows = 12

// sorted is a shelf as rows, sorted by what of says of each and by name within that.
func (b *Book) sorted(s shelf, from int, title, by string, of func(plants.Plant) string) leaves.Leaf {
	all := b.kept(s.sort)
	slices.SortStableFunc(all, func(x, y *almanac.Thing) int {
		return cmp.Compare(strings.ToLower(of(b.Plants.One(x.ID))), strings.ToLower(of(b.Plants.One(y.ID))))
	})
	l := compendium.List{Title: title, Credit: "Names, families and wild homes of the plants: " + kew + ".", Middle: back(s.of), Wide: 14, Tall: deepRows}
	for i, other := range []struct{ label, view string }{{byName, ""}, {byPart, partView}, {byFamily, familyView}, {byPlace, regionView}} {
		if other.label != by && i > 0 || i == 0 {
			l.Foot = append(l.Foot, s.way(other.label, other.view, ""))
		}
	}
	for _, t := range all {
		l.Rows = append(l.Rows, leaves.Item{Name: t.Name, Under: t.Under, Line: capital(of(b.Plants.One(t.ID))), Picture: b.pages.Face(t), Act: b.pages.Act(told.Ref(s.sort + "/" + t.ID))})
	}
	return l.Leaf(from)
}

// familyWord is what a family is called in English.
var familyWord = map[string]string{
	"Lamiaceae": "mint", "Zingiberaceae": "ginger", "Apiaceae": "celery", "Asteraceae": "daisy", "Piperaceae": "pepper", "Myrtaceae": "myrtle", "Lauraceae": "laurel", "Rutaceae": "citrus",
	"Fabaceae": "pea", "Amaryllidaceae": "onion", "Brassicaceae": "cabbage", "Anacardiaceae": "cashew",
}

// families are the families that have the most, herbs to the left and spices to the right (FR-021).
func (b *Book) families(s shelf) leaves.Leaf {
	isHerb := func(id string) bool { return b.one(herb, id) != nil }
	var shown []plants.Family
	of := map[string]plants.Family{}
	all := b.Plants.Families(isHerb)
	for _, f := range all {
		of[f.Name] = f
		if familyWord[f.Name] != "" {
			shown = append(shown, f)
		}
	}
	herbs, spices := len(b.all(herb)), len(b.all(spice))
	draw := func(r leaves.Room) (out []leaves.Mark) {
		const name, top, tail, apart, edge = 330.0, 54.0, 70.0, 14.0, 3
		high := 1
		for _, f := range shown {
			high = max(high, f.Herbs, f.Spices)
		}
		mid, each, step := r.W/2, (r.W-name)/2-tail, (r.H-top)/float64(len(shown))
		out = append(out, leaves.Text{Words: count(herbs, "herbs"), X: mid - name/2, Y: 36, Px: 40, Looks: leaves.Bold, Anchor: leaves.End}, leaves.Text{Words: count(spices, "spices"), X: mid + name/2, Y: 36, Px: 40, Looks: leaves.Bold})
		for i, f := range shown {
			y := top + step*float64(i)
			long := func(n int) float64 { return each * float64(n) / float64(high) }
			left, right := mid-name/2, mid+name/2
			if f.Herbs > 0 {
				out = append(out, leaves.Box(left-long(f.Herbs), y+8, long(f.Herbs), step-16, herbFill, edge))
			}
			if f.Spices > 0 {
				out = append(out, leaves.Box(right, y+8, long(f.Spices), step-16, spiceFill, edge))
			}
			out = append(out, leaves.Text{Words: figure(f.Herbs), X: left - long(f.Herbs) - apart, Y: y + step/2 + apart, Px: 38, Looks: leaves.Bold, Anchor: leaves.End},
				leaves.Text{Words: figure(f.Spices), X: right + long(f.Spices) + apart, Y: y + step/2 + apart, Px: 38, Looks: leaves.Bold},
				leaves.Text{Words: familyWord[f.Name], X: mid, Y: y + step/2 - 2, Px: 38, Looks: leaves.Bold, Anchor: leaves.Middle}, leaves.Text{Words: f.Name, X: mid, Y: y + step/2 + 30, Px: leastPx, Looks: leaves.Slanted, Anchor: leaves.Middle})
		}
		return out
	}
	mint, ginger, celery := of["Lamiaceae"], of["Zingiberaceae"], of["Apiaceae"]
	first := fmt.Sprintf("Of %d herbs %d are of the mint family; not one of our spices is. Of the spices %d are of the ginger family; not one herb is.", herbs, mint.Herbs, ginger.Spices)
	second := fmt.Sprintf("The celery family feeds both shelves: %d by its leaves, %d by its small dry fruits or its gum.", celery.Herbs, celery.Spices)
	shot := func(sort, id, says string, low int) leaves.Block {
		return leaves.Shot{Picture: b.pages.Face(b.one(sort, id)), Says: says, Low: low, Weight: 1}
	}
	rosemary, turmeric := "Rosemary, of the mint family", "Turmeric, of the ginger family"
	return leaves.Leaf{
		Title: "Sorted by family", Kind: compendium.Sourced, Credit: fmt.Sprintf("Families: %s. Another %d families are not drawn here. %s", kew, len(all)-len(shown), eachOwn), Middle: back(s.of),
		Wide: []leaves.Column{{Share: 2.3, Blocks: []leaves.Block{leaves.Draw{What: draw, Low: 800, Weight: 1}}},
			{Share: 1, Blocks: []leaves.Block{says(first), shot(herb, "rosemary", rosemary, 240), says(second), shot(spice, "turmeric", turmeric, 200)}}},
		Tall: []leaves.Block{says(first, second), leaves.Draw{What: draw, Low: 900, Weight: 3}, pair(1, []leaves.Block{shot(herb, "rosemary", rosemary, 240)}, []leaves.Block{shot(spice, "turmeric", turmeric, 240)})},
		Foot: []leaves.Button{s.way(byName, "", ""), s.way(byPart, partView, ""), s.way(byPlace, regionView, "")},
	}
}
