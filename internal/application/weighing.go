package application

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"

	"infusica/internal/domain/workings"
)

// weights are the weights of a blend's recipe.
type weights = workings.Amounts

// The dials of a blend by weight: which one, how much of it is wanted and the parts of one's own.
const (
	blendDial = "shares.blend"
	wantDial  = "shares.want"
	manyDial  = "own.many"
	whatDial  = "own.what"
	shareDial = "own.share"
	gramDial  = "own.gram"

	firstBlend = "beeton-herb-powder"
	firstWant  = 60
	leastParts = 2
	mostParts  = 6
)

// firstParts are the parts that a blend of one's own begins with: the first three with a share and a weight.
var firstParts = []struct {
	id     string
	share  int
	weight int
}{{"coriander-seed", 50, 20}, {"cumin", 25, 10}, {"black-pepper", 20, 10}, {"clove", 0, 0}, {"cardamom", 0, 0}, {"nutmeg", 0, 0}}

const firstMany = 3

func nth(dial string, i int) string { return dial + "." + strconv.Itoa(i) }

func (b *Book) sharesRack(r dials.Rack) {
	all := b.whole
	r[blendDial] = upTo(len(all) - 1)
	d := r[blendDial]
	d.First = placeOfBlend(all, firstBlend)
	r[blendDial] = d
	r[wantDial] = dials.Dial{Least: 1, First: firstWant, Most: mostGrams, Per: 1, Taps: compendium.ByWeight}
	r[manyDial] = dials.Dial{Least: leastParts, First: firstMany, Most: mostParts, Per: 1, Taps: [][2]int{{mostParts, 1}}}
	things := b.compared()
	for i, p := range firstParts {
		what := upTo(len(things) - 1)
		what.First = placeOf(things, p.id)
		r[nth(whatDial, i)] = what
		r[nth(shareDial, i)] = dials.Dial{First: p.share * workings.Finest, Most: 100 * workings.Finest, Per: workings.Finest, Taps: [][2]int{{100 * workings.Finest, workings.Finest}}}
		r[nth(gramDial, i)] = dials.Dial{First: p.weight, Most: mostGrams, Per: 1, Taps: compendium.ByWeight}
	}
}

// stripFills are the fills of the parts of a blend, in their order.
var stripFills = []leaves.Fill{
	{Hue: leaves.Green}, {Hue: leaves.Yellow, Pattern: "dots"}, {Hue: leaves.Cyan, Pattern: "up"}, {Hue: leaves.White, Pattern: "cross"}, {Hue: leaves.Orange, Pattern: "level"}, {Hue: leaves.Red, Pattern: "down"}, {Hue: leaves.Purple, Pattern: "dots"}, {Hue: leaves.Yellow, Pattern: "grid"},
}

// strip is a blend as one bar cut into its shares, each with its number; what is missing of a whole stays open.
func strip(shares []float64) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const over, tag, apart, enough = 46.0, 54.0, 44.0, 99.5
		all, narrow := 0.0, false
		for _, s := range shares {
			all += s
			narrow = narrow || r.W*s/100 < tag+12
		}
		scale, top := r.W/max(100, all), 6.0
		if narrow {
			top = over
		}
		at, free := 0.0, 0.0
		for i, s := range shares {
			w, name := scale*s, figure(i+1)
			mid := at + w/2
			out = append(out, leaves.Box(at, top, w, r.H-top-6, stripFills[i%len(stripFills)], 4))
			if narrow {
				x := max(mid, free)
				out = append(out, leaves.Text{Words: name, X: min(x, r.W-12), Y: over - 12, Px: labelPx, Looks: leaves.Bold, Anchor: leaves.Middle})
				free = x + apart
			} else {
				y := top + (r.H-top-6)/2
				out = append(out, leaves.Box(mid-tag/2, y-27, tag, 54, white, 3), leaves.Text{Words: name, X: mid, Y: y + 14, Px: 40, Looks: leaves.Bold, Anchor: leaves.Middle})
			}
			at += w
		}
		if all < enough && r.W-at > tag {
			out = append(out, leaves.Poly{At: [][2]float64{{at, top}, {r.W, top}, {r.W, r.H - 6}, {at, r.H - 6}, {at, top}}, Edge: 6, Ink: leaves.Red}, leaves.Text{Words: "?", X: (at + r.W) / 2, Y: top + (r.H-top)/2 + 14, Px: 44, Looks: leaves.Bold, Anchor: leaves.Middle})
		}
		return out
	}
}

// oneTenth is a share or a weight to a tenth.
func oneTenth(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }

func percentOf(v float64) string { return oneTenth(v) + "%" }

// percentExact is a percentage with every digit it has.
func percentExact(v float64) string { return leaves.Exact(v) + "%" }

