package application

import (
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"

	"infusica/internal/domain/workings"
)

// The views of the tools, with the pages on which a tool is given another thing.
const (
	sharesView  = "shares"
	blendsView  = "shares-of"
	ownView     = "own-shares"
	weighView   = "own-weights"
	partOfView  = "own-part"
	freshView   = "fresh"
	spoonView   = "spoon"
	spoonsView  = "spoon-of"
	grindView   = "grind"
	unitsView   = "units"
	samplesView = "units-of"
	hotmixView  = "hot-with-mild"
	hotterView  = "hot-of"
	waterView   = "oil-and-water"
	solvedView  = "oil-of"
)

// notGrown stands under a recipe made more or less.
const notGrown = "The amounts alone grow. The time and the heat do not grow with them; nor does the tin."

// mostGrams is the most that a mass is set to.
const mostGrams = 10_000

// The steps of a dial that goes by tenths and by hundredths.
const (
	tenths     = 10
	hundredths = 100
)

var toolsBack = leaves.Button{Label: "Tools", Act: leaves.To(opened(Laboratory))}

func (b *Book) toolsRack(r dials.Rack) {
	b.sharesRack(r)
	b.kitchenRack(r)
	b.heatRack(r)
	b.waterRack(r)
}

// toolsSettled puts right the dials that depend on the one turned.
func toolsSettled(r dials.Rack, s dials.Set, turned string) dials.Set {
	if turned == wholeDial || turned == groundDial {
		return groundSettled(r, s, turned)
	}
	return s
}

func (b *Book) laboratory(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.toolDoors(), true
	case sharesView:
		return b.byWeight(d), true
	case blendsView:
		return b.weighedBlends(), true
	case ownView:
		return b.ownShares(d), true
	case weighView:
		return b.ownWeights(d), true
	case partOfView:
		return b.partOf(at, d)
	case freshView:
		return b.freshForDried(d), true
	case spoonView:
		return b.spoonful(d), true
	case spoonsView:
		return b.spoonList(at.From), true
	case grindView:
		return b.grind(d), true
	case unitsView:
		return b.units(d), true
	case samplesView:
		return b.unitSamples(), true
	case hotmixView:
		return b.hotWithMild(d), true
	case hotterView:
		return b.hotter(at.From), true
	case waterView:
		return b.oilAndWater(d), true
	case solvedView:
		return b.solvable(at.From), true
	}
	return b.lab.Leaf(at, d)
}

// again is the button that puts a tool back to its first start.
func again(names ...string) leaves.Button {
	return leaves.Button{Label: compendium.StartAgain, Act: leaves.Reset(names...)}
}

// toolDoors are the seven tools (FR-085).
func (b *Book) toolDoors() leaves.Leaf {
	first := b.amountsOf(firstBlend)
	grid := leaves.Grid{Low: 330}
	shares := make([]float64, len(first.Rows))
	for i, l := range first.Rows {
		shares[i] = l.Share
	}
	for _, t := range []struct {
		name, under, view string
		draw              leaves.Drawing
	}{
		{"A blend by weight", "shares, any total", sharesView, inside(strip(shares), .06, .28)}, {"Fresh for dried", "by the water in each", freshView, b.smallBars}, {"Spoons and grams", "a spoon of what?", spoonView, b.pages.Beside("spoons")},
		{"Grind and surface", "one ball into a thousand", grindView, smallBalls}, {"Heat units", "from three molecules", unitsView, inside(threeHeats([3]float64{42, 50, 8}), .06, .28)},
		{"Hot with mild", "a hundred grains", hotmixView, inside(grains([3]int{90, 10, 0}), .06, .06)}, {"Oil and water", "where a smell settles", waterView, smallPan},
	} {
		grid.Cards = append(grid.Cards, leaves.Card{Name: t.name, Under: []string{t.under}, Draw: t.draw, Act: leaves.To(leaves.At(Laboratory, t.view, ""))})
	}
	wide, tall := grid, grid
	wide.Across, tall.Across = 4, 2
	say := says(count(len(grid.Cards), "tools. Each shows its formula, what it takes for granted and what it refuses to work out."))
	return leaves.Leaf{
		Title: subjects[Laboratory-1], Kind: compendium.WorkedOut, Credit: "Each tool names its source on its own page.",
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{say, wide}}}, Tall: []leaves.Block{say, tall},
		Foot: []leaves.Button{way("A recipe, more or less", Laboratory, compendium.TimesView, "")},
	}
}

func (b *Book) smallBars(r leaves.Room) (out []leaves.Mark) {
	const most = 12.5
	of := b.byRatio()
	for i := range 4 {
		w := of[i*2]
		out = append(out, leaves.Box(r.W*.1, r.H*(.06+.23*float64(i)), r.W*.8*w.Ratio()/most, r.H*.17, herbFill, 4))
	}
	return out
}

func smallBalls(r leaves.Room) []leaves.Mark {
	const across = 5
	big := min(r.H*.4, r.W*.2)
	out := []leaves.Mark{leaves.Disc{X: r.W * .26, Y: r.H / 2, R: big, Fill: yellow, Edge: 4}}
	step := 2 * big / across
	for i := range across * across {
		out = append(out, leaves.Disc{X: r.W*.74 - big + step*(float64(i%across)+.5), Y: r.H/2 - big + step*(float64(i/across)+.5), R: step * .47, Fill: yellow, Edge: 3})
	}
	return out
}

func smallPan(r leaves.Room) []leaves.Mark {
	out := []leaves.Mark{leaves.Box(r.W*.16, r.H*.1, r.W*.68, r.H*.28, yellow, 4), leaves.Box(r.W*.16, r.H*.38, r.W*.68, r.H*.52, waterFill, 4)}
	for _, p := range [][2]float64{{.3, .2}, {.45, .28}, {.6, .18}, {.72, .29}, {.4, .65}} {
		out = append(out, leaves.Disc{X: r.W * p[0], Y: r.H * p[1], R: 9, Fill: red, Edge: 3})
	}
	return out
}

// spread are so many places of a hundred, thrown the same way each time.
func spread(many int) map[int]bool {
	const all, step = 100, 37 // a prime that a hundred cannot be divided by: the walk meets each place once
	out := map[int]bool{}
	for i := range min(many, all) {
		out[(i*step+11)%all] = true
	}
	return out
}

// shared are recipes with the share of each part worked out from its weight, where every part has one.
func shared(of []weights) []weights {
	out := slices.Clone(of)
	for i, a := range out {
		if !a.Whole {
			continue
		}
		grams := make([]float64, len(a.Rows))
		for k, l := range a.Rows {
			grams[k] = l.Grams
		}
		shares, _ := workings.Shares(grams) // each has a weight
		out[i].Rows = slices.Clone(a.Rows)
		for k, s := range shares {
			out[i].Rows[k].Share = s
		}
	}
	return out
}

// weighed are the recipes of blends whose parts all have a weight.
func (b *Book) weighed() (out []weights) {
	for _, a := range b.Amounts {
		if a.Whole {
			out = append(out, a)
		}
	}
	return out
}

func placeOfBlend(of []weights, id string) int {
	return slices.IndexFunc(of, func(a weights) bool { return a.Recipe == id })
}
