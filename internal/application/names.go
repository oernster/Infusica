package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"

	"infusica/internal/domain/measured"
	"infusica/internal/domain/workings"
)

// The views of the plants with two names.
const (
	pairView     = "pair"
	changedView  = "changed"
	howNamedView = "names"
	joiner       = "+" // between the two IDs of a pair
)

func (b *Book) names(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.twoNames(), true
	case pairView:
		return b.twin(at.ID)
	case changedView:
		return b.changed(), true
	case howNamedView:
		return b.howNamed(), true
	}
	return leaves.Leaf{}, false
}

// matter is an entry as what notes are about.
func (b *Book) matter(id string) atlas.Thing {
	return atlas.Thing{Key: string(b.refTo(id)), Name: b.entry(id).Name}
}

// lands are the names of places and of peoples that the names of things begin with.
var lands = []string{
	"Ashanti", "Ceylon", "Cuban", "Imeretian", "Indian", "Indonesian", "Italian", "Javanese", "Korean", "Malabar", "Massaman", "Mexican", "Montreal", "Peruvian", "Saigon", "Siam", "Sichuan", "Svan", "Syrian", "Tahitian",
	"Tasmanian", "Thai", "Vietnamese", "West Indian",
}

// lowered is a name within a sentence; one that starts with the name of a land keeps its capital.
func lowered(t *almanac.Thing) string {
	if slices.ContainsFunc(lands, func(l string) bool { return strings.HasPrefix(t.Name, l+" ") }) {
		return t.Name
	}
	return strings.ToLower(t.Name[:1]) + t.Name[1:]
}

func (b *Book) pairNamed(p [2]string) string {
	return b.entry(p[0]).Name + " and " + lowered(b.entry(p[1]))
}

// twoNames are the plants that stand on the shelf twice (FR-030).
func (b *Book) twoNames() leaves.Leaf {
	var cards []leaves.Card
	for _, p := range b.Pairs {
		x, y := b.entry(p[0]), b.entry(p[1])
		cards = append(cards, leaves.Card{Name: b.pairNamed(p), Under: []string{b.Plants.One(p[0]).Accepted}, Draw: over(b.pages.Face(x), b.pages.Face(y)), Act: leaves.To(leaves.At(Names, pairView, p[0]+joiner+p[1]))})
	}
	const about = "One plant can stand on the shelf twice: leaf and seed, seed and its red net or two forms of one species. The Latin name under each pair is the same plant, as Kew has it."
	return leaves.Leaf{
		Title: "One plant, two names", Kind: compendium.Sourced, Credit: "Plant names: " + kew + ". " + eachOwn,
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{says(about), leaves.Grid{Cards: cards, Across: 5, Low: 300}}}}, Tall: []leaves.Block{says(about), leaves.Grid{Cards: cards, Across: 2, Low: 240}},
		Foot: []leaves.Button{way("Names Kew has changed", Names, changedView, ""), way("Herb or spice?", Herbs, ruleView, ""), way("Compare two", Compare, "", "")},
	}
}

// coriander is the pair whose leaf and seed the page tells more of.
const corianderLeaf, corianderSeed = "coriander-leaf", "coriander-seed"

// halfOf is what the page of a pair tells of one of the two.
func (b *Book) halfOf(id string) (says []string, facts [][2]string) {
	t, p := b.entry(id), b.Plants.One(id)
	facts = [][2]string{{"Part eaten", p.Part}, {"On the shelf", "a " + b.sortOf(id)}}
	if w, has := b.waterOf(id); has {
		facts = append(facts, [2]string{"Fresh for 1 g dried, by dry matter", oneTenth(w.Ratio()) + " g"})
	}
	switch id {
	case corianderLeaf:
		c := measured.One(b.Tables, "pmc5302349-t4").Cell("Decanal", "first cut")
		facts = append(facts, [2]string{"In America the leaf is", "cilantro"}, [2]string{"Decanal, in one study", leaves.Exact(c.Value) + " mg in a kg"})
	case corianderSeed:
		i := slices.IndexFunc(b.Spoons, func(s workings.Spoon) bool { return s.Food == "Coriander seed" })
		facts = append(facts, [2]string{"What it is", "the dried fruit, called a seed"}, [2]string{"A US teaspoon", leaves.With("g")(b.Spoons[i].Grams)})
	}
	return t.Says(), facts
}

const pairSays = 3

