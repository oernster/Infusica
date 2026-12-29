package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"

	"infusica/internal/domain/workings"
)

// inPowder is what a word of an old recipe for curry powder is of, how it is called and its fill.
type inPowder struct {
	word, called string
	fill         leaves.Fill
}

// powders are the words in the order the shares stand in; the first that a line holds counts.
var powders = []inPowder{
	{"coriander", "coriander", leaves.Fill{Hue: leaves.Yellow, Pattern: "dots"}}, {"turmeric", "turmeric", orange}, {"cummin", "cumin", leaves.Fill{Hue: leaves.White, Pattern: "up"}}, {"cumin", "cumin", leaves.Fill{Hue: leaves.White, Pattern: "up"}},
	{"carum", "“carum” seed", leaves.Fill{Hue: leaves.White, Pattern: "grid"}}, {"nugreek", "fenugreek", leaves.Fill{Hue: leaves.Yellow, Pattern: "level"}}, {"cayenne", "cayenne or chillies", red}, {"chilli", "cayenne or chillies", red},
	{"ginger", "ginger", leaves.Fill{Hue: leaves.Cyan, Pattern: "up"}}, {"cassia", "cassia; “cinnamon-seed”", leaves.Fill{Hue: leaves.Orange, Pattern: "waves"}}, {"cinnamon", "cassia; “cinnamon-seed”", leaves.Fill{Hue: leaves.Orange, Pattern: "waves"}},
	{"mustard", "mustard seed", leaves.Fill{Hue: leaves.Cyan}}, {"allspice", "allspice", leaves.Fill{Hue: leaves.Purple}}, {"bay", "bay leaf", herbFill}, {"saffron", "“saffron”", leaves.Fill{Hue: leaves.Red, Pattern: "dots"}}, {"pepper", "black pepper", black},
}

// powder is which of them a line of a recipe is.
func powder(line string) inPowder {
	line = strings.ToLower(line)
	i := slices.IndexFunc(powders, func(p inPowder) bool { return strings.Contains(line, p.word) })
	return powders[max(i, 0)]
}

// fiveCurries are the recipes of the drawing, each by its book.
var fiveCurries = []struct{ recipe, name, book string }{
	{"acton-arnott-curry-powder", "Mr. Arnott's", "Acton, 1845"}, {"acton-bengal-1", "Bengal 1", "Acton, 1845"}, {"acton-bengal-2", "Bengal 2", "Acton, 1845"}, {"beeton-curry-powder", "Indian", "Beeton, 1861"}, {"santiagoe-55", "No. 55", "Santiagoe, 1889"},
}

// amountsOf are the weights of a recipe; the zero ones for none.
func (b *Book) amountsOf(recipe string) workings.Amounts {
	if i := slices.IndexFunc(b.Amounts, func(a workings.Amounts) bool { return a.Recipe == recipe }); i >= 0 {
		return b.Amounts[i]
	}
	return workings.Amounts{}
}

// half rounds a share up from the half; a half that was worked out may fall short of it by less than this.
const half = .5 + 1e-9

// curries are five powders of one name, cut into their shares (FR-036).
func (b *Book) curries() leaves.Leaf {
	key := leaves.Key{Across: 1}
	turmeric := make([]float64, len(fiveCurries))
	for _, p := range powders {
		used := slices.ContainsFunc(fiveCurries, func(c struct{ recipe, name, book string }) bool {
			return slices.ContainsFunc(b.amountsOf(c.recipe).Rows, func(l workings.Line) bool { return powder(l.Line).called == p.called })
		})
		if used && !slices.ContainsFunc(key.Rows, func(k leaves.Keyed) bool { return k.Words == p.called }) {
			key.Rows = append(key.Rows, leaves.Keyed{Fill: p.fill, Words: p.called})
		}
	}
	for i, c := range fiveCurries {
		for _, l := range b.amountsOf(c.recipe).Rows {
			if powder(l.Line).called == "turmeric" {
				turmeric[i] += l.Share
			}
		}
	}
	draw := func(low int) leaves.Draw {
		return leaves.Draw{Low: low * len(fiveCurries), Most: 270 * len(fiveCurries), Weight: 1, What: func(r leaves.Room) (out []leaves.Mark) {
			const first, deepest = 268.0, 150.0
			step := r.H / float64(len(fiveCurries))
			for i, c := range fiveCurries {
				y := step * (float64(i) + .5)
				out = append(out, leaves.Text{Words: c.name, Y: y - 6, Px: labelPx, Least: leastPx, Looks: leaves.Bold, Room: first - 16}, leaves.Text{Words: c.book, Y: y + 36, Px: smallPx, Looks: leaves.Slanted, Room: first - 16, Least: leastPx})
				rows := slices.Clone(b.amountsOf(c.recipe).Rows)
				slices.SortStableFunc(rows, func(x, z workings.Line) int {
					at := func(l workings.Line) int { return slices.Index(powders, powder(l.Line)) }
					return cmp.Compare(at(x), at(z))
				})
				at, deep := first, min(step-26, deepest)
				for _, l := range rows {
					long := (r.W - first) * l.Share / 100
					out = append(out, leaves.Box(at, y-deep/2, long, deep, powder(l.Line).fill, 3))
					n := figure(int(l.Share + half))
					if w := r.Width(n, labelPx, leaves.Bold); long > w+16 {
						out = append(out, leaves.Box(at+long/2-w/2-7, y-24, w+14, 46, white, 0), leaves.Text{Words: n, X: at + long/2, Y: y + 13, Px: labelPx, Looks: leaves.Bold, Anchor: leaves.Middle})
					}
					at += long
				}
			}
			return out
		}}
	}
	first := fmt.Sprintf("One name, five powders. Turmeric is %d parts in a hundred of the one with the most and is not named at all in the last.", int(slices.Max(turmeric)+half))
	const how = "From the ounces that each book prints; parts by mass, to a whole one."
	const left = "Two words are left as printed: Beeton's cinnamon-seed, whose meaning we do not know; Santiagoe's saffron, which may well be turmeric."
	wide := key
	key.Across = 2
	return leaves.Leaf{
		Title: "Five curry powders", Kind: compendium.WorkedOut, Middle: back(Blends),
		Credit: "Eliza Acton, 1845; Isabella Beeton, 1861; Daniel Santiagoe, 1889; public domain in the United States. Shares worked out by us.",
		Wide:   []leaves.Column{{Share: 1.7, Blocks: []leaves.Block{draw(130)}}, {Share: 1, Blocks: []leaves.Block{says(first), wide, leaves.Note{Words: how}, leaves.Note{Words: left}}}},
		Tall:   []leaves.Block{says(first), draw(160), key, says(how), leaves.Note{Words: left}},
		Foot:   []leaves.Button{way("The recipes", Kitchen, recipesView, "curry"), b.to("Curry powder", "blend/curry-powder"), way("A blend by weight", Laboratory, sharesView, "")},
	}
}
