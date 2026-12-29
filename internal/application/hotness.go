package application

import (
	"errors"
	"math"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"

	"infusica/internal/domain/heat"
	"infusica/internal/domain/measured"
)

// The dials of the tools of heat and of the pan.
const (
	capsaicinDial = "units.capsaicin"
	dihydroDial   = "units.dihydro"
	nordihydro    = "units.nordihydro"
	basisDial     = "units.basis" // 1 for fresh fruit
	fruitDial     = "units.water" // the water of the fresh fruit
	mildDial      = "mix.mild"
	hotDial       = "mix.hot"
	thirdDial     = "mix.third"
	hotHeat       = "mix.heat"
	thirdHeat     = "mix.third-heat"
	addedDial     = "mix.added" // 1 with a third part

	unitsTable  = "pmc6269802-t1"
	mostHeat    = 3_000_000
	mostContent = 100 // milligrams in a gram
)

var (
	unitDials = []string{capsaicinDial, dihydroDial, nordihydro, basisDial, fruitDial}
	mixDials  = []string{mildDial, hotDial, thirdDial, hotHeat, thirdHeat, addedDial}
	thirdFill = leaves.Fill{Hue: leaves.Orange, Pattern: "up"}
)

func (b *Book) heatRack(r dials.Rack) {
	of := b.contents("De árbol")
	for i, name := range unitDials[:3] {
		r[name] = dials.Dial{First: int(math.Round(of[i] * hundredths)), Most: mostContent * hundredths, Per: hundredths, Taps: [][2]int{{hundredths, 5}, {10 * hundredths, 25}, {mostContent * hundredths, 500}}}
	}
	r[basisDial] = upTo(1)
	r[fruitDial] = dials.Dial{Most: 99, Per: 1, Taps: [][2]int{{99, 1}}}
	mass := func(first int) dials.Dial {
		return dials.Dial{First: first, Most: mostGrams, Per: 1, Taps: compendium.ByWeight}
	}
	hot := func(first int) dials.Dial {
		return dials.Dial{First: first, Most: mostHeat, Per: 1, Taps: [][2]int{{1000, 100}, {10_000, 500}, {100_000, 5000}, {mostHeat, 50_000}}}
	}
	r[mildDial], r[hotDial], r[thirdDial] = mass(90), mass(10), mass(10)
	r[hotHeat], r[thirdHeat] = hot(30_000), hot(5000)
	r[addedDial] = upTo(1)
}

// contents are what a row of the paper's table has of the three molecules: capsaicin, dihydrocapsaicin and
// nordihydrocapsaicin; 0 for one that was not detected.
func (b *Book) contents(of string) (out [3]float64) {
	t := measured.One(b.Tables, unitsTable)
	for i, head := range []string{"capsaicin", "dihydrocapsaicin", "nordihydrocapsaicin"} {
		out[i] = t.Cell(of, head).Value
	}
	return out
}

var heatFills = []leaves.Fill{red, {Hue: leaves.Orange, Pattern: "up"}, {Hue: leaves.Yellow, Pattern: "dots"}}

// threeHeats is what each of the three molecules adds, end to end.
func threeHeats(of [3]float64) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		all, at := of[0]+of[1]+of[2], 0.0
		for i, v := range of {
			if v > 0 {
				w := r.W * v / all
				out = append(out, leaves.Box(at, 6, w, r.H-12, heatFills[i], 4))
				at += w
			}
		}
		return out
	}
}