// twin is a plant with its two entries side by side (FR-031).
func (b *Book) twin(id string) (leaves.Leaf, bool) {
	i := slices.IndexFunc(b.Pairs, func(p [2]string) bool { return p[0]+joiner+p[1] == id })
	if i < 0 {
		return leaves.Leaf{}, false
	}
	p := b.Pairs[i]
	var parts []leaves.Column
	var tall []leaves.Block
	var foot []leaves.Button
	x, y := b.entry(p[0]), b.entry(p[1])
	credit := b.pages.Credit(append(slices.Clone(x.Words), y.Words...), firstOf(x, y)...) + " Plant: " + kew + "."
	shared := b.pages.Face(x).Has() && b.pages.Face(x) == b.pages.Face(y)
	if shared {
		parts = []leaves.Column{{Share: 1, Blocks: b.pages.Shot(x.Photographs[0], 380, 0, 1)}}
		tall = slices.Clone(parts[0].Blocks)
	}
	for _, half := range p {
		t := b.entry(half)
		words, rows := b.halfOf(half)
		facts := leaves.Facts{Rows: rows}
		told := []leaves.Block{leaves.Name{Name: t.Name, Under: t.Under, Px: 52}, leaves.Say{Words: words, Most: pairSays}}
		foot = append(foot, b.to("", b.refTo(half)))
		face := b.pages.Face(t)
		if !face.Has() || shared {
			parts = append(parts, leaves.Column{Share: 1, Blocks: flat(told, []leaves.Block{facts})})
			tall = append(flat(tall, told), facts)
			continue
		}
		shot := leaves.Shot{Picture: face, Low: 380, Weight: 1}
		parts = append(parts, leaves.Column{Share: 1, Blocks: flat([]leaves.Block{shot}, told, []leaves.Block{facts})})
		tall = append(tall, leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1.2, Blocks: []leaves.Block{shot}}, {Share: 1, Blocks: told}}}, facts)
	}
	if x.Name == "Coriander leaf" {
		foot[0].Label, foot[1].Label = "The leaf", "The seed"
		credit += " Oil: PMC5302349, CC BY 4.0, first cut. Weights: " + usda + "."
	}
	out := leaves.Leaf{Title: b.pairNamed(p), Kind: compendium.Sourced, Credit: credit, Wide: parts, Tall: tall, Foot: foot, Middle: way("List", Names, "", ""), Article: x.Article(), Matter: atlas.Thing{Key: "pair/" + id, Name: b.pairNamed(p)}}
	if out.Article != "" {
		out.Foot = append(out.Foot, leaves.Button{Label: compendium.ReadAbout, Act: leaves.Read()})
	}
	return out, true
}

// curry is the leaf whose changed name the page begins with.
const curry = "curry-leaf"

// changed are the plants that Kew calls by another name than most books (FR-026).
func (b *Book) changed() leaves.Leaf {
	table := leaves.Table{Heads: []string{"Kitchen name", "In most books", "At Kew"}, Shares: []float64{1, 1.25, 1.35}, Low: 78, Most: 124}
	for _, sort := range []string{herb, spice} {
		for _, t := range b.all(sort) {
			if p := b.Plants.One(t.ID); p.Renamed() {
				table.Rows = append(table.Rows, []string{t.Name, p.Asked, p.Accepted})
				table.Acts = append(table.Acts, b.pages.Act(b.refTo(t.ID)))
			}
		}
	}
	order := make([]int, len(table.Rows))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(i, j int) int { return strings.Compare(table.Rows[i][0], table.Rows[j][0]) })
	rows, acts := make([][]string, len(order)), make([]leaves.Act, len(order))
	for i, from := range order {
		rows[i], acts[i] = table.Rows[from], table.Acts[from]
	}
	table.Rows, table.Acts = rows, acts
	t, p := b.one(herb, curry), b.Plants.One(curry)
	table.Mark = t.Name
	left := []leaves.Block{leaves.Shot{Picture: b.pages.Face(t), Says: t.Name + ": " + p.Asked + " in most books, " + p.Accepted + " at Kew", Low: 380, Weight: 1},
		says("Books and shops go on with the old name long after botanists have moved a plant. Where the two differ this app shows both and finds the plant by either.")}
	return beside(leaves.Leaf{
		Title: "Names Kew has changed", Kind: compendium.Sourced, Credit: "Plant names: " + kew + ". " + b.pages.Credit(nil, t.Photographs[0]), Middle: back(Names),
		Foot: []leaves.Button{way("Two names", Names, "", ""), way("How we use the names", Names, howNamedView, "")},
	}, .8, left, []leaves.Block{table})
}

// howNamed is how the app goes about names.
func (b *Book) howNamed() leaves.Leaf {
	return both(leaves.Leaf{
		Title: "How we use the names", Kind: compendium.Sourced, Credit: "Latin names: " + kew + ". Names in other languages: Wikidata, CC0.", Middle: back(Names),
		Foot: []leaves.Button{way("Names Kew has changed", Names, changedView, ""), way("Herb or spice?", Herbs, ruleView, "")},
	}, leaves.Told{Parts: [][2]string{
		{"The English name", "An entry stands under the name that English cooks use most, as its article on Wikipedia has it. Other English names are found by Find."},
		{"The Latin name", "Under it stands the name that Kew accepts today. Where most books still have an older one, the page has both."},
		{"One Latin name, two entries", "A leaf and a seed of one plant are two things in a kitchen, so they are two entries."},
		{"Names of families", "Families are given as Kew has them; the short English word for one is ours: Lamiaceae is the mint family."},
		{"Other languages", "The words in other languages are those of Wikidata, in Latin letters only; nobody who speaks them has checked them for us. A word there may be of the plant and not of the part that is eaten."},
		{"Chillies and blends", "A chilli stands under the name it is sold by. One that is dried often has another name than the same fruit fresh."},
	}})
}
