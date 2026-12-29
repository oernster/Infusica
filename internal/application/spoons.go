package application

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"

	"infusica/internal/domain/workings"
)

// The dials of the kitchen's own tools. A Way is 1 for the other way round.
const (
	herbDial   = "fresh.herb"
	driedDial  = "fresh.dried"
	freshDial  = "fresh.fresh"
	freshWay   = "fresh.way"
	foodDial   = "spoon.food"
	spoonDial  = "spoon.spoons"
	gramsDial  = "spoon.grams"
	spoonWay   = "spoon.way"
	wholeDial  = "grind.whole"
	groundDial = "grind.ground"

	firstDried  = "Thyme"
	firstFood   = "Oregano, dried"
	firstForm   = "leaves"
	quarters    = 4
	mostSpoons  = 100
	widestWhole = 50 // millimetres
)

// byTenths is how far a tap goes with a mass by tenths of a gram.
var byTenths = [][2]int{{10, 1}, {200, 5}, {1000, 50}, {20_000, 500}, {mostGrams * tenths, 2500}}

func (b *Book) kitchenRack(r dials.Rack) {
	herbs := upTo(len(b.Waters) - 1)
	herbs.First = slices.IndexFunc(b.Waters, func(w workings.Water) bool { return w.Kind == firstDried })
	r[herbDial] = herbs
	mass := func(first int) dials.Dial {
		return dials.Dial{Least: 1, First: first, Most: mostGrams * tenths, Per: tenths, Taps: byTenths}
	}
	r[driedDial], r[freshDial], r[gramsDial] = mass(5*tenths), mass(10*tenths), mass(3*tenths)
	r[freshWay], r[spoonWay] = upTo(1), upTo(1)
	foods := upTo(len(b.Spoons) - 1)
	foods.First = slices.IndexFunc(b.Spoons, func(s workings.Spoon) bool { return s.Food == firstFood && s.Form == firstForm })
	r[foodDial] = foods
	r[spoonDial] = dials.Dial{Least: 1, First: 3 * quarters, Most: mostSpoons * quarters, Per: quarters, Taps: [][2]int{{3 * quarters, 1}, {10 * quarters, 2}, {mostSpoons * quarters, quarters}}}
	r[wholeDial] = dials.Dial{Least: hundredths / tenths, First: 5 * hundredths, Most: widestWhole * hundredths, Per: hundredths, Taps: [][2]int{{hundredths, 10}, {10 * hundredths, 50}, {widestWhole * hundredths, 500}}}
	r[groundDial] = dials.Dial{Least: 1, First: hundredths / 2, Most: widestWhole * hundredths, Per: hundredths, Taps: [][2]int{{10, 1}, {hundredths, 10}, {10 * hundredths, 50}, {widestWhole * hundredths, 500}}}
}

// withBothWaters are the entries that the first tool has, in the order of its dial.
func (b *Book) withBothWaters() []string {
	out := make([]string, len(b.Waters))
	for i, w := range b.Waters {
		for _, t := range b.compared() {
			if t.Name == w.Kind {
				out[i] = t.ID
			}
		}
	}
	return out
}

// byRatio are the herbs of that tool, the least fresh for a gram of the dried first.
func (b *Book) byRatio() []workings.Water {
	out := slices.Clone(b.Waters)
	slices.SortStableFunc(out, func(x, y workings.Water) int { return cmp.Compare(x.Ratio(), y.Ratio()) })
	return out
}

// freshForDried is how much of the fresh holds as much dry matter as the dried or the other way round (FR-089, FR-090).
func (b *Book) freshForDried(d leaves.Reckoner) leaves.Leaf {
	w := b.Waters[d.At(herbDial)]
	id := b.driable[d.At(herbDial)]
	which := d.Setting(herbDial, "Herb or spice", func(v float64) string { return b.Waters[int(v)].Kind })
	which.Limits = count(len(b.Waters), "to choose")
	mass, big, turn := d.Setting(driedDial, "Dried", compendium.Grams), leaves.Big{Label: "Fresh", Value: leaves.Digits(d.In(driedDial)*w.Ratio(), 3) + " g"}, chosen("The other way", freshWay, 1)
	if d.At(freshWay) == 1 {
		mass, big, turn = d.Setting(freshDial, "Fresh", compendium.Grams), leaves.Big{Label: "Dried", Value: leaves.Digits(d.In(freshDial)/w.Ratio(), 3) + " g"}, chosen("The other way", freshWay, 0)
	}
	set := leaves.Settings{Rows: [][]leaves.Setting{{which}, {mass}}}
	var rows []barOf
	for _, o := range b.byRatio() {
		fill := herbFill
		if o == w {
			fill = yellow
		}
		rows = append(rows, barOf{Name: o.Kind, Says: oneTenth(o.Ratio()) + " g", Value: o.Ratio(), Fill: fill})
	}
	say := says("Drying takes away water and leaves the rest, so the ratio follows from the water in each. No one ratio serves every herb.")
	facts := leaves.Facts{Rows: [][2]string{{"Water in the fresh", leaves.Exact(w.Fresh) + "%"}, {"Water in the dried", leaves.Exact(w.Dried) + "%"}, {"Fresh for each gram dried", leaves.Num(w.Ratio()) + " g"}}}
	note := leaves.Note{Words: fmt.Sprintf("By dry matter only. It says nothing of flavour, which drying changes too. Only the %d with both figures in one food table are here.", len(b.Waters))}
	chart := []leaves.Block{bar("Fresh for 1 g dried", "yellow: the one chosen"), bars(rows, rows[len(rows)-1].Value, .3)}
	return leaves.Leaf{
		Title: "Fresh for dried", Kind: compendium.WorkedOut, Credit: "Water: " + usda + ", SR Legacy. Fresh = dried × (100 − water of the dried) ÷ (100 − water of the fresh).", Middle: toolsBack,
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{set, big, facts, say, note}}, {Share: 1.2, Blocks: chart}}, Tall: flat([]leaves.Block{set, big, facts, say}, chart, []leaves.Block{note}),
		Foot: []leaves.Button{b.to("", b.refTo(id)), turn, again(herbDial, driedDial, freshDial, freshWay)},
	}
}

