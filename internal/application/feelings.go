package application

import (
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/told"
)

// themeSays are the sentences of a theme that open in some way, with whose they are.
func (b *Book) themeSays(id string, opens ...string) (words []string, from []cited.Words) {
	for _, w := range b.one(theme, id).Words {
		for _, s := range w.Sentences {
			if slices.ContainsFunc(opens, func(o string) bool { return strings.HasPrefix(s, o) }) {
				words = append(words, s)
				from = append(from, cited.Words{Sentences: []string{s}, From: w.From})
			}
		}
	}
	return words, from
}

const chilliHeat, coldAndTingle = "chilli-heat", "heat-cold-and-tingle"

// howHot is how the heat of a chilli is measured, by tongues and by a machine (FR-043).
func (b *Book) howHot() leaves.Leaf {
	tongues, a := b.themeSays(chilliHeat, "In the Scoville organoleptic", "Decreasing concentrations", "The heat level is based")
	machine, c := b.themeSays(chilliHeat, "An alternative method")
	const factors = "The paper counts each capsaicinoid and multiplies: 16.1 for capsaicin and dihydrocapsaicin, 9.3 for nordihydrocapsaicin. The factors are a custom: others use 15 or 16."
	left := []leaves.Block{bar("By five tongues, 1912", ""), leaves.Draw{What: tasters, Low: 330, Most: 420}, leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: red, Words: "tastes the burn"}, {Fill: white, Words: "tastes none"}}}, says(tongues...)}
	right := []leaves.Block{bar("By a machine", ""), leaves.Draw{What: trace, Low: 330, Most: 420}, says(machine...), says(factors)}
	out := beside(leaves.Leaf{
		Title: "How heat is measured", Kind: compendium.Schematic, Middle: back(Chillies), Foot: []leaves.Button{way("Heat units", Laboratory, unitsView, ""), way("Hot with mild", Laboratory, hotmixView, "")},
		Credit: "Words: " + compendium.Tellers(append(a, c...)) + ". Factors: PMC6269802. The drawings are ours; the hills are of no one sample.",
	}, 1, left, right)
	return out
}

// tasters are five tasters over ever weaker cups.
func tasters(r leaves.Room) (out []leaves.Mark) {
	const heads = 5
	each := r.W / 4
	for i, c := range []struct {
		fill  leaves.Fill
		taste int
		words string
	}{{red, heads, "strong"}, {leaves.Fill{Hue: leaves.Red, Pattern: "up"}, heads, "weaker"}, {leaves.Fill{Hue: leaves.Red, Pattern: "dots"}, 4, "weaker still"}, {leaves.Fill{Hue: leaves.White, Pattern: "dots"}, 2, "three cannot"}} {
		x := each * float64(i)
		cup, top, w, h := x+each*.24, r.H*.46, each*.52, r.H*.34
		body := func(from, side float64, fill leaves.Fill) leaves.Poly {
			y := top + h*from
			in := w * .12 * from
			return leaves.Poly{At: [][2]float64{{cup + in, y}, {cup + w*.12, top + h}, {cup + w*.88, top + h}, {cup + w - in, y}}, Fill: &fill, Edge: side}
		}
		out = append(out, body(0, 5, white), body(.2, 3, c.fill), leaves.Text{Words: c.words, X: x + each/2, Y: r.H * .95, Px: smallPx, Least: leastPx, Room: each - 16, Anchor: leaves.Middle})
		for t := range heads {
			cx, cy, round := x+each*(.18+.16*float64(t)), r.H*.14, min(22, each*.07)
			fill := white
			if t < c.taste {
				fill = red
			}
			wide := each * .065
			out = append(out, leaves.Poly{At: [][2]float64{{cx - wide, cy + r.H*.19}, {cx - wide*.6, cy + round}, {cx + wide*.6, cy + round}, {cx + wide, cy + r.H*.19}}, Fill: &fill, Edge: 4}, leaves.Disc{X: cx, Y: cy, R: round, Fill: fill, Edge: 4})
		}
		if i > 0 {
			out = append(out, leaves.Poly{At: [][2]float64{{x - 20, r.H*.62 - 16}, {x + 2, r.H * .62}, {x - 20, r.H*.62 + 16}}, Edge: 6})
		}
	}
	return out
}

// trace is a made-up trace of the machine: the parts leave its column one after another, each making a hill.
func trace(r leaves.Room) []leaves.Mark {
	const left, points, narrow = 30.0, 300, .028
	hills := []struct {
		at, high float64
		name     string
	}{{.19, .12, "nordihydrocapsaicin"}, {.5, .9, "capsaicin"}, {.81, .6, "dihydrocapsaicin"}}
	base, wide := r.H*.72, r.W-left
	line := make([][2]float64, 0, points+3)
	for i := range points + 1 {
		t, y := float64(i)/points, 0.0
		for _, h := range hills {
			y += h.high * math.Exp(-math.Pow((t-h.at)/narrow, 2))
		}
		line = append(line, [2]float64{left + wide*t, base - r.H*.66*y - 3})
	}
	fill := yellow
	out := []leaves.Mark{leaves.Poly{At: append(line, [2]float64{r.W, base}, [2]float64{left, base}), Fill: &fill, Edge: 5}, leaves.Poly{At: [][2]float64{{left, 8}, {left, base}, {r.W, base}}, Edge: 5}}
	for _, h := range hills {
		out = append(out, leaves.Text{Words: h.name, X: left + wide*h.at, Y: base + 42, Px: 32, Least: leastPx, Room: r.W * .34, Anchor: leaves.Middle})
	}
	return append(out, leaves.Text{Words: "time in the column →", X: r.W, Y: base + 86, Px: 32, Anchor: leaves.End})
}