const roundedNote = "The shares shown are rounded to a tenth, so what is shown may not add up to 100.0; the weights are worked out from the whole ones."

// inGrams is a mass to set, its limits with their unit once.
func inGrams(d leaves.Reckoner, dial, label string) leaves.Setting {
	s := d.Setting(dial, label, compendium.Grams)
	s.Limits = leaves.Exact(float64(d.Rack[dial].Least)/float64(d.Rack[dial].Per)) + " to " + compendium.Grams(mostGrams)
	return s
}

func want(d leaves.Reckoner) leaves.Settings {
	return leaves.Settings{Rows: [][]leaves.Setting{{inGrams(d, wantDial, "You want")}}}
}

// The measure before a part and after it, as the books write them.
var (
	measureFirst = regexp.MustCompile(`^[\d½¼¾⅓⅔ /-]+(tbsp|teaspoons?|cups?|oz\.?|ounces?|lbs?\.?)( \([^)]*\))?( of)? `)
	measureLast  = regexp.MustCompile(`,? ([\d/]+ oz\.?|(half an|one|two|four|eight) ounces?\.?)$`)
)

// partOnly is a line of a recipe without its measure, which stands beside it in grams.
func partOnly(line string) string {
	return capital(strings.TrimSuffix(measureLast.ReplaceAllString(measureFirst.ReplaceAllString(line, ""), ""), "."))
}

// byWeight is a recipe by its shares, for any total (FR-087).
func (b *Book) byWeight(d leaves.Reckoner) leaves.Leaf {
	a := b.whole[d.At(blendDial)]
	r := b.Almanac.Recipes.One(a.Recipe)
	total := d.In(wantDial)
	shares := make([]float64, len(a.Rows))
	table := leaves.Table{Heads: []string{"", "In the book", "Share", "For " + compendium.Grams(total)}, Shares: []float64{2.5, 1.1, .9, 1.1}, Low: 58, Most: 90}
	for i, l := range a.Rows {
		shares[i] = l.Share
		table.Rows = append(table.Rows, []string{figure(i+1) + ". " + partOnly(l.Line), oneTenth(l.Grams) + " g", percentOf(l.Share), leaves.Num(total*l.Share/100) + " g"})
	}
	say := "Every line of this recipe has a weight. The weights and their shares are those of the book; choose a total and the weights for it follow."
	if a.Recipe == firstBlend {
		say = "Mrs Beeton's herb powder of 1861, in ounces: one of each, two of parsley. Weigh the parts and their shares follow; choose a total and the weights do."
	}
	const note = "An ounce is 28.35 g; what a spoon weighs is from the American table. Weigh things: a spoon of one herb is not the weight of a spoon of another. " + roundedNote
	short, _, _ := strings.Cut(r.Name, ",")
	drawn := func(low, most int) leaves.Block { return leaves.Draw{What: strip(shares), Low: low, Most: most} }
	see := leaves.See{Ways: []leaves.Button{b.to("The recipe", told.Ref(almanac.RecipeSort+"/"+r.ID)), way("Spoons and grams", Laboratory, spoonView, "")}}
	photo := b.one(herb, "parsley").Photographs
	caption := "Parsley, two parts of the six"
	if a.Recipe != firstBlend {
		photo, caption = r.Photographs, ""
	}
	shot := func(low int) (out []leaves.Block) {
		for _, p := range photo[:min(1, len(photo))] {
			said := caption
			if said == "" {
				said = b.Almanac.Gallery.One(p).Shows
			}
			out = append(out, leaves.Shot{Picture: b.pages.Picture(p), Says: said, Low: low, Weight: 1})
		}
		return out
	}
	return leaves.Leaf{
		Title: "A blend by weight", Called: "A blend by weight: " + r.Name, Kind: compendium.WorkedOut, Credit: r.From.Name + ", " + r.From.Licence + ". " + b.pages.Credit(nil, photo[:min(1, len(photo))]...), Middle: toolsBack,
		Wide: []leaves.Column{{Share: 1.35, Blocks: []leaves.Block{bar(short, count(len(a.Rows), "parts")), drawn(170, 210), table, leaves.Note{Words: note}}}, {Share: 1, Blocks: flat([]leaves.Block{want(d), says(say)}, shot(300), []leaves.Block{see})}},
		Tall: flat([]leaves.Block{bar(short, count(len(a.Rows), "parts")), want(d), drawn(190, 230), table}, shot(260), []leaves.Block{says(say), leaves.Note{Words: note}, see}),
		Foot: []leaves.Button{way("Another blend", Laboratory, blendsView, ""), way("Set the shares", Laboratory, ownView, ""), way("Weigh your own", Laboratory, weighView, ""), again(blendDial, wantDial)},
	}
}

