package application

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/told"

	"infusica/internal/domain/measured"
)

// The views of smell and science.
const (
	moleculeView  = "molecule"
	moleculesView = "molecules"
	groupView     = "group"
	plantView     = "plant"
	whichView     = "which"
	smellView     = "smell"
	mirrorView    = "mirror"
	pairsView     = "pairs"
	greenView     = "green"
	oilweekView   = "oil"
	insideView    = "inside"
	fakeView      = "jar"
	themeView     = "theme"
	themesView    = "themes"
)

func (b *Book) science(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.scienceOpens(), true
	case moleculesView:
		return b.moleculeCards(at.From), true
	case groupView:
		return b.byGroup(at.From), true
	case plantView:
		if at.ID != "" {
			return b.inPlant(at.ID)
		}
		return b.byPlant(at.From), true
	case whichView:
		return b.which(at.ID)
	case moleculeView:
		return b.oneMolecule(at.ID)
	case smellView:
		return b.smells(), true
	case mirrorView:
		return b.mirror(), true
	case pairsView:
		return b.otherPairs(), true
	case greenView:
		return b.green(), true
	case oilweekView:
		return b.oilByTheWeek(), true
	case insideView:
		return b.insides(at.From), true
	case fakeView:
		return b.jars(), true
	case themesView:
		return b.themesList(), true
	case themeView:
		return b.oneTheme(at)
	}
	return leaves.Leaf{}, false
}

// sentences is how many sentences the themes have.
func (b *Book) sentences() (n int) {
	for _, t := range b.all(theme) {
		n += len(spoken(t.Words))
	}
	return n
}

// scienceOpens are the pages of the subject (FR-046).
func (b *Book) scienceOpens() leaves.Leaf {
	face := func(id string) leaves.Drawing { return leaves.Beside(b.pages.Face(b.entry(id))) }
	picture := func(id string) leaves.Drawing { return b.pages.Beside(id) }
	var cards []leaves.Card
	for _, c := range []struct {
		name, under, view string
		draw              leaves.Drawing
	}{
		{"Where the smell is kept", "glands under the microscope", smellView, picture("spearmint-glands")}, {"The molecules", count(len(b.Molecules), "drawn"), moleculesView, b.structure("eugenol")},
		{"Two smells in a mirror", "caraway and spearmint", mirrorView, b.structure("minus-carvone")}, {"The green that goes", "basil dried at four heats", greenView, face("basil")},
		{"Oil by the week", "rosemary dried in shade", oilweekView, face("rosemary")}, {"Inside a spice", "cut thin and lit from below", insideView, picture("clove-inside")},
		{"What is in the jar", "a survey of oregano", fakeView, face("oregano")}, {"Words of the subject", count(b.sentences(), "sentences, by theme"), themesView, picture("gas-chromatograph")},
	} {
		cards = append(cards, leaves.Card{Name: c.name, Under: []string{c.under}, Draw: c.draw, Act: leaves.To(leaves.At(Science, c.view, ""))})
	}
	hot := leaves.Card{Name: "Hot, cold and tingle", Under: []string{"what the mouth is told"}, Draw: face("chilli"), Act: leaves.To(leaves.At(Chillies, feelView, ""))}
	cards = append(cards[:6:6], append([]leaves.Card{hot}, cards[6:]...)...)
	return leaves.Leaf{Title: subjects[Science-1], Kind: compendium.Sourced, Credit: eachOwn, Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Grid{Cards: cards, Across: 3, Low: 320}}}}, Tall: []leaves.Block{leaves.Grid{Cards: cards, Across: 3, Low: 440}}}
}

