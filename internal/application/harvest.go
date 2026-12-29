package application

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/harvests"

	"infusica/internal/domain/world"
)

const million = 1e6

// tonnes is a harvest in words, a large one in millions.
func tonnes(v float64) string {
	if v >= million {
		return leaves.Digits(v/million, 3) + " million t"
	}
	return leaves.Exact(math.Round(v)) + " t"
}

// grownMost are the crops, the greatest harvest of the last year first.
func (b *Book) grownMost() []world.Crop {
	all := slices.Clone(b.Crops)
	slices.SortStableFunc(all, func(x, y world.Crop) int { return cmp.Compare(now(y), now(x)) })
	return all
}

// now is the harvest of a crop in its last year.
func now(c world.Crop) float64 {
	f, _ := c.World.In(c.Last())
	return f.Value
}

// firstShare is what the first country has of a crop, in percent of the world's own row.
func firstShare(c world.Crop) float64 {
	f, _ := c.Top[0].Series.In(c.Last())
	return 100 * f.Value / now(c)
}

const faoCredit = fao + "."

// harvest is who grows how much (FR-065, FR-066).
func (b *Book) harvest() leaves.Leaf {
	all := b.grownMost()
	year := all[0].Last()
	rows := make([]barOf, len(all))
	table := leaves.Table{Heads: []string{"", "First grower", "Its share"}, Shares: []float64{1.4, 1.1, .7}, Low: 56, Most: 76}
	for i, c := range all {
		rows[i] = barOf{Name: c.Name, Says: tonnes(now(c)), Value: now(c), Fill: yellow}
		table.Rows = append(table.Rows, []string{c.Name, c.Top[0].Name, leaves.Num(math.Round(firstShare(c))) + "%"})
		table.Acts = append(table.Acts, leaves.To(leaves.At(World, cropView, c.ID)))
	}
	chart := bars(rows, now(all[0]), .36)
	chart.Low, chart.Most = 66*len(rows), 110*len(rows)
	first := says(fmt.Sprintf("The world's harvests in %d, as FAO counts them. Leafy herbs are missing: mint is the only one with a row of its own, from four countries. Saffron and turmeric have none.", year))
	note := leaves.Note{Words: "Some rows hold several spices at once and cannot be parted. Bars are to one scale, so vanilla's is only a line."}
	head := bar(fmt.Sprintf("World harvest, %d", year), "")
	return leaves.Leaf{
		Title: "Who grows how much", Kind: compendium.Sourced, Credit: faoCredit + " Some figures are FAO's own estimates; each crop's page marks them.", Middle: way("The world", World, "", ""),
		Wide: []leaves.Column{{Share: 1.4, Blocks: []leaves.Block{head, chart}}, {Share: 1.1, Blocks: []leaves.Block{table, first, note}}},
		Tall: []leaves.Block{first, head, chart, table, note},
		Foot: []leaves.Button{way("Cloves over the years", World, cropView, "cloves"), way("Pepper", World, cropView, "pepper"), way("What FAO's words cover", World, wordsView, "")},
	}
}

// crop is one harvest through the years, with who grows the most of it now.
func (b *Book) crop(id string) (leaves.Leaf, bool) {
	all := b.grownMost()
	i := slices.IndexFunc(all, func(c world.Crop) bool { return c.ID == id })
	if i < 0 {
		return leaves.Leaf{}, false
	}
	c := all[i]
	from, to := c.World.Years[0], c.Last()
	var years []leaves.Year
	estimated := false
	for k, y := range c.World.Years {
		guess := harvests.Flag(c.World.Flags[k]) != harvests.Official
		estimated = estimated || guess
		years = append(years, leaves.Year{Year: y, Value: c.World.Values[k], Estimate: guess})
	}
	key := []sign{{Bar: true, Fill: yellow, Words: "official"}}
	if estimated {
		key = append(key, sign{Bar: true, Fill: leaves.Fill{Hue: leaves.White, Pattern: "up"}, Words: "estimated or worked out"})
	}
	chart := []leaves.Block{bar("The world, tonnes a year", fmt.Sprintf("%d to %d", from, to)), leaves.Draw{What: leaves.Years(years, leaves.Yellow, from, to, 1980, 2000), Low: 420, Weight: 1}, signs(2, key...)}
	table := leaves.Table{Heads: []string{"The most in " + figure(to), "Tonnes", "How FAO has it"}, Shares: []float64{1.2, .8, 1}, Low: 60, Most: 90}
	for _, g := range c.Top {
		f, _ := g.Series.In(to)
		table.Rows = append(table.Rows, []string{g.Name, leaves.Exact(math.Round(f.Value)), f.Flag.Said()})
	}
	w, _ := c.World.In(to)
	facts := leaves.Facts{Rows: [][2]string{{"What FAO calls it", c.Item}, {fmt.Sprintf("The world in %d, %s", to, w.Flag.Said()), tonnes(w.Value)}, {"Countries with a figure", figure(c.Growers)}}}
	ways := make([]leaves.Button, len(c.Of))
	for k, r := range c.Of {
		ways[k] = b.to("", r)
	}
	next := all[(i+1)%len(all)]
	return beside(leaves.Leaf{
		Title: c.Name + " over the years", Kind: compendium.Sourced, Credit: faoCredit + " The world's figure is FAO's own row, never a sum of ours. Mainland China is a row by itself.", Middle: way("Harvests", World, harvestView, ""),
		Foot: []leaves.Button{way("Next: "+strings.ToLower(next.Name), World, cropView, next.ID), way("What FAO's words cover", World, wordsView, "")},
	}, 1.2, append(chart, facts), []leaves.Block{table, leaves.See{Title: "See also", Ways: ways}}), true
}

// faoWords is which spices share a row and which have none.
func (b *Book) faoWords() leaves.Leaf {
	var parts [][2]string
	for _, c := range b.Crops {
		var of []string
		for _, r := range c.Of {
			of = append(of, lowered(b.Almanac.One(r)))
		}
		parts = append(parts, [2]string{c.Name, "FAO's words: " + c.Item + ". Here: " + leaves.Joined(of) + "."})
	}
	parts = append(parts, [2]string{"No row at all", "Leafy herbs other than mint, saffron and turmeric. What is not counted is not known; it is not nothing."})
	half := (len(parts) + 1) / 2
	return leaves.Leaf{
		Title: "What FAO's words cover", Kind: compendium.Sourced, Credit: faoCredit, Middle: way("Harvests", World, harvestView, ""),
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Told{Parts: parts[:half]}}}, {Share: 1, Blocks: []leaves.Block{leaves.Told{Parts: parts[half:]}}}}, Tall: []leaves.Block{leaves.Told{Parts: parts}},
	}
}

// protected are the names that the United Kingdom protects.
func (b *Book) protected(from int) leaves.Leaf {
	l := compendium.List{
		Title: "Protected names", Credit: "Register of protected food names of the United Kingdom, Open Government Licence v3.0.", Middle: way("Places", World, placesView, ""), Wide: 12, Tall: 14,
		Over: []leaves.Block{says("Herbs, spices and foods named for them in one register: each a protected designation of origin or a protected geographical indication. The day is the one it gives, which may be that of the European Union before it.")},
	}
	for _, p := range b.Protected {
		row := leaves.Item{Name: p.Name, Under: p.Country + ", " + strings.TrimPrefix(p.Kind, "protected "), End: p.Since}
		if len(p.See) > 0 {
			row.Act = b.pages.Act(p.See[0])
		}
		l.Rows = append(l.Rows, row)
	}
	return l.Leaf(from)
}