// weighedBlends are the recipes to choose from: those of which every part has a weight.
func (b *Book) weighedBlends() leaves.Leaf {
	l := compendium.List{Title: "Another blend", Middle: way("The tool", Laboratory, sharesView, ""), Over: []leaves.Block{says("Those whose parts all have a weight, in the recipe itself or by the American table of what a spoon weighs. The rest name a leaf, a pinch or a handful.")}}
	var listed []*almanac.Recipe
	for i, a := range b.whole {
		r := b.Almanac.Recipes.One(a.Recipe)
		listed = append(listed, r)
		l.Rows = append(l.Rows, leaves.Item{Name: r.Name, Under: r.Book, End: count(len(a.Rows), "parts"), Act: leaves.To(leaves.At(Laboratory, sharesView, ""), leaves.Preset{Dial: blendDial, To: i})})
	}
	l.Credit = fromWhere(listed)
	return l.Leaf(0)
}

// ownPart is the nth part of a blend of one's own.
func (b *Book) ownPart(d leaves.Reckoner, i int) *almanac.Thing {
	return b.compared()[d.At(nth(whatDial, i))]
}

// ownDials are all the dials of a blend of one's own but those of the other way.
func ownDials(of string) []string {
	out := []string{manyDial, wantDial}
	for i := range firstParts {
		out = append(out, nth(whatDial, i), nth(of, i))
	}
	return out
}

// parts are the photographs of the parts of one's own, each of which chooses another.
func (b *Book) parts(d leaves.Reckoner, with string, says func(int) string) leaves.Grid {
	many := d.At(manyDial)
	grid := leaves.Grid{Across: min(many, 3), Low: 230, Most: cardMost, Px: smallPx}
	if many > firstMany {
		grid.Low = 170
	}
	for i := range many {
		t := b.ownPart(d, i)
		to := leaves.At(Laboratory, partOfView, strconv.Itoa(i))
		to.With = with
		c := leaves.Card{Name: fmt.Sprintf("%d. %s", i+1, t.Name), Under: []string{says(i)}, Picture: b.pages.Face(t), Act: leaves.To(to)}
		grid.Cards = append(grid.Cards, orNone(c))
	}
	return grid
}

// addOrTake are the buttons for one part more and one less, where there may be one.
func addOrTake(d leaves.Reckoner) (out []leaves.Button) {
	many := d.At(manyDial)
	if many < mostParts {
		out = append(out, chosen("Add a part", manyDial, many+1))
	}
	if many > leastParts {
		out = append(out, chosen("One part less", manyDial, many-1))
	}
	return out
}

func (b *Book) ownSettings(d leaves.Reckoner, dial, limits string, said func(float64) string) (out [][]leaves.Setting) {
	const across = 2
	many := d.At(manyDial)
	for i := range many {
		name := figure(i+1) + ". " + b.ownPart(d, i).Name
		if many > firstMany { // two stand side by side; the photographs have the names with the numbers
			name = "Part " + figure(i+1)
		}
		one := d.Setting(nth(dial, i), name, said)
		one.Limits = limits
		if many > firstMany && i%across == 1 {
			out[len(out)-1] = append(out[len(out)-1], one)
			continue
		}
		out = append(out, []leaves.Setting{one})
	}
	return out
}

