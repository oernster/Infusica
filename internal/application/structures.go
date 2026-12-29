package application

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/molecules"
	"remarkablepro-common/domain/told"

	"infusica/internal/domain/measured"
	"infusica/internal/domain/workings"
)

// atomFills are the atoms that a skeleton marks; a corner without a mark is a carbon and hydrogen is left out.
var atomFills = map[string]leaves.Fill{"O": red, "N": {Hue: leaves.Blue}, "S": yellow, "Mg": {Hue: leaves.Green}}

// atomKey is what the marks of a skeleton stand for.
func atomKey(across int) leaves.Block {
	return leaves.Key{Across: across, Rows: []leaves.Keyed{{Fill: atomFills["O"], Words: "O, oxygen"}, {Fill: atomFills["N"], Words: "N, nitrogen"}, {Fill: atomFills["S"], Words: "S, sulfur"}, {Fill: white, Words: "a corner: carbon"}}}
}

// atomsIn is that key for one molecule: only the atoms that it has.
func (b *Book) atomsIn(id string) leaves.Block {
	key := atomKey(2).(leaves.Key)
	key.Rows = slices.DeleteFunc(key.Rows, func(k leaves.Keyed) bool {
		return k.Fill != white && !slices.ContainsFunc(b.atomsOf(id).Atoms, func(a molecules.Atom) bool { return atomFills[a.Sign] == k.Fill && a.Sign != "" })
	})
	return key
}

// atomsOf is a molecule by its ID; packed's own check has one for every molecule told of.
func (b *Book) atomsOf(id string) *molecules.Molecule {
	return b.Molecules[slices.IndexFunc(b.Molecules, func(m *molecules.Molecule) bool { return m.ID == id })]
}

// structure is the skeleton of a molecule, turned in its plane so that it fills its room.
func (b *Book) structure(id string) leaves.Drawing {
	m := b.atomsOf(id)
	return func(r leaves.Room) []leaves.Mark {
		marks, _ := skeleton(m, r, turnedBy(m, r), false)
		return marks
	}
}

const widestJoin = 200 // pixels, for a small molecule in a large room

// spans is how much room a molecule takes once turned.
func spans(m *molecules.Molecule, turn float64) (w, h, x, y float64) {
	west, east, south, north := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, a := range m.Atoms {
		p := spun(a, turn, false)
		west, east, south, north = min(west, p[0]), max(east, p[0]), min(south, p[1]), max(north, p[1])
	}
	return max(.1, east-west), max(.1, north-south), (east + west) / 2, (north + south) / 2
}

func spun(a molecules.Atom, turn float64, mirrored bool) [2]float64 {
	sin, cos := math.Sincos(turn)
	x := a.X
	if mirrored {
		x = -x
	}
	return [2]float64{x*cos - a.Y*sin, x*sin + a.Y*cos}
}

// turnedBy is the turn that has a molecule fill a room best, none where that gains little.
func turnedBy(m *molecules.Molecule, r leaves.Room) float64 {
	const step, half, gain = 15, 180, 1.15
	scale := func(t float64) float64 {
		w, h, _, _ := spans(m, t)
		return min(r.W/w, r.H/h)
	}
	best := 0.0
	for t := 0; t < half; t += step {
		if turn := float64(t) * math.Pi / half; scale(turn) > scale(best) {
			best = turn
		}
	}
	if scale(best) > scale(0)*gain {
		return best
	}
	return 0
}