// felt is a molecule with what the mouth is told by it and the entry it is shown with.
type felt struct{ molecule, entry, says, view string }

var feelings = []felt{
	{"capsaicin", "chilli", "Chillies: a burn", heatView}, {"piperine", "black-pepper", "Pepper: a burn", heatView}, {"6-gingerol", "ginger", "Fresh ginger: warmth", heatView},
	{"allyl-isothiocyanate", "black-mustard", "Mustard: a sting", heatView}, {"hydroxy-alpha-sanshool", "sichuan-pepper", "Sichuan pepper: a tingle", tingleView}, {"minus-menthol", "peppermint", "Peppermint: cold", coldView},
}

// feltCard is a photograph beside the molecule.
func (b *Book) feltCard(f felt) leaves.Card {
	t := b.one(molecule, f.molecule)
	face, draw := b.pages.Face(b.entry(f.entry)), b.structure(f.molecule)
	return leaves.Card{Name: f.says, Under: []string{t.Name}, Act: b.pages.Act(told.Ref(molecule + "/" + f.molecule)), Draw: func(r leaves.Room) []leaves.Mark {
		half := r
		half.W = r.W * .52
		return append([]leaves.Mark{leaves.Photo{Picture: face, W: r.W * .44, H: r.H}}, leaves.Shifted(draw(half), r.W*.48, 0)...)
	}}
}

// feels is what the mouth takes for heat, cold, a sting or a tingle (FR-044).
func (b *Book) feels() leaves.Leaf {
	words, from := b.themeSays(coldAndTingle, "Chemesthetic sensations arise", "These chemical-induced")
	var cards []leaves.Card
	for _, f := range feelings {
		cards = append(cards, b.feltCard(f))
	}
	note := leaves.Note{Words: "Scoville units belong to chillies alone, so nothing here is given any."}
	return leaves.Leaf{
		Title: "Heat, cold, sting and tingle", Kind: compendium.Sourced, Credit: "Words: " + briefly(from) + ". Molecules: " + pubchem + ". " + eachOwn, Middle: back(Chillies),
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{says(words...), leaves.Grid{Cards: cards, Across: 3, Low: 320}, atomKey(4), note}}}, Tall: []leaves.Block{says(words...), leaves.Grid{Cards: cards, Across: 2, Low: 380}, atomKey(2), note},
		Foot: []leaves.Button{way("Heat", Chillies, heatView, ""), way("Cold", Chillies, coldView, ""), way("Tingle", Chillies, tingleView, "")},
	}
}

// feelingWords are what each of the three pages opens with: the start of the sentences that are of it.
var feelingWords = map[string]struct {
	title  string
	speaks []string
}{
	heatView:   {"Heat and sting", []string{"heat", "burn", "pungen", "capsaicin", "piperine", "mustard"}},
	coldView:   {"Cold", []string{"menthol", "cool", "cold"}},
	tingleView: {"Tingle", []string{"tingl", "sanshool", "50 hertz", "Hz", "numb"}},
}

const feelingSays = 5

// feeling is what is said of one of the feelings.
func (b *Book) feeling(view string) leaves.Leaf {
	f := feelingWords[view]
	var from []cited.Words
	var words []string
	for _, w := range b.one(theme, coldAndTingle).Words {
		for _, s := range w.Sentences {
			if len(words) < feelingSays && slices.ContainsFunc(f.speaks, func(o string) bool { return strings.Contains(strings.ToLower(s), strings.ToLower(o)) }) {
				words, from = append(words, s), append(from, w)
			}
		}
	}
	var cards []leaves.Card
	for _, x := range feelings {
		if x.view == view {
			cards = append(cards, b.feltCard(x))
		}
	}
	across := min(len(cards), 2)
	return beside(leaves.Leaf{
		Title: f.title, Kind: compendium.Sourced, Credit: "Words: " + briefly(from) + ". Molecules: " + pubchem + ". " + eachOwn, Middle: way("The feelings", Chillies, feelView, ""),
		Foot: []leaves.Button{b.to("All the words of it", told.Ref(theme+"/"+coldAndTingle))},
	}, 1.2, []leaves.Block{leaves.Grid{Cards: cards, Across: across, Low: 380, Most: 760}, atomKey(2)}, []leaves.Block{says(words...)})
}
