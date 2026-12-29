package application

import (
	"math"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"

	"infusica/internal/domain/workings"
)

// The dials of the pan and the molecule it begins with.
const (
	moleculeDial  = "water.molecule"
	oilDial       = "water.oil"
	panDial       = "water.water"
	firstMolecule = "thymol"
)

var waterFill = leaves.Fill{Hue: leaves.Cyan, Pattern: "level"}

// withLog are the molecules that PubChem gives a figure of oil and water for, by their names.
func (b *Book) withLog() (out []string) {
	for _, t := range b.kept(molecule) {
		if _, has := b.logOf(t.ID); has {
			out = append(out, t.ID)
		}
	}
	return out
}

func (b *Book) waterRack(r dials.Rack) {
	all := b.soluble
	of := upTo(len(all) - 1)
	of.First = slices.Index(all, firstMolecule)
	r[moleculeDial] = of
	volume := func(first int) dials.Dial {
		return dials.Dial{First: first, Most: mostGrams, Per: 1, Taps: compendium.ByWeight}
	}
	r[oilDial], r[panDial] = volume(10), volume(1000)
}

// pans are the pans that "Change the pan" goes through: millilitres of oil and of water.
var pans = [][2]int{{10, 1000}, {100, 100}, {500, 50}}

// pan is the oil on the water with a hundred dots, each where it settles.
func pan(share float64) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const all, oil, step, inset = 100, .42, 27.0, 26.0
		wide, deep := min(r.W*.8, r.H*1.3), r.H-20
		left, cut := (r.W-wide)/2, 10+deep*oil
		out = append(out, leaves.Box(left, 10, wide, deep*oil, yellow, 5), leaves.Box(left, cut, wide, deep*(1-oil), waterFill, 5))
		up := int(math.Round(share * all))
		for _, half := range []struct {
			many      int
			low, high float64
		}{{up, 26, cut - 16}, {all - up, cut + 22, deep - 6}} {
			if half.many == 0 {
				continue
			}
			down := 1
			if half.many >= 12 {
				down = int((half.high - half.low) / step)
			}
			across := pagesOf(half.many, down)
			for i := range half.many {
				out = append(out, leaves.Disc{X: left + inset + (wide-2*inset)*(float64(i/down)+.5)/float64(across), Y: half.low + (half.high-half.low)*(float64(i%down)+.5)/float64(down), R: 9, Fill: red, Edge: 3})
			}
		}
		return out
	}
}

// shareSaid is a part of a whole in percent; next to none and next to all say so.
func shareSaid(share float64) string {
	switch p := 100 * share; {
	case p < 1:
		return "under 1%"
	case p > 99 && p < 100:
		return "over 99%"
	default:
		return leaves.Num(math.Round(p)) + "%"
	}
}

// oilAndWater is how much of a molecule settles in the oil (FR-097).
func (b *Book) oilAndWater(d leaves.Reckoner) leaves.Leaf {
	all := b.soluble
	id := all[d.At(moleculeDial)]
	t := b.one(molecule, id)
	log, _ := b.logOf(id)
	oil, water := d.In(oilDial), d.In(panDial)
	which := d.Setting(moleculeDial, "Molecule", func(v float64) string { return b.one(molecule, all[int(v)]).Name })
	which.Limits = count(len(all), "with a figure")
	of := func(dial, label string) leaves.Setting {
		s := d.Setting(dial, label, leaves.With("mL"))
		s.Limits = "0 to " + leaves.Exact(mostGrams) + " mL"
		return s
	}
	set := leaves.Settings{Rows: [][]leaves.Setting{{which}, {of(oilDial, "Oil"), of(panDial, "Water")}}}
	next := pans[1]
	for i, p := range pans {
		if p == [2]int{d.At(oilDial), d.At(panDial)} {
			next = pans[(i+1)%len(pans)]
		}
	}
	out := leaves.Leaf{
		Title: "Oil and water", Kind: compendium.WorkedOut, Credit: "XLogP3: " + pubchem + ". Share in the oil = 10^XLogP3 × oil ÷ (10^XLogP3 × oil + water). The layers are not to scale.", Middle: toolsBack,
		Foot: []leaves.Button{b.to("", told.Ref(molecule+"/"+id)), way("Another molecule", Laboratory, solvedView, ""), {Label: "Change the pan", Act: leaves.Put(leaves.Preset{Dial: oilDial, To: next[0]}, leaves.Preset{Dial: panDial, To: next[1]})}, again(moleculeDial, oilDial, panDial)},
	}
	note := leaves.Note{Words: "At rest, when all has settled. The figure used is for octanol, a stand-in for fat, worked out by PubChem; kitchen oil is only like it. With no oil and no water there is nothing to share out: refused."}
	share, err := workings.InOil(log, oil, water)
	if err != nil {
		return beside(out, 1, []leaves.Block{set}, []leaves.Block{leaves.Big{Label: "Refused", Value: "0 mL", Fill: leaves.Red}, says("The pan is empty. Give it some oil or some water."), note})
	}
	up := int(math.Round(share * 100))
	facts := leaves.Facts{Rows: [][2]string{{"XLogP3 of " + lowered(t), leaves.Exact(log)}}}
	say := says("A spoon or two of oil in a litre of water holds most of the thymol of thyme and the burn of chilli. Vanillin stays mostly in the water.")
	key := signs(3, sign{Shape: leaves.Round, Fill: red, Words: figure(up) + " up, " + figure(100-up) + " down"}, sign{Bar: true, Fill: yellow, Words: "oil"}, sign{Bar: true, Fill: waterFill, Words: "water"})
	ids := []string{"capsaicin", "thymol", "eugenol", "vanillin", "sotolon", "tartaric-acid"}
	if !slices.Contains(ids, id) {
		ids = append(ids, id)
	}
	var rows []barOf
	for _, o := range ids {
		l, _ := b.logOf(o)
		s, _ := workings.InOil(l, oil, water)
		fill := orange
		if o == id {
			fill = leaves.Fill{Hue: leaves.Yellow, Pattern: "dots"}
		}
		rows = append(rows, barOf{Name: b.one(molecule, o).Name, Says: shareSaid(s), Value: 100 * s, Fill: fill})
	}
	chart := []leaves.Block{bar("In the oil, same pan", "dotted: the one chosen"), bars(rows, 100, .38)}
	drawn := []leaves.Block{leaves.Draw{What: pan(share), Low: 360, Weight: 2}, key}
	left := []leaves.Block{set, leaves.Big{Label: "In the oil", Value: shareSaid(share)}, facts}
	out.Wide = []leaves.Column{{Share: 1, Blocks: append(slices.Clone(left), say, note)}, {Share: 1.1, Blocks: flat(drawn, chart)}}
	out.Tall = flat(left, drawn, []leaves.Block{say}, chart, []leaves.Block{note})
	return out
}

// solvable are the molecules to choose from.
func (b *Book) solvable(from int) leaves.Leaf {
	l := compendium.List{Title: "Another molecule", Credit: "XLogP3: " + pubchem + ". A molecule without the figure is not offered.", Middle: way("The tool", Laboratory, waterView, "")}
	for i, id := range b.soluble {
		log, _ := b.logOf(id)
		l.Rows = append(l.Rows, leaves.Item{Name: b.one(molecule, id).Name, End: leaves.Exact(log), Act: leaves.To(leaves.At(Laboratory, waterView, ""), leaves.Preset{Dial: moleculeDial, To: i})})
	}
	return l.Leaf(from)
}
