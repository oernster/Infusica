package application

import (
	"strconv"
	"strings"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"

	"infusica/internal/domain/own"
)

// A sum of money is written to so many places. A blend is priced again for so many grams, about a jar of it.
const (
	moneyTo  = 2
	jarGrams = 100
)

func money(v float64) string { return strconv.FormatFloat(v, 'f', moneyTo, 64) }

// priceLine is a part with what it cost: a tap sets its price or its weight where it has none.
func (b *Book) priceLine(e record.Entry, no int) leaves.Asked {
	i := e.Lines[no]
	part, row := partPrice, leaves.Asked{Label: shortName(partCalledIn(i)), Value: "price not known"}
	if g := diary.Weighed(i.Grams); g != "" {
		row.Label = g + " " + row.Label // the weight first: where a name is long the end of the line is left out
	} else {
		part, row.Value = partGrams, "weight not known"
	}
	if c, known := i.Cost(); known {
		p, _ := record.Known(i.Price)
		row.Value = money(p) + " a kg: " + money(c)
	}
	row.Act = leaves.To(b.mine.Link(diary.FigureView, e.No, partSlot(no, part)))
	return row
}

// notCounted says which parts are missing from a sum of money and why.
func (b *Book) notCounted(e record.Entry) (out []string) {
	lacks := map[string][]string{}
	for _, i := range e.Lines {
		if _, known := i.Cost(); !known {
			what := "price"
			if i.Grams == "" {
				what = "weight"
			}
			lacks[what] = append(lacks[what], partCalledIn(i))
		}
	}
	for _, what := range []string{"price", "weight"} {
		if of := lacks[what]; len(of) > 0 {
			out = append(out, "The "+what+" of "+within(of)+" is not known, so the "+b.mine.SortOf(e.Sort).One+" cost more than this.")
		}
	}
	return out
}

// cost is what a blend or a trial of it cost: the price of each part, the sum with whatever has no price named, then the
// parts by weight over the same parts by cost (FR-104).
func (b *Book) cost(e record.Entry, from int) (leaves.Leaf, bool) {
	const plain = 72 // letters of a sentence that leave the room of a row
	const each, barsLow, barsTall, barsMost, low, most = 11, 144, 126, 230, 74, 106
	if len(e.Lines) == 0 {
		return leaves.Leaf{}, false
	}
	here := leaves.PartOf(len(e.Lines), each, from)
	head := b.mine.Entitled(e, "")
	head.Name = shortName(head.Name) // the page is about its parts
	rows := leaves.Lines{Title: "Tap a line to set its price a kilogram", Low: low, Most: most}
	for no := here.From; no < here.To; no++ {
		rows.Rows = append(rows.Rows, b.priceLine(e, no))
	}
	out := b.mine.Leaf("What it cost", "", leaves.Button{Label: "Back to it", Act: leaves.To(b.mine.Page(e))})
	out.Listing = leaves.Listing{Rows: len(e.Lines), Wide: each, Tall: each}
	left := []leaves.Block{head, rows}
	t, priced := e.Cost(), own.Priced(calledParts(e.Lines))
	if len(priced) == 0 {
		return beside(out, 1.2, left, []leaves.Block{diary.Loud("No price is known yet, so nothing can be added up."), says("Set the price of a kilogram of a part and its cost is worked out from what it weighs. Prices are in your own money.")}), true
	}
	out.Foot = []leaves.Button{{Label: "Clear the prices", Act: leaves.Write(func() leaves.Link { return b.mine.Change(e.Unpriced(), b.mine.Link(diary.CostView, e.No, "")) })}}
	keys, tallKeys, tallMost := 7, 6, 8
	label := "The whole " + b.mine.SortOf(e.Sort).One
	if !t.Whole() {
		label = "What is known of it"
		keys = tallKeys
	}
	missing := b.notCounted(e)
	if len(missing) > 1 {
		keys, tallKeys, tallMost = 4, 5, 5 // the sentences of both take their room
	} else if len(head.Hand) > 0 || len(strings.Join(missing, "")) > plain {
		tallKeys, tallMost = 5, 6
	}
	sums := []leaves.Block{leaves.Big{Label: label, Value: money(t.Sum), Fill: leaves.Yellow}}
	for _, m := range missing {
		sums = append(sums, diary.Loud(m))
	}
	if w := e.Weight(); t.Whole() && w.Sum > 0 {
		sums = append(sums, leaves.Big{Label: count(jarGrams, "g of it"), Value: money(t.Sum * jarGrams / w.Sum), Fill: leaves.Cyan})
	}
	note := []leaves.Block{leaves.Note{Words: "Only parts with a price are in the bars. Prices are in your own money."}}
	if t.Sum == 0 || len(priced) == 1 { // a bar of one part says nothing, one of nothing cannot be cut
		return beside(out, 1.1, left, append(sums, leaves.Note{Words: "Prices are in your own money."})), true
	}
	bars := func(keys, low int) []leaves.Block {
		return []leaves.Block{bar("Where the money goes", ""), leaves.Draw{What: cutBars(twice(priced)), Low: low + low, Most: barsMost + barsMost, Weight: 1}, keyed(twice(priced), keys, "By weight", "By cost")}
	}
	out = beside(out, 1.1, left, flat(sums, bars(keys, barsLow), note))
	if out.Tall = flat(left, sums, bars(tallKeys, barsTall), note); len(rows.Rows) > tallMost {
		out.Tall = flat(left, sums) // a longer list leaves a tall page no room for the bars
	}
	return out, true
}

// weighing are parts whose weights are what each cost, so that the bars of a blend draw them by that.
func weighing(of []record.Ingredient) []record.Ingredient {
	out := make([]record.Ingredient, len(of))
	for i, p := range of {
		c, _ := p.Cost()
		out[i] = record.Ingredient{Name: p.Name, Grams: strconv.FormatFloat(c, 'f', -1, 64)}
	}
	return out
}

// twice are the parts by weight and by cost.
func twice(of []record.Ingredient) []blended {
	return []blended{{head: ink.Words{Typed: "By weight"}, parts: of}, {head: ink.Words{Typed: "By cost"}, parts: weighing(of)}}
}