// units is the heat worked out from three molecules (FR-094).
func (b *Book) units(d leaves.Reckoner) leaves.Leaf {
	content := leaves.With("mg/g")
	names := []string{"Capsaicin", "Dihydrocapsaicin", "Nordihydrocapsaicin"}
	fresh := d.At(basisDial) == 1
	basis := heat.Amounts{Capsaicin: d.In(capsaicinDial), Dihydro: d.In(dihydroDial), Nordihydro: d.In(nordihydro)}
	dry, err := basis, error(nil)
	set := leaves.Settings{}
	for i, name := range names {
		set.Rows = append(set.Rows, []leaves.Setting{d.Setting(unitDials[i], name, content)})
	}
	turn := chosen("Of fresh fruit", basisDial, 1)
	if fresh {
		water := d.Setting(fruitDial, "Water in the fresh fruit", percentExact)
		if d.At(fruitDial) == 0 {
			water.Value = "not given"
		}
		set.Rows, turn = append(set.Rows, []leaves.Setting{water}), chosen("Of dried fruit", basisDial, 0)
		dry, err = basis.Dry(d.In(fruitDial))
	}
	out := leaves.Leaf{
		Title: "Heat units", Kind: compendium.WorkedOut, Middle: toolsBack, Foot: []leaves.Button{b.to("", "chilli/chile-de-arbol"), way("Another sample", Laboratory, samplesView, ""), turn, again(unitDials...)},
		Credit: "Amounts and factors: PMC6269802, CC BY 4.0, Table 1, dry weight. ",
	}
	note := leaves.Note{Words: "Mg in a gram × 1,000 × the factor, added up. The factors are a custom of the laboratories: this paper uses 16.1 and 9.3, others 16 or 15. Amounts in fresh fruit are refused until its water is given."}
	if err != nil {
		return beside(out, 1, []leaves.Block{set}, []leaves.Block{leaves.Big{Label: "Refused", Value: "water?", Fill: leaves.Red}, says("The units are for dry fruit. Say how much water is in the fresh fruit; without it there is no answer."), note})
	}
	added := dry.Added()
	big := leaves.Big{Label: "Heat of the dry fruit", Value: thousands(near4(dry.Units())) + " SHU"}
	right := []leaves.Block{}
	if dry.Units() > 0 {
		key := leaves.Key{Across: 1}
		for i, m := range []float64{dry.Capsaicin, dry.Dihydro, dry.Nordihydro} {
			factor := heat.Strong
			if i == 2 {
				factor = heat.Weak
			}
			key.Rows = append(key.Rows, leaves.Keyed{Fill: heatFills[i], Words: names[i], End: leaves.Exact(factor) + " × " + leaves.Num(m*1000) + " = " + thousands(near4(added[i]))})
		}
		right = append(right, leaves.Draw{What: threeHeats(added), Low: 140, Most: 190}, key)
	}
	if row, printed := b.sampleAt(basis); row != "" && !fresh {
		right = append(right, says("One sample of "+strings.TrimSpace(row)+", dried. The paper that measured it prints "+printed+" from figures with more places than its table shows."))
		if row == "De árbol" {
			shot := b.one(chilli, "chile-de-arbol")
			if len(shot.Photographs) > 0 {
				right = append(right, leaves.Shot{Picture: b.pages.Face(shot), Says: shot.Name, Low: 260, Weight: 1})
				out.Credit += b.pages.Credit(nil, shot.Photographs[0])
			}
		}
	}
	return beside(out, 1/1.25, []leaves.Block{set, big}, append(right, note))
}

// near4 is a number to four digits, as every result of the app is.
func near4(v float64) float64 {
	if v == 0 {
		return 0
	}
	by := math.Pow(10, 3-math.Floor(math.Log10(v)))
	return math.Round(v*by) / by
}

// sampleAt is the row of the table whose three figures the dials show, with the heat that the paper prints for it.
func (b *Book) sampleAt(a heat.Amounts) (row, printed string) {
	t := measured.One(b.Tables, unitsTable)
	for _, r := range t.Rows {
		if of := b.contents(r.Of); of == [3]float64{a.Capsaicin, a.Dihydro, a.Nordihydro} && a.Units() > 0 {
			return r.Of, leaves.Exact(t.Cell(r.Of, "heat worked out").Value)
		}
	}
	return "", ""
}