// smells is where a leaf keeps its oil (FR-047).
func (b *Book) smells() leaves.Leaf {
	const own = "Bruise a leaf and these break: that is when mint, basil and thyme begin to smell."
	words, from := b.themeSays("where-the-smell-is-kept", "Essential oils, volatile oils", "Trichomes")
	shot := func(id string, low int, weight float64) leaves.Block {
		return leaves.Shot{Picture: b.pages.Picture(id), Says: b.Almanac.Gallery.One(id).Shows, Low: low, Weight: weight}
	}
	letters := pair(1, []leaves.Block{bar("Letters in A", ""), leaves.Facts{Rows: [][2]string{{"a", "a plain hair, no gland"}, {"b", "a round gland, full of oil"}, {"c", "a small gland on a stalk"}}}},
		[]leaves.Block{bar("Letters in B", ""), leaves.Facts{Rows: [][2]string{{"a", "before the oil comes"}, {"b", "a hollow forms"}, {"c", "oil fills it"}, {"d", "hurt: the oil gets out"}}}})
	note := leaves.Note{Words: strings.Join(words, " ")}
	return leaves.Leaf{
		Title: "Where the smell is kept", Kind: compendium.Sourced, Middle: back(Science),
		Credit: "Photographs: spearmint PMC4232691 and basil PMC7826958, CC BY 4.0; thyme PMC3821910, CC BY 3.0, cut to one panel by us. Words: " + compendium.Tellers(from) + ".",
		Wide:   []leaves.Column{{Share: 1.25, Blocks: []leaves.Block{shot("spearmint-glands", 420, 1), letters}}, {Share: 1, Blocks: []leaves.Block{says(own), shot("basil-glands", 200, 1), shot("thyme-gland", 220, 1), note}}},
		Tall:   []leaves.Block{shot("spearmint-glands", 480, 2), letters, says(own), leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1, Blocks: []leaves.Block{shot("basil-glands", 220, 1)}}, {Share: .72, Blocks: []leaves.Block{shot("thyme-gland", 220, 1)}}}}, note},
		Foot:   []leaves.Button{way("Inside a spice", Science, insideView, ""), way("What the oil is made of", Science, moleculesView, ""), way("Oil by the week", Science, oilweekView, "")},
	}
}

// run is one drying: how hot, how it is drawn and how long it took by the paper.
type run struct {
	degrees, minutes int
	hue              string
	dash             [2]float64
}

var runs = []run{{40, 510, leaves.Blue, [2]float64{}}, {50, 270, leaves.Green, [2]float64{26, 12}}, {60, 210, leaves.Orange, [2]float64{10, 10}}, {70, 150, leaves.Red, [2]float64{40, 24}}}

const (
	curvesTable  = "pmc9824209-t2"
	coloursTable = "pmc9824209-t3"
	shadeTable   = "pmc7355710-t1"
	jarsTable    = "pmc4907313-t2"
)

// number is a figure that stands in words, with a minus sign of either kind; false where there is none.
func number(s string) (float64, bool) {
	v, err := strconv.ParseFloat(strings.Replace(s, "−", "-", 1), 64)
	return v, err == nil
}

// fitted are the two numbers of the paper's own curve for a heat: exp(-(k t)^n).
func (b *Book) fitted(degrees int) (k, n float64) {
	printed := measured.One(b.Tables, curvesTable).Cell(fmt.Sprintf("%d °C | Modified Page", degrees), "coefficients").Printed
	first, second, _ := strings.Cut(strings.TrimPrefix(printed, "k = "), "n = ")
	k, _ = number(strings.TrimSpace(first))
	n, _ = number(strings.TrimSpace(second))
	return k, n
}

// green is how long basil takes to dry and what is left of its green (FR-051).
func (b *Book) green() leaves.Leaf {
	const last, hour, step = 540, 60, 5
	hours := make([]float64, last/hour+1)
	for i := range hours {
		hours[i] = float64(i * hour)
	}
	axes := leaves.Axes{X: [2]float64{0, last}, Y: [2]float64{0, 1}, XTicks: hours, YTicks: []float64{0, .5, 1}, XName: "hours in the dryer", YName: "water still in the leaf",
		SayX: func(v float64) string { return figure(int(v) / hour) }, SayY: func(v float64) string { return map[float64]string{0: "none", .5: "half", 1: "all"}[v] }}
	drying := leaves.Charted(axes, func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
		for _, r := range runs {
			k, n := b.fitted(r.degrees)
			var line [][2]float64
			for m := 0; m <= r.minutes; m += step {
				line = append(line, c.At(float64(m), math.Exp(-math.Pow(k*float64(m), n))))
			}
			out = append(out, leaves.Poly{At: line, Edge: 8, Ink: r.hue, Dash: r.dash})
		}
		return out
	})
	key := leaves.Draw{Low: 104, Most: 104, What: func(r leaves.Room) (out []leaves.Mark) {
		for i, x := range runs {
			a, y := r.W/2*float64(i/2), 52*float64(i%2)
			out = append(out, leaves.Poly{At: [][2]float64{{a, y + 25}, {a + 90, y + 25}}, Edge: 8, Ink: x.hue, Dash: x.dash}, leaves.Text{Words: fmt.Sprintf("%d °C: %d h %02d", x.degrees, x.minutes/hour, x.minutes%hour), X: a + 104, Y: y + 37, Px: smallPx, Least: leastPx, Room: r.W/2 - 110})
		}
		return out
	}}
	colours := measured.One(b.Tables, coloursTable)
	greens := func(r leaves.Room) (out []leaves.Mark) {
		const head, foot = 118.0, 60.0
		base, each := r.H-foot, r.W/float64(len(colours.Rows))
		most := -colours.Rows[0].Cells[0].Value
		for i, row := range colours.Rows {
			x, v := each*float64(i), row.Cells[0].Value
			long := (base - head) * max(0, -v) / most
			if long > 0 {
				out = append(out, leaves.Box(x+each*.15, base-long, each*.7, long, leaves.Fill{Hue: leaves.Green}, 4))
			}
			name := strings.TrimPrefix(strings.Replace(row.Of, "In natura", "Fresh", 1), "Dried at ")
			out = append(out, leaves.Text{Words: strings.Replace(strconv.FormatFloat(v, 'f', 1, 64), "-", "−", 1), X: x + each/2, Y: base - long - 18, Px: 40, Looks: leaves.Bold, Anchor: leaves.Middle}, leaves.Text{Words: name, X: x + each/2, Y: base + 44, Px: labelPx, Anchor: leaves.Middle, Room: each - 8, Least: leastPx})
		}
		return append(out, leaves.Line(0, base, r.W, base, 4, ""), leaves.Text{Words: "a* of a colour meter: below 0 is green, above 0 is red", Y: 34, Px: 32, Least: leastPx, Room: r.W})
	}
	say := says("Hotter air is quicker and saves no green: this basil lost it at every heat alike.")
	note := leaves.Note{Words: "Leaves of a purple basil in one laboratory, a layer 4 mm deep. The lines are the paper's own fitted curves, drawn to its drying times."}
	return beside(leaves.Leaf{
		Title: "The green that goes", Kind: compendium.Measured, Credit: "PMC9824209, CC BY 4.0, tables 2 and 3. Spread of a*: at most 0.7.", Middle: back(Science),
		Foot: []leaves.Button{b.to("", "herb/basil"), way("Oil by the week", Science, oilweekView, ""), way("Fresh for dried", Laboratory, freshView, "")},
	}, 1, []leaves.Block{bar("How long it takes", ""), leaves.Draw{What: drying, Low: 440, Weight: 1.4}, key}, []leaves.Block{bar("How green it stays", ""), leaves.Draw{What: greens, Low: 380, Weight: 1}, say, note})
}