// skeleton is the joins of a molecule with the atoms that are not carbon; at is where each atom stands.
func skeleton(m *molecules.Molecule, r leaves.Room, turn float64, mirrored bool) (out []leaves.Mark, at map[int][2]float64) {
	const around, apart, thin, least, most, lettered = 76, .07, 4, 13, 34, 23
	w, h, x, y := spans(m, turn)
	if mirrored {
		x = -x
	}
	s := min(widestJoin, (r.W-around)/w, (r.H-around)/h)
	at = map[int][2]float64{}
	for _, a := range m.Atoms {
		p := spun(a, turn, mirrored)
		at[a.N] = [2]float64{r.W/2 + (p[0]-x)*s, r.H/2 - (p[1]-y)*s}
	}
	beside := map[int][]float64{1: {0}, 2: {-1, 1}, 3: {-1.6, 0, 1.6}}
	for _, o := range m.Bonds {
		a, c := at[o.From], at[o.To]
		long := math.Hypot(c[0]-a[0], c[1]-a[1])
		nx, ny := -(c[1]-a[1])/long*s*apart, (c[0]-a[0])/long*s*apart
		for _, n := range beside[o.Order] {
			out = append(out, leaves.Line(a[0]+nx*n, a[1]+ny*n, c[0]+nx*n, c[1]+ny*n, max(thin, s*.055), ""))
		}
	}
	round := max(least, min(most, s*.3))
	for _, a := range m.Atoms {
		fill, marked := atomFills[a.Sign]
		if !marked {
			continue
		}
		p := at[a.N]
		out = append(out, leaves.Disc{X: p[0], Y: p[1], R: round, Fill: fill, Edge: 4})
		if round >= lettered {
			ink := leaves.Black
			if fill.Hue == leaves.Blue {
				ink = leaves.White
			}
			out = append(out, leaves.Text{Words: a.Sign, X: p[0], Y: p[1] + round*.5, Px: int(round * 1.35), Looks: leaves.Bold, Anchor: leaves.Middle, Ink: ink})
		}
	}
	return out, at
}

// The first molecules of the list, those that the kitchen knows best.
var firstMolecules = []string{"eugenol", "trans-anethole", "cinnamaldehyde", "minus-carvone", "minus-menthol", "vanillin", "safranal", "curcumin", "piperine", "capsaicin", "6-gingerol", "allyl-isothiocyanate"}

// ofMolecules are the molecules, the best known first and the rest by their names.
func (b *Book) ofMolecules() []*almanac.Thing {
	all := b.kept(molecule)
	place := func(t *almanac.Thing) int {
		if i := slices.Index(firstMolecules, t.ID); i >= 0 {
			return i
		}
		return len(firstMolecules)
	}
	slices.SortStableFunc(all, func(x, y *almanac.Thing) int { return cmp.Compare(place(x), place(y)) })
	return all
}

// moleculeCards are the molecules drawn (FR-046).
func (b *Book) moleculeCards(from int) leaves.Leaf {
	all := b.ofMolecules()
	part := leaves.PartOf(len(all), cardsShown, from)
	var cards []leaves.Card
	for _, t := range all[part.From:part.To] {
		cards = append(cards, leaves.Card{Name: t.Name, Under: []string{t.Under}, Draw: b.structure(t.ID), Act: b.pages.Act(told.Ref(molecule + "/" + t.ID))})
	}
	return leaves.Leaf{
		Title: "The molecules", Kind: compendium.Sourced, Credit: "Molecules: " + pubchem + ". Hydrogen is left out.", Middle: back(Science), Listing: leaves.Listing{Rows: len(all), Wide: cardsShown, Tall: cardsShown},
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Grid{Cards: cards, Across: 4, Low: 270}, atomKey(4)}}}, Tall: []leaves.Block{leaves.Grid{Cards: cards, Across: 3, Low: 340}, atomKey(2)},
		Foot: []leaves.Button{way("By smell, burn or colour", Science, groupView, ""), way("By plant", Science, plantView, "")},
	}
}