// ownShares is a blend of one's own by shares; those that make no whole weigh out nothing (FR-088).
func (b *Book) ownShares(d leaves.Reckoner) leaves.Leaf {
	many := d.At(manyDial)
	shares := make([]float64, many)
	for i := range shares {
		shares[i] = d.In(nth(shareDial, i))
	}
	total := d.In(wantDial)
	grams, err := workings.Weighed(shares, total)
	under := func(i int) string { return leaves.Exact(shares[i]) + "%" }
	foot := addOrTake(d)
	var told []leaves.Block
	if err != nil {
		off := workings.Missing(shares)
		label, words := "Missing", fmt.Sprintf("These shares make %s%%, so nothing is weighed out yet. The app will not stretch them unasked: you may have left something out.", leaves.Num(100-off))
		if off < 0 {
			label, words = "Too much", fmt.Sprintf("These shares make %s%%, so nothing is weighed out yet. The app will not cut them unasked.", leaves.Num(100-off))
		}
		told = []leaves.Block{leaves.Big{Label: label, Value: leaves.Num(math.Abs(off)) + "%", Fill: leaves.Red}, says(words)}
		if to, err := workings.Stretched(shares); err == nil {
			var put []leaves.Preset
			for i, s := range to {
				put = append(put, leaves.Preset{Dial: nth(shareDial, i), To: int(math.Round(s * workings.Finest))})
			}
			foot = append(foot, leaves.Button{Label: "Stretch to 100%", Act: leaves.Put(put...)})
		}
	} else {
		under = func(i int) string { return leaves.Exact(shares[i]) + "%: " + leaves.Num(grams[i]) + " g" }
		told = []leaves.Block{leaves.Big{Label: "The shares make", Value: "100%"}, says("They make a whole, so each part has its weight for " + compendium.Grams(total) + ".")}
	}
	title := "Shares of your own"
	if err != nil {
		title = "Shares that make no whole"
	}
	set := leaves.Settings{Rows: append(b.ownSettings(d, shareDial, "0 to 100%", percentExact), []leaves.Setting{inGrams(d, wantDial, "You want")})}
	draw := leaves.Draw{What: strip(shares), Low: 170, Most: 230}
	grid := b.parts(d, ownView, under)
	return leaves.Leaf{
		Title: title, Called: "Shares of your own", Kind: compendium.WorkedOut, Credit: "Weight = total × share ÷ 100. An example of the app's own. " + eachOwn, Middle: toolsBack, Foot: append(foot, again(ownDials(shareDial)...)),
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{set}}, {Share: 1.15, Blocks: flat([]leaves.Block{draw}, told, []leaves.Block{grid})}}, Tall: flat([]leaves.Block{draw, set}, told, []leaves.Block{grid}),
	}
}

// ownWeights is a blend of one's own by the weight of each part. One without a weight is asked for, never taken as
// nothing (FR-087, FR-088).
func (b *Book) ownWeights(d leaves.Reckoner) leaves.Leaf {
	many := d.At(manyDial)
	grams, empty := make([]float64, many), ""
	for i := range grams {
		if grams[i] = d.In(nth(gramDial, i)); grams[i] == 0 && empty == "" {
			empty = figure(i+1) + ", " + lowered(b.ownPart(d, i))
		}
	}
	total := d.In(wantDial)
	set := leaves.Settings{Rows: append(b.ownSettings(d, gramDial, "0 to "+compendium.Grams(mostGrams), compendium.Grams), []leaves.Setting{inGrams(d, wantDial, "You want")})}
	out := leaves.Leaf{Title: "Weigh your own", Kind: compendium.WorkedOut, Credit: "Share = weight ÷ all the weights. An example of the app's own. " + eachOwn, Middle: toolsBack, Foot: append(addOrTake(d), way("Set the shares", Laboratory, ownView, ""), again(ownDials(gramDial)...))}
	var right []leaves.Block
	under := func(i int) string { return compendium.Grams(grams[i]) }
	shares, err := workings.Shares(grams)
	if empty != "" || err != nil {
		right = []leaves.Block{leaves.Big{Label: "No weight yet", Value: "part " + empty, Fill: leaves.Red}, says("Give that part a weight. The app does not take it as 0, for then it would not be in the blend.")}
	} else {
		table := leaves.Table{Heads: []string{"", "Weighed", "Share", "For " + compendium.Grams(total)}, Shares: []float64{2, 1.1, 1, 1.2}, Low: 52, Most: 90}
		for i, s := range shares {
			table.Rows = append(table.Rows, []string{figure(i+1) + ". " + b.ownPart(d, i).Name, compendium.Grams(grams[i]), percentOf(s), leaves.Num(total*s/100) + " g"})
		}
		right = []leaves.Block{leaves.Draw{What: strip(shares), Low: 170, Most: 220}, table, leaves.Note{Words: roundedNote}}
	}
	left, grid := []leaves.Block{set}, b.parts(d, weighView, under)
	if many > firstMany { // the table takes the room beside them
		return beside(out, 1, append(left, grid), right)
	}
	return beside(out, 1, left, append(right, grid))
}

// partOf is the page on which a part of one's own is chosen; With is the tool it goes back to.
func (b *Book) partOf(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	n, err := strconv.Atoi(at.ID)
	if err != nil || n < 0 || n >= mostParts || at.With != ownView && at.With != weighView {
		return leaves.Leaf{}, false
	}
	dial := nth(whatDial, n)
	l := compendium.List{Title: fmt.Sprintf("Choose part %d", n+1), Credit: "Plant names: " + kew + ".", Middle: way("The tool", Laboratory, at.With, "")}
	for i, t := range b.compared() {
		row := leaves.Item{Name: t.Name, End: b.sortOf(t.ID), Act: leaves.To(leaves.At(Laboratory, at.With, ""), leaves.Preset{Dial: dial, To: i})}
		if i == d.At(dial) {
			row.End = "chosen"
		}
		l.Rows = append(l.Rows, row)
	}
	return l.Leaf(at.From), true
}