// both forms of these five foods are in the table.
var twoForms = []string{"Basil, dried", "Oregano, dried", "Tarragon, dried", "Thyme, dried", "Black pepper"}

const groundForm = "ground"

func spoons(v float64) string {
	whole, part := math.Floor(v), map[float64]string{0: "", .25: "¼", .5: "½", .75: "¾"}[v-math.Floor(v)]
	if whole == 0 {
		return part
	}
	return leaves.Exact(whole) + part
}

// spoonful is what some spoons of a food weigh or how many spoons a weight is (FR-092).
func (b *Book) spoonful(d leaves.Reckoner) leaves.Leaf {
	s := b.Spoons[d.At(foodDial)]
	food := d.Setting(foodDial, "Food", func(v float64) string { return b.Spoons[int(v)].Name() })
	food.Limits = count(len(b.Spoons), "rows of the table")
	set, big, turn := d.Setting(spoonDial, "Teaspoons", spoons), leaves.Big{Label: "About", Value: leaves.Num(d.In(spoonDial)*s.Grams) + " g"}, chosen("Grams to spoons", spoonWay, 1)
	if d.At(spoonWay) == 1 {
		set, big, turn = d.Setting(gramsDial, "Grams", compendium.Grams), leaves.Big{Label: "About", Value: leaves.Num(d.In(gramsDial)/s.Grams) + " teaspoons"}, chosen("Spoons to grams", spoonWay, 0)
	}
	var rows []barOf
	most := 0.0
	for _, name := range twoForms {
		for _, ground := range []bool{false, true} {
			i := slices.IndexFunc(b.Spoons, func(o workings.Spoon) bool { return o.Food == name && (o.Form == groundForm) == ground })
			o, fill := b.Spoons[i], herbFill
			if ground {
				fill = yellow
			}
			most = max(most, o.Grams)
			rows = append(rows, barOf{Name: strings.Replace(o.Name(), ", dried", "", 1), Says: leaves.Exact(o.Grams) + " g", Value: o.Grams, Fill: fill})
		}
	}
	chart := []leaves.Block{bar("One teaspoon", "whole or leaves green, ground yellow"), bars(rows, most, .36)}
	left := []leaves.Block{leaves.Settings{Rows: [][]leaves.Setting{{food}, {set}}}, big, leaves.Facts{Rows: [][2]string{{"One teaspoon of it", leaves.Exact(s.Grams) + " g"}}}, says("A spoon of a ground herb weighs more than a spoon of its leaves. With pepper it is the other way round: whole weighs more.")}
	notes := []leaves.Block{leaves.Note{Words: "A food or a form with no row is not offered; no other food's weight stands in for it."}, leaves.Note{Words: "The American teaspoon of 4.93 mL; a metric one of 5 mL holds about 1% more. The table rests on a few weighings, so take these as near."}}
	out := leaves.Leaf{
		Title: "Spoons and grams", Kind: compendium.WorkedOut, Credit: "Weights of a spoon: " + usda + ". Grams = spoons × the weight of one.", Middle: toolsBack,
		Wide: []leaves.Column{{Share: 1, Blocks: flat(left, notes)}, {Share: 1.2, Blocks: chart}}, Tall: flat(left, chart, notes),
	}
	if s.Of != "" {
		out.Foot = append(out.Foot, b.to("", b.refTo(s.Of)))
	}
	out.Foot = append(out.Foot, way("Another food", Laboratory, spoonsView, ""), turn, again(foodDial, spoonDial, gramsDial, spoonWay))
	return out
}

// spoonList are the rows of the table to choose from.
func (b *Book) spoonList(from int) leaves.Leaf {
	l := compendium.List{Title: "Another food", Credit: "Weights of a spoon: " + usda + ".", Middle: way("The tool", Laboratory, spoonView, "")}
	for i, s := range b.Spoons {
		l.Rows = append(l.Rows, leaves.Item{Name: s.Name(), End: leaves.Exact(s.Grams) + " g", Act: leaves.To(leaves.At(Laboratory, spoonView, ""), leaves.Preset{Dial: foodDial, To: i})})
	}
	return l.Leaf(from)
}