// unitSamples are the samples of the table to choose from.
func (b *Book) unitSamples() leaves.Leaf {
	l := compendium.List{Title: "Another sample", Credit: "PMC6269802, CC BY 4.0, Table 1, dry weight.", Middle: way("The tool", Laboratory, unitsView, "")}
	t := measured.One(b.Tables, unitsTable)
	for _, r := range t.Rows {
		of, row := b.contents(r.Of), leaves.Item{Name: r.Of}
		if cell := t.Cell(r.Of, "heat worked out"); cell.Known {
			row.End = leaves.Exact(cell.Value) + " SHU"
			put := []leaves.Preset{{Dial: basisDial}}
			for i, v := range of {
				put = append(put, leaves.Preset{Dial: unitDials[i], To: int(math.Round(v * hundredths))})
			}
			row.Act = leaves.To(leaves.At(Laboratory, unitsView, ""), put...)
		} else {
			row.Line = "none of the three was detected, so there is nothing to work out"
		}
		l.Rows = append(l.Rows, row)
	}
	return l.Leaf(0)
}

// grains are a hundred grains of a mixture: the mild ones, the hot ones and those of the third part.
func grains(of [3]int) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		across, down := 10, 10
		if r.W > r.H*2.2 {
			across, down = 20, 5
		}
		step := min(r.W/float64(across), r.H/float64(down))
		hot, both := spread(of[1]), spread(of[1]+of[2])
		left, round := (r.W-step*float64(across))/2, step*.42
		for i := range across * down {
			x, y := left+step*(float64(i%across)+.5), step*(float64(i/across)+.5)
			fill, sign := white, ""
			switch {
			case hot[i]:
				fill, sign = red, "H"
			case both[i]:
				fill, sign = thirdFill, "3"
			}
			out = append(out, leaves.Disc{X: x, Y: y, R: round, Fill: fill, Edge: 4})
			if sign == "H" && round >= 24 {
				out = append(out, leaves.Text{Words: sign, X: x, Y: y + round*.36, Px: int(round), Looks: leaves.Bold, Anchor: leaves.Middle})
			}
		}
		return out
	}
}