// oilByTheWeek is what drying in the shade does to the oil of rosemary (FR-052).
func (b *Book) oilByTheWeek() leaves.Leaf {
	table := measured.One(b.Tables, shadeTable)
	var rows []barOf
	drawn := leaves.Table{Heads: []string{"Dried in the shade", "Weighed", "Oil, three tries"}, Shares: []float64{1.3, 1, 1.2}, Low: 58, Most: 84}
	for i, r := range table.Rows {
		oil, weighed := table.Cell(r.Of, "oil"), table.Cell(r.Of, "weight at distilling")
		fill := leaves.Fill{Hue: leaves.Yellow, Pattern: "dots"}
		if i == 0 {
			fill = herbFill
		}
		rows = append(rows, barOf{Name: r.Of, Says: leaves.Exact(oil.Value) + " mg", Value: oil.Value, Fill: fill})
		drawn.Rows = append(drawn.Rows, []string{r.Of, leaves.Exact(weighed.Value) + " g", leaves.Exact(oil.Value) + " ± " + leaves.Exact(oil.Spread) + " mg"})
	}
	words, _ := b.themeSays("drying-and-keeping", "No matter in what condition")
	t := b.one(herb, "rosemary")
	shot := func(low int) leaves.Block {
		return leaves.Shot{Picture: b.pages.Face(t), Says: "Rosemary", Low: low, Weight: 1}
	}
	chart := bars(rows, 340, .26)
	chart.Low, chart.Most = 90*len(rows), 130*len(rows)
	left := []leaves.Block{bar("Oil from 200 g of fresh rosemary", ""), chart, drawn}
	say := []leaves.Block{says("In this one study a week in the shade gave the most oil; after three weeks less than half of the fresh herb's was left to distil."), leaves.Note{Words: strings.Join(words, " ")}}
	return leaves.Leaf{
		Title: "Oil by the week", Kind: compendium.Measured, Middle: back(Science), Credit: "Table: PMC7355710, CC BY 4.0. Quoted: M. G. Kains, Culinary Herbs, 1912. " + b.pages.Credit(nil, t.Photographs[0]),
		Wide: []leaves.Column{{Share: 1.4, Blocks: left}, {Share: 1, Blocks: flat([]leaves.Block{shot(380)}, say)}}, Tall: flat([]leaves.Block{shot(400)}, left, say),
		Foot: []leaves.Button{b.to("", "herb/rosemary"), way("The green that goes", Science, greenView, ""), b.to("Hanging and drying", "method/dry")},
	}
}

