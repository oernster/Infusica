package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/geography"
)

// everywhere is the world as far as plants are eaten from; trading is the part of it that the places are in.
var (
	everywhere = geography.Extent{West: -170, South: -56, East: 180, North: 74, Squeeze: 1, MostZoom: 1}
	trading    = geography.Extent{West: -120, South: -35, East: 155, North: 62, Squeeze: 1, MostZoom: 1}
)

// wildFill is a home land of a plant, takenFill one that it was taken to.
var (
	wildFill  = leaves.Fill{Hue: leaves.Green}
	takenFill = leaves.Fill{Hue: leaves.Yellow, Pattern: "up"}
)

// grown is where a plant grows, by Kew and by the sentences of its article (FR-028).
func (b *Book) grown(s shelf, id string) (leaves.Leaf, bool) {
	t, p := b.one(s.sort, id), b.Plants.One(id)
	if t == nil || !p.Mapped() {
		return leaves.Leaf{}, false
	}
	fills := map[string]leaves.Fill{}
	for _, code := range p.Brought {
		fills[code] = takenFill
	}
	for _, code := range p.Home {
		fills[code] = wildFill
	}
	draw := leaves.Draw{Low: 420, Weight: 3, What: func(r leaves.Room) []leaves.Mark {
		return []leaves.Mark{leaves.Lands{W: r.W, H: r.H, Extent: everywhere, Of: b.Outlines, Fills: fills, Edge: 1}}
	}}
	key := leaves.Key{Across: 1, Rows: []leaves.Keyed{{Fill: wildFill, Words: "a country with a part where it is wild"}, {Fill: takenFill, Words: "a country with a part it was taken to"}}}
	home := "none: people made it"
	if !p.Homeless() {
		home = p.Range
	}
	facts := leaves.Facts{Rows: [][2]string{{"Wild home (Kew)", home}, {"Areas where it is wild", figure(p.HomeAreas)}, {"Areas it was taken to", figure(p.BroughtAreas)}}}
	about := "Kew names areas, which are often parts of a country; the whole country has the colour here."
	if p.Apart > 0 {
		about += fmt.Sprintf(" %s that no country of this map holds.", numbered(p.Apart, "area lies on an island", "areas lie on islands"))
	}
	words := []leaves.Block{key, facts, leaves.Note{Words: about}}
	if len(p.Place) > 0 {
		words = append(words, bar("In the words of Wikipedia", ""), leaves.Say{Words: spoken(p.Place)})
	}
	out := beside(leaves.Leaf{
		Title: "Where " + lowered(t) + " grows", Called: "Where it grows: " + t.Name, Kind: compendium.Sourced, Credit: strings.TrimSpace("Lands: " + kew + ". " + b.pages.Credit(p.Place) + " " + outlines), Matter: b.matter(id),
		Middle: leaves.Button{Label: capital(s.sort), Act: b.pages.Act(b.refTo(id))}, Foot: []leaves.Button{b.compareWith("Compare", id), s.way("By place", regionView, "")},
	}, 1.9, []leaves.Block{draw}, words)
	return out, true
}

// spoken are the sentences of some words.
func spoken(of []cited.Words) (out []string) {
	for _, w := range of {
		out = append(out, w.Sentences...)
	}
	return out
}

// numbered is a number with the word for one or for many.
func numbered(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return count(n, many)
}

// eaten are the parts of a plant as the rule has them: what a row is called, which parts it is of and where it is on
// the drawing.
type eaten struct {
	called, at string
	parts      []string
}

var (
	herbParts = []eaten{{"leaf or leafy top", "leaf", []string{"leaf"}}, {"stem", "stem", []string{"stem"}}, {"flower: lavender alone", "flower", []string{"flower"}}}
	bulbPart  = eaten{"bulb", "", []string{"bulb"}}
	spiceEat  = []eaten{{"bud, petal, stigma", "bud", []string{"flower bud", "petal", "calyx", "stigma"}}, {"fruit, rind, cone", "fruit", []string{"fruit", "fruit pulp", "fruit rind", "peel", "cone"}}, {"seed, kernel, aril", "seed", []string{"seed", "kernel", "aril"}},
		{"bark", "bark", []string{"bark"}}, {"resin", "resin", []string{"resin"}}, {"root, rhizome", "rhizome", []string{"root", "rhizome"}}}
)

// ofParts is how many of a shelf have one of some parts eaten.
func (b *Book) ofParts(sort string, parts []string) (n int) {
	for _, t := range b.all(sort) {
		if slices.Contains(parts, b.Plants.One(t.ID).Part) {
			n++
		}
	}
	return n
}

// rule is what makes a herb and what a spice here (FR-025).
func (b *Book) rule() leaves.Leaf {
	draw := leaves.Draw{Low: 700, Weight: 1, What: func(r leaves.Room) []leaves.Mark {
		const share, high, edge, over, drop = .27, 62, 4, 90, 43
		out, at := thePlant(r.W*.3, 0, r.W*.4, r.H)
		var labels []leaves.Label
		for _, e := range herbParts {
			labels = append(labels, leaves.Label{Words: e.called + ": " + figure(b.ofParts(herb, e.parts)), To: at[e.at]})
		}
		for _, e := range spiceEat {
			labels = append(labels, leaves.Label{Words: e.called + ": " + figure(b.ofParts(spice, e.parts)), To: at[e.at], Right: true})
		}
		for i, head := range []struct {
			words string
			fill  leaves.Fill
		}{{b.many(herb, "herbs"), herbFill}, {b.many(spice, "spices"), orange}} {
			x := r.W * (1 - share) * float64(i)
			out = append(out, leaves.Box(x, 0, r.W*share, high, head.fill, edge), leaves.Text{Words: head.words, X: x + r.W*share/2, Y: drop, Px: 38, Looks: leaves.Bold, Anchor: leaves.Middle})
		}
		return append(out, leaves.Named(r, labels, over, r.H-6, r.W*.24)...)
	}}
	rules := []string{"The words are cooks' words and not botany. Here a leaf, a shoot or a green top is a herb; everything else is a spice: a seed, a fruit, a bark, a bud, a root, a resin.", "So one plant can stand in both lists, as coriander does."}
	odd := []leaves.Block{says(fmt.Sprintf("Garlic: with onion and shallot, the %d bulbs among the spices.", b.ofParts(spice, bulbPart.parts))), says("Black stone flower: a lichen, no plant at all."), says("Lemongrass: a stem, with the herbs."), says("Saffron: a stigma.")}
	surprise := bar("Where it may surprise", "")
	return leaves.Leaf{
		Title: "Herb or spice?", Kind: compendium.Schematic, Credit: "The rule is our own, by the part that is eaten. The drawing is of no one plant and not to scale.", Middle: back(Herbs),
		Wide: []leaves.Column{{Share: 2.2, Blocks: []leaves.Block{draw}}, {Share: 1, Blocks: flat([]leaves.Block{bar("A rule of our own", ""), says(rules[0]), says(rules[1]), surprise}, odd)}},
		Tall: []leaves.Block{bar("A rule of our own", ""), says(rules...), draw, surprise, pair(1, odd[:2], odd[2:])},
		Foot: []leaves.Button{way("Herbs by part", Herbs, partView, ""), way("Spices by part", Spices, partView, ""), way("What the law says", Kitchen, lawsView, "")},
	}
}