// groundSettled keeps what is ground no wider than the whole.
func groundSettled(r dials.Rack, s dials.Set, turned string) dials.Set {
	whole, ground := r.At(s, wholeDial), r.At(s, groundDial)
	if ground <= whole {
		return s
	}
	if turned == wholeDial {
		return r.With(s, groundDial, whole)
	}
	return r.With(s, wholeDial, ground)
}

// layerMost is how many small balls to a side the picture draws at the most.
const layerMost = 40

// ballsOf is one ball beside a layer of the small ones, with the surface of each under it to one scale.
func ballsOf(from, to float64) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		n := int(math.Round(from / to))
		small := fmt.Sprintf("one layer of %d, %s mm each", n, leaves.Exact(to))
		if n > layerMost {
			n, small = layerMost, fmt.Sprintf("of %s mm each, drawn too large", leaves.Exact(to))
		}
		if n == 1 {
			small = fmt.Sprintf("still %s mm", leaves.Exact(to))
		}
		big := min(r.H*.27, r.W*.16)
		top, a := big+8, r.W*.62
		step := 2 * big / float64(n)
		out = append(out, leaves.Disc{X: r.W * .2, Y: top, R: big, Fill: yellow, Edge: 5})
		for i := range n * n {
			out = append(out, leaves.Disc{X: a - big + step*(float64(i%n)+.5), Y: top - big + step*(float64(i/n)+.5), R: max(1.5, step/2-1), Fill: yellow, Edge: min(2, step/4)})
		}
		out = append(out, leaves.Line(r.W*.2+big+30, top, a-big-60, top, 6, ""), leaves.Poly{At: [][2]float64{{a - big - 80, top - 22}, {a - big - 50, top}, {a - big - 80, top + 22}}, Edge: 6},
			leaves.Text{Words: fmt.Sprintf("one of %s mm", leaves.Exact(from)), X: r.W * .2, Y: top + big + 46, Px: smallPx, Anchor: leaves.Middle}, leaves.Text{Words: small, X: a, Y: top + big + 46, Px: smallPx, Least: leastPx, Anchor: leaves.Middle, Room: r.W * .56})
		low := top + big + 80
		full, deep, first := r.W-14, max(34, r.H-low-50), 0.0
		first = (full - 14) * to / (from + to)
		out = append(out, leaves.Text{Words: "Their surface, before and after:", Y: low + 30, Px: smallPx, Looks: leaves.Bold}, leaves.Box(0, low+46, max(4, first), deep, orange, 4), leaves.Box(first+14, low+46, full-14-first, deep, spiceFill, 4))
		return out
	}
}

// grind is how much more surface a spice has once ground (FR-093).
func (b *Book) grind(d leaves.Reckoner) leaves.Leaf {
	from, to := d.In(wholeDial), d.In(groundDial)
	times, balls, _ := workings.Ground(from, to)
	before, _ := workings.Surface(from)
	after, _ := workings.Surface(to)
	millimetres := leaves.With("mm across")
	ground := d.Setting(groundDial, "Ground to", millimetres)
	ground.Limits = "0.01 mm to the whole"
	if d.At(groundDial) >= d.At(wholeDial) {
		ground.More = leaves.Act{}
	}
	whole := d.Setting(wholeDial, "Whole", millimetres)
	whole.Limits = fmt.Sprintf("0.1 to %d mm", widestWhole)
	set := []leaves.Block{leaves.Settings{Rows: [][]leaves.Setting{{whole}, {ground}}}, leaves.Big{Label: "Surface", Value: leaves.Num(times) + " times as much"}}
	facts := leaves.Facts{Rows: [][2]string{{"Surface per volume, whole", leaves.Num(before) + " per mm"}, {"Surface per volume, ground", leaves.Num(after) + " per mm"}, {"Balls from one", leaves.Num(balls)}}}
	say := says("The same spice in many pieces has more skin. Smell leaves through the skin, so a ground spice gives it up sooner.")
	note := leaves.Note{Words: "6 divided by the width gives the surface for each volume of a ball. Real powder is not balls: it is rougher and its grains are not alike. A width of 0 has no answer and cannot be set."}
	draw := leaves.Draw{What: ballsOf(from, to), Low: 560, Most: 820, Weight: 2}
	return leaves.Leaf{
		Title: "Grind and surface", Kind: compendium.WorkedOut, Credit: "Balls of one size, drawn by the app. Times as much surface = width before ÷ width after.", Middle: toolsBack,
		Wide: []leaves.Column{{Share: 1.15, Blocks: []leaves.Block{draw, say}}, {Share: 1, Blocks: append(slices.Clone(set), facts, note)}}, Tall: append(slices.Clone(set), draw, say, facts, note),
		Foot: []leaves.Button{b.to("", "spice/black-pepper"), way("Mortar or mill", Kitchen, toolsView, ""), again(wholeDial, groundDial)},
	}
}