// hotWithMild is the heat of a mixture (FR-095, FR-096).
func (b *Book) hotWithMild(d leaves.Reckoner) leaves.Leaf {
	units := func(v float64) string { return leaves.Exact(v) + " SHU" }
	parts := []heat.Part{{Grams: d.In(mildDial)}, {Grams: d.In(hotDial), SHU: d.In(hotHeat)}}
	heatOf := func(dial, label string) leaves.Setting {
		s := d.Setting(dial, label, units)
		s.Limits = "0 to " + units(float64(d.Rack[dial].Most)/float64(d.Rack[dial].Per))
		return s
	}
	set := leaves.Settings{Rows: [][]leaves.Setting{{inGrams(d, mildDial, "Mild, 0 SHU")}, {inGrams(d, hotDial, "Hot")}, {heatOf(hotHeat, "Heat of the hot one")}}}
	third := chosen("Add a third", addedDial, 1)
	if d.At(addedDial) == 1 {
		third = chosen("Without the third", addedDial, 0)
		parts = append(parts, heat.Part{Grams: d.In(thirdDial), SHU: d.In(thirdHeat)})
		set.Rows = append(set.Rows, []leaves.Setting{inGrams(d, thirdDial, "The third"), heatOf(thirdHeat, "Its heat")})
	}
	out := leaves.Leaf{
		Title: "Hot with mild", Kind: compendium.WorkedOut, Credit: "An example of the app's own. Heat together = each weight × its heat, added up, ÷ all the weight.", Middle: toolsBack,
		Foot: []leaves.Button{way("Chillies measured", Laboratory, hotterView, ""), third, again(mixDials...)},
	}
	note := leaves.Note{Words: "Arithmetic of what is in it, not of what a tongue feels. A chilli with no measured heat cannot be put in. Pepper, ginger and mustard burn by other things and are refused."}
	all, err := heat.Mixed(parts...)
	if err != nil {
		return beside(out, 1, []leaves.Block{set}, []leaves.Block{leaves.Big{Label: "Refused", Value: "0 g", Fill: leaves.Red}, says("There is nothing in the bowl. Give at least one of them a weight."), note})
	}
	sum := 0.0
	for _, p := range parts {
		sum += p.Grams
	}
	var of [3]int
	of[1] = int(math.Round(100 * parts[1].Grams / sum))
	key := []sign{{Shape: leaves.Round, Fill: red, Words: "H, hot: " + figure(of[1]) + " in 100"}}
	if len(parts) == 3 {
		of[2] = int(math.Round(100 * parts[2].Grams / sum))
		key = append(key, sign{Shape: leaves.Round, Fill: orange, Words: "the third: " + figure(of[2]) + " in 100"})
	}
	of[0] = 100 - of[1] - of[2]
	key = append(key, sign{Shape: leaves.Round, Fill: white, Words: "mild: " + figure(of[0]) + " in 100"})
	big := leaves.Big{Label: "Together", Value: thousands(near4(all)) + " SHU"}
	say := says("In 100 grains by weight " + figure(of[1]) + " are of the hot one. The mixture has " + leaves.Num(percent(all, parts[1].SHU)) + "% of the heat that the hot one has alone.")
	if parts[1].SHU == 0 {
		say = says("The hot one has no heat set, so it adds none.")
	}
	draw := leaves.Draw{What: grains(of), Low: 420, Weight: 2}
	return leaves.Leaf{
		Title: out.Title, Kind: out.Kind, Credit: out.Credit, Middle: out.Middle, Foot: out.Foot,
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{set, big, say}}, {Share: 1, Blocks: []leaves.Block{draw, signs(2, key...), note}}}, Tall: []leaves.Block{set, big, draw, signs(2, key...), say, note},
	}
}

func percent(part, of float64) float64 {
	if of == 0 {
		return 0
	}
	return 100 * part / of
}

// otherBurns are what is hot by another molecule than a chilli.
var otherBurns = []string{"black-pepper", "ginger", "black-mustard", "sichuan-pepper"}

// refusal is why something may not be put into a mixture.
func refusal(err error) string {
	if errors.Is(err, heat.ErrOtherBurn) {
		return "refused: it burns by another molecule, so it has no Scoville units"
	}
	return "refused: no paper that we read measured its heat"
}

// hotter are the chillies measured, one row for each sample, then those that are refused with why.
func (b *Book) hotter(from int) leaves.Leaf {
	l := compendium.List{Title: "Chillies measured", Credit: "Samples: open papers, CC BY 4.0, each named with its sample. Dried fruit.", Wide: 14, Tall: deepRows, Middle: way("The tool", Laboratory, hotmixView, "")}
	var no []leaves.Item
	for _, t := range b.kept(chilli) {
		c := heat.One(b.Heat, t.ID)
		if err := heat.Takes(c, false); err != nil {
			no = append(no, leaves.Item{Name: t.Name, Line: refusal(err)})
			continue
		}
		for _, s := range c.Samples {
			if !s.None {
				of, how := s.Of, ""
				if at := strings.LastIndex(of, ", "); at > 0 {
					of, how = of[:at], of[at+2:]
				}
				l.Rows = append(l.Rows, leaves.Item{Name: t.Name, Under: of, Line: how, End: thousands(s.SHU), Act: leaves.To(leaves.At(Laboratory, hotmixView, ""), leaves.Preset{Dial: hotHeat, To: int(math.Round(s.SHU))})})
			}
		}
	}
	for _, id := range otherBurns {
		no = append(no, leaves.Item{Name: b.entry(id).Name, Line: refusal(heat.Takes(heat.Chilli{}, true))})
	}
	l.Rows = append(l.Rows, no...)
	return l.Leaf(from)
}