// jars is a survey of oregano (FR-054).
func (b *Book) jars() leaves.Leaf {
	table := measured.One(b.Tables, jarsTable)
	of := func(row, head string) int { return int(table.Cell(row, head).Value) }
	const near, far = "UK and Ireland", "internet and other"
	tested := []int{of("Samples Tested", near), of("Samples Tested", far)}
	bad := []int{of("Samples Adulterated", near), of("Samples Adulterated", far)}
	all, others := tested[0]+tested[1], bad[0]+bad[1]
	other := leaves.Fill{Hue: leaves.Red, Pattern: "up"}
	draw := func(r leaves.Room) (out []leaves.Mark) {
		side, across := 0.0, 1
		for a := 5; a < 20; a++ {
			if s := min(r.W/float64(a), r.H/float64(pagesOf(all, a))); s > side {
				side, across = s, a
			}
		}
		left := (r.W - side*float64(across)) / 2
		for i := range all {
			x, y := left+side*(float64(i%across)+.14), side*(float64(i/across)+.08)
			w, h := side*.72, side*.84
			lid, fill := black, herbFill
			if i >= tested[0] {
				lid = white
			}
			if i < bad[0] || i >= tested[0] && i < tested[0]+bad[1] {
				fill = other
			}
			out = append(out, leaves.Box(x+w*.1, y, w*.8, h*.18, lid, 4), leaves.Box(x, y+h*.18, w, h*.82, fill, 4))
		}
		return out
	}
	key := leaves.Key{Across: 1, Rows: []leaves.Keyed{{Fill: herbFill, Words: "oregano and nothing else found"}, {Fill: other, Words: "other leaves in it"}, {Fill: black, Words: "black lid: bought in the UK or Ireland"}, {Fill: white, Words: "white lid: bought online or elsewhere"}}}
	say := says(fmt.Sprintf("%d of that study's samples, of %d tested, held other leaves as well: most often olive and then myrtle.", others, all))
	words, _ := b.themeSays("fraud-and-faults", "There was 100% agreement")
	t := b.one(herb, "oregano")
	shot := leaves.Shot{Picture: b.pages.Face(t), Says: "Oregano", Low: 320, Weight: 1}
	return leaves.Leaf{
		Title: "What was in the jar", Kind: compendium.Measured, Middle: back(Science),
		Credit: "PMC4907313, CC BY 4.0, table 2. One survey, its own samples; it says nothing of any maker or of jars sold since. " + b.pages.Credit(nil, t.Photographs[0]),
		Wide:   []leaves.Column{{Share: 1.5, Blocks: []leaves.Block{leaves.Draw{What: draw, Low: 700, Weight: 1}}}, {Share: 1, Blocks: []leaves.Block{shot, say, key, leaves.Say{Words: words}}}},
		Tall:   []leaves.Block{say, leaves.Draw{What: draw, Low: 800, Weight: 2}, pair(1, []leaves.Block{shot}, []leaves.Block{key}), leaves.Say{Words: words}},
	}
}

// themesList are the words of the subject by what they are of (FR-055).
func (b *Book) themesList() leaves.Leaf {
	l := compendium.List{Title: "Words of the subject", Credit: "Each theme names its sources.", Middle: back(Science)}
	for _, t := range b.all(theme) {
		l.Rows = append(l.Rows, leaves.Item{Name: t.Name, End: count(len(spoken(t.Words)), "sentences"), Act: b.pages.Act(told.Ref(theme + "/" + t.ID))})
	}
	return l.Leaf(0)
}

const saidEach = 7

// oneTheme is every sentence held of a theme, with the source of each.
func (b *Book) oneTheme(at leaves.Link) (leaves.Leaf, bool) {
	t := b.one(theme, at.ID)
	if t == nil {
		return leaves.Leaf{}, false
	}
	var all []cited.Words // a sentence each
	for _, w := range t.Words {
		for _, s := range w.Sentences {
			all = append(all, cited.Words{Sentences: []string{s}, From: w.From})
		}
	}
	part := leaves.PartOf(len(all), saidEach, at.From)
	var parts [][2]string
	for _, s := range all[part.From:part.To] {
		parts = append(parts, [2]string{brief(s.From.Name), s.Sentences[0]})
	}
	half := (len(parts) + 1) / 2
	like := b.own(theme, t, nil, leaves.Leaf{})
	return leaves.Leaf{
		Title: t.Name, Kind: compendium.Sourced, Credit: "Terms: " + briefly(all[part.From:part.To]) + ".", Middle: like.Middle, Matter: like.Matter, Listing: leaves.Listing{Rows: len(all), Wide: saidEach, Tall: saidEach},
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Told{Parts: parts[:half]}}}, {Share: 1, Blocks: []leaves.Block{leaves.Told{Parts: parts[half:]}}}}, Tall: []leaves.Block{leaves.Told{Parts: parts}},
	}, true
}