// byGroup are the molecules by what they do to nose, tongue or eye.
func (b *Book) byGroup(from int) leaves.Leaf {
	l := compendium.List{Title: "Molecules by what they do", Credit: "Molecules: " + pubchem + ". Sorted by us.", Middle: way("Molecules", Science, moleculesView, ""), Foot: []leaves.Button{way("By plant", Science, plantView, "")}}
	all := b.kept(molecule)
	slices.SortStableFunc(all, func(x, y *almanac.Thing) int { return cmp.Compare(x.Group, y.Group) })
	for _, t := range all {
		l.Rows = append(l.Rows, leaves.Item{Name: t.Name, End: t.Group, Act: b.pages.Act(told.Ref(molecule + "/" + t.ID))})
	}
	return l.Leaf(from)
}

// byPlant are the entries that have molecules here.
func (b *Book) byPlant(from int) leaves.Leaf {
	l := compendium.List{Title: "Molecules by plant", Credit: "What our sources name; a plant holds many more. " + eachOwn, Wide: 14, Tall: 14, Middle: way("Molecules", Science, moleculesView, ""), Foot: []leaves.Button{way("By smell, burn or colour", Science, groupView, "")}}
	for _, t := range b.compared() {
		var of []*almanac.Thing
		for _, r := range b.moleculesOf(t.ID) {
			of = append(of, b.Almanac.One(r))
		}
		if len(of) > 0 {
			to := leaves.At(Science, plantView, t.ID)
			l.Rows = append(l.Rows, leaves.Item{Name: t.Name, Line: capital(firstFew(of)), Picture: b.pages.Face(t), Act: leaves.To(to)})
		}
	}
	return l.Leaf(from)
}

// inPlant are the molecules of one entry, with how much of each a named oil held.
func (b *Book) inPlant(id string) (leaves.Leaf, bool) {
	t := b.entry(id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	refs := b.moleculesOf(id)
	l := compendium.List{Title: "Molecules of " + lowered(t), Credit: "Molecules: " + pubchem + ". Amounts: " + papers + ".", Middle: way("By plant", Science, plantView, ""), Foot: []leaves.Button{b.to("About "+lowered(t), b.refTo(id))}}
	for _, r := range refs {
		m := b.Almanac.One(r)
		row := leaves.Item{Name: m.Name, Under: m.Under, Act: b.pages.Act(r)}
		for _, o := range measured.Of(b.Oils, m.ID) {
			if o.Plant == id {
				row.Under, row.Line = oilOf(o), o.Of
			}
		}
		l.Rows = append(l.Rows, row)
	}
	return l.Leaf(0), len(refs) > 0
}

// logOf is how a molecule shares itself out between octanol and water, as PubChem works it out.
func (b *Book) logOf(id string) (float64, bool) { return number(factOf(b.one(molecule, id), logFact)) }

const logFact = "XLogP3"

// mostPlants is how many plants the page of a molecule leads to by name.
const mostPlants = 2

// oneMolecule is the page of a molecule (FR-047, FR-050).
func (b *Book) oneMolecule(id string) (leaves.Leaf, bool) {
	t := b.one(molecule, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	facts := [][2]string{{"Formula", factOf(t, "Formula")}, {"Molar mass", factOf(t, "Molar mass")}, {"Sort", factOf(t, "Sort")}}
	log, hasLog := b.logOf(id)
	if hasLog {
		more, _ := workings.InOil(log, 1, 1)
		facts = append(facts, [2]string{"Of oil and water, as much of each", leaves.Digits(100*more, 3) + "% in the oil, estimated"})
	} else {
		facts = append(facts, [2]string{"Of oil and water", "PubChem gives no figure"})
	}
	for _, o := range measured.Of(b.Oils, id)[:min(1, len(measured.Of(b.Oils, id)))] {
		facts = append(facts, [2]string{"Measured in one oil", oilOf(o) + ": " + o.Of})
	}
	var ways []leaves.Button
	var shot []leaves.Block
	var shots []string
	for i, r := range t.See {
		of := b.Almanac.One(r)
		if i < mostPlants {
			ways = append(ways, b.to("", r))
		}
		if len(shot) == 0 && len(of.Photographs) > 0 {
			shots = of.Photographs[:1]
			shot = []leaves.Block{leaves.Shot{Picture: b.pages.Face(of), Says: of.Name, Low: 190, Tall: 420, Weight: 1}}
			if inside, has := insideOf(r); has {
				ways = append(ways, inside)
			}
		}
	}
	if id == "minus-carvone" || id == "plus-carvone" {
		ways = append(ways, way("Two smells in a mirror", Science, mirrorView, ""))
	}
	var see, say []leaves.Block
	if len(ways) > 0 {
		see = []leaves.Block{leaves.See{Title: "See also", Ways: ways}}
	}
	if s := t.Says(); len(s) > 0 {
		say = []leaves.Block{leaves.Say{Words: s}}
	}
	drawing := []leaves.Block{leaves.Draw{What: b.structure(id), Low: 440, Most: 900, Weight: 2}, b.atomsIn(id), leaves.Note{Words: "Hydrogen is left out; two lines are a double join."}}
	name := []leaves.Block{leaves.Name{Name: t.Name, Under: t.Under}}
	out := leaves.Leaf{
		Title: t.Name, Kind: compendium.Sourced, Credit: strings.TrimSpace("Molecule: " + factFrom(t) + ". " + b.pages.Credit(t.Words, shots...)),
		Wide: []leaves.Column{{Share: 1.2, Blocks: drawing}, {Share: 1, Blocks: flat(name, shot, say, []leaves.Block{leaves.Facts{Rows: facts}}, see)}}, Tall: flat(drawing, name, []leaves.Block{leaves.Facts{Rows: facts}}, say, see),
	}
	if len(shot) > 0 {
		out.Tall = flat(drawing, []leaves.Block{pair(1.1, flat(name, say), shot), leaves.Facts{Rows: facts}}, see)
	}
	if hasLog {
		out.Foot = append(out.Foot, leaves.Button{Label: "Oil and water", Act: leaves.To(leaves.At(Laboratory, waterView, ""), leaves.Preset{Dial: moleculeDial, To: slices.Index(b.soluble, id)})})
	}
	if len(t.See) > 0 {
		out.Foot = append(out.Foot, way("In which plants", Science, whichView, id))
	}
	return b.own(molecule, t, b.ofMolecules(), out), true
}

// factFrom is whose the figures of a thing are.
func factFrom(t *almanac.Thing) string { return t.Facts[0].From.Name + ", " + t.Facts[0].From.Licence }

// which are the plants that hold a molecule, with what a table found of it in an oil.
func (b *Book) which(id string) (leaves.Leaf, bool) {
	t := b.one(molecule, id)
	if t == nil || len(t.See) == 0 {
		return leaves.Leaf{}, false
	}
	l := compendium.List{Title: "Where " + lowered(t) + " is found", Credit: "Named by our sources, not all there are. Amounts: " + papers + ". " + eachOwn, Wide: 14, Tall: 14, Middle: leaves.Button{Label: "Molecule", Act: b.pages.Act(told.Ref(molecule + "/" + id))},
		Over: []leaves.Block{leaves.Note{Words: "An amount is of the one oil that a table names, never of the plant in your kitchen."}}}
	for _, r := range t.See {
		_, plant := r.Of()
		of := b.Almanac.One(r)
		row := leaves.Item{Name: of.Name, Line: "no amount in our tables", Picture: b.pages.Face(of), Act: b.pages.Act(r)}
		for _, o := range measured.Of(b.Oils, id) {
			if o.Plant == plant {
				row.Under, row.Line = oilOf(o), o.Of
			}
		}
		l.Rows = append(l.Rows, row)
	}
	return l.Leaf(0), true
}

// The two atoms of carvone between which the join stands that points away.
const nearAtom, farAtom = 2, 5

// mirror is carvone twice, each the other's picture in a mirror (FR-048).
func (b *Book) mirror() leaves.Leaf {
	m := b.atomsOf("minus-carvone")
	draw := func(r leaves.Room) (out []leaves.Mark) {
		const apart, steps, wide, thick = 50.0, 7, 20.0, 7
		half := r
		half.W = r.W/2 - apart
		for i, mirrored := range []bool{false, true} {
			marks, at := skeleton(m, half, 0, mirrored)
			a, c := at[nearAtom], at[farAtom]
			for n := 1; n < steps; n++ {
				t := float64(n) / steps
				x, y := a[0]+(c[0]-a[0])*t, a[1]+(c[1]-a[1])*t
				long := math.Hypot(c[0]-a[0], c[1]-a[1])
				nx, ny := -(c[1]-a[1])/long*(5+wide*t), (c[0]-a[0])/long*(5+wide*t)
				marks = append(marks, leaves.Line(x-nx, y-ny, x+nx, y+ny, thick, leaves.Red))
			}
			out = append(out, leaves.Shifted(marks, (r.W/2+apart)*float64(i), 0)...)
		}
		return append(out, leaves.Poly{At: [][2]float64{{r.W / 2, 0}, {r.W / 2, r.H}}, Edge: 5, Dash: [2]float64{22, 14}}, leaves.Text{Words: "mirror", X: r.W/2 + 14, Y: 34, Px: leastPx, Looks: leaves.Slanted})
	}
	words, from := b.themeSays("mirror-images", "Carvone is found naturally", "As the compound most responsible")
	const alike = "One formula and one mass: each is the other as a mirror shows it. Turn one as you will, it never lies on the other. Red steps point away from you."
	mint, caraway := b.one(herb, "spearmint"), b.one(spice, "caraway")
	shots := func(low int) leaves.Block {
		return pair(1, []leaves.Block{leaves.Shot{Picture: b.pages.Face(mint), Says: "Spearmint: (−)-carvone", Low: low, Weight: 1}}, []leaves.Block{leaves.Shot{Picture: b.pages.Face(caraway), Says: "Caraway: (+)-carvone, as in dill seed", Low: low, Weight: 1}})
	}
	return leaves.Leaf{
		Title: "Two smells in a mirror", Kind: compendium.Schematic, Middle: back(Science),
		Credit: "Structures: " + pubchem + ". " + b.pages.Credit(from, mint.Photographs[0], caraway.Photographs[0]),
		Wide:   []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Draw{What: draw, Low: 440, Most: 640, Weight: 1}, shots(270)}}, {Share: .72, Blocks: []leaves.Block{says(alike), says(words...), b.atomsIn(m.ID)}}},
		Tall:   []leaves.Block{leaves.Draw{What: draw, Low: 480, Most: 720, Weight: 1}, shots(320), says(alike), says(words...), b.atomsIn(m.ID)},
		Foot:   []leaves.Button{b.to("", "herb/spearmint"), b.to("", "spice/caraway"), way("Other mirror pairs", Science, pairsView, "")},
	}
}

// otherPairs are the molecules here that have a mirror twin, as their names say.
func (b *Book) otherPairs() leaves.Leaf {
	words, from := b.themeSays("mirror-images", "The main form of menthol")
	l := compendium.List{Title: "Other mirror pairs", Credit: "Molecules: " + pubchem + ". Words: " + compendium.Tellers(from) + ".", Middle: way("The mirror", Science, mirrorView, ""),
		Over: []leaves.Block{says(append(words, "A sign before the name, (−) or (+), tells which of the two hands a molecule is; these are the ones of ours that carry it.")...)}}
	for _, t := range b.kept(molecule) {
		for _, also := range t.Also {
			if strings.HasPrefix(also, "(-)-") || strings.HasPrefix(also, "(+)-") {
				l.Rows = append(l.Rows, leaves.Item{Name: t.Name, Under: strings.Replace(also, "(-)", "(−)", 1), Act: b.pages.Act(told.Ref(molecule + "/" + t.ID))})
				break
			}
		}
	}
	return l.Leaf(0)
}
