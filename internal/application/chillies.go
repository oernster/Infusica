package application

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"

	"infusica/internal/domain/heat"
)

// The views of the chillies.
const (
	chilliView  = "chilli"
	speciesView = "species"
	heatsView   = "heats"
	quotedView  = "quoted"
	neitherView = "neither"
	howHotView  = "measured"
	feelView    = "feel"
	heatView    = "heat"
	coldView    = "cold"
	tingleView  = "tingle"
	manyHeats   = "One name, many heats"
)

func (b *Book) chillies(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.chilliCards(at.From), true
	case speciesView:
		return b.bySpecies(at.From), true
	case heatsView:
		return b.manyHeats(), true
	case quotedView:
		return b.heatList("Quoted, never measured here", "No paper that we read measured these; the range is the one usually quoted.", b.quotedOnly(), at.From), true
	case neitherView:
		return b.heatList("Neither measured nor quoted", "Our sources give no figure of heat for these, so there is none here.", b.neither(), at.From), true
	case chilliView:
		return b.oneChilli(at.ID)
	case howHotView:
		return b.howHot(), true
	case feelView:
		return b.feels(), true
	case heatView, coldView, tingleView:
		return b.feeling(at.View), true
	}
	return leaves.Leaf{}, false
}

func (b *Book) quotedOnly() []heat.Chilli {
	return b.heats(func(c heat.Chilli) bool { return c.Quoted() && !c.Measured() })
}

func (b *Book) neither() []heat.Chilli {
	return b.heats(func(c heat.Chilli) bool { return !c.Quoted() && !c.Measured() })
}

func (b *Book) heats(is func(heat.Chilli) bool) (out []heat.Chilli) {
	for _, c := range b.Heat {
		if is(c) {
			out = append(out, c)
		}
	}
	return out
}

// tells is what is known of the heat of a chilli.
func tells(c heat.Chilli) string {
	switch {
	case c.Measured():
		return count(len(c.Samples), "measured")
	case c.Quoted():
		return "a quoted range only"
	}
	return "nothing measured"
}

// chilliCards are the names (FR-040).
func (b *Book) chilliCards(from int) leaves.Leaf {
	all, last := b.pictured(b.kept(chilli))
	part := leaves.PartOf(len(all), cardsShown, from)
	var cards []leaves.Card
	for _, t := range all[part.From:part.To] {
		cards = append(cards, b.card(chilli, t, tells(heat.One(b.Heat, t.ID))))
	}
	return leaves.Leaf{
		Title: subjects[Chillies-1], Kind: compendium.Sourced, Credit: eachOwn, Listing: leaves.Listing{Rows: len(all), Wide: cardsShown, Tall: cardsShown},
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{bar(count(len(all), "names")+", kinds, shapes or shops' words; none has one heat", last), leaves.Grid{Cards: cards, Across: 4, Low: 270, Most: cardMost}}}},
		Tall: []leaves.Block{bar(count(len(all), "names")+"; none has one heat", last), leaves.Grid{Cards: cards, Across: 3, Low: 350, Most: cardMost}},
		Foot: []leaves.Button{way(manyHeats, Chillies, heatsView, ""), way("By species", Chillies, speciesView, "")},
	}
}

func (b *Book) bySpecies(from int) leaves.Leaf {
	all := b.kept(chilli)
	slices.SortStableFunc(all, func(x, y *almanac.Thing) int { return cmp.Compare(x.Group, y.Group) })
	out := b.list("Chillies by species", chilli, all, from, back(Chillies), bar(count(groupsOf(all), "species of Capsicum"), count(len(all), "names")))
	out.Foot = []leaves.Button{way(byName, Chillies, "", ""), way(manyHeats, Chillies, heatsView, "")}
	return out
}

// thousands writes a number of heat units to a whole one.
func thousands(v float64) string { return leaves.Digits(math.Round(v), 9) }

func (b *Book) heatList(title, over string, of []heat.Chilli, from int) leaves.Leaf {
	l := compendium.List{Title: title, Credit: "Quoted ranges: " + wiki + ". " + eachOwn, Middle: back(Chillies), Over: []leaves.Block{says(over)}, Wide: 14, Tall: deepRows - 1, Foot: []leaves.Button{way(manyHeats, Chillies, heatsView, "")}}
	for _, c := range of {
		t := b.one(chilli, c.ID)
		row := leaves.Item{Name: t.Name, Under: t.Under, Picture: b.pages.Face(t), Act: b.pages.Act(told.Ref(chilli + "/" + c.ID))}
		if c.Quoted() {
			row.Line = quotedRange(c)
		}
		l.Rows = append(l.Rows, row)
	}
	return l.Leaf(from)
}

func quotedRange(c heat.Chilli) string { return fromTo(c) + " SHU" }

// fromTo is the range quoted, one figure where the source gives but one.
func fromTo(c heat.Chilli) string {
	if c.Low == c.High {
		return thousands(c.High)
	}
	return thousands(c.Low) + " to " + thousands(c.High)
}

// The scale of heat: each line is ten times the last.
const (
	mildest = 10
	hottest = 2_000_000
)

var quotedFill = leaves.Fill{Hue: leaves.Yellow, Pattern: "up"}

// heatRows are, for each name, the range that is quoted as a bar and every sample as a dot. bare has one name alone,
// without its name and without the place for nothing found.
func (b *Book) heatRows(rows []heat.Chilli, bare bool) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const names, off, foot, deepest, most, tail, narrowest = 316.0, 210.0, 60.0, 46.0, 14.0, 80.0, 16.0
		left := names + off
		if bare {
			left = 40
		}
		step, bottom := (r.H-foot-40)/float64(len(rows)), r.H-foot
		at := func(v float64) float64 {
			return left + (r.W-tail-left)*(math.Log10(v)-math.Log10(mildest))/(math.Log10(hottest)-math.Log10(mildest))
		}
		for v := mildest; v <= hottest; v *= mildest {
			x := at(float64(v))
			out = append(out, leaves.Line(x, 0, x, bottom, 3, leaves.Grey), leaves.Text{Words: thousands(float64(v)), X: x, Y: bottom + 40, Px: leastPx, Anchor: leaves.Middle})
		}
		if !bare {
			out = append(out, leaves.Box(names, 0, off-60, bottom, white, 3), leaves.Text{Words: "none found", X: names + (off-60)/2, Y: bottom + 40, Px: leastPx, Anchor: leaves.Middle})
		}
		for i, c := range rows {
			y := step * (float64(i) + .5)
			if i > 0 {
				out = append(out, leaves.Line(0, y-step/2, r.W, y-step/2, 1.5, leaves.Grey))
			}
			if !bare {
				out = append(out, leaves.Text{Words: b.one(chilli, c.ID).Name, Y: y + 13, Px: labelPx, Least: leastPx, Room: names - 16})
			}
			deep, round := min(deepest, step-12), min(most, step*.3)
			if c.Quoted() {
				from := at(max(c.Low, mildest))
				out = append(out, leaves.Box(from, y-deep/2, max(narrowest, at(c.High)-from), deep, quotedFill, 3))
			}
			none := 0
			for _, s := range c.Samples {
				if s.None {
					out = append(out, leaves.Dot(names+30+float64(none)*34, y, leaves.Diamond, leaves.White, round)...)
					none++
					continue
				}
				shape, hue := leaves.Round, leaves.Red
				if s.Low {
					shape, hue = leaves.Down, leaves.Yellow
				}
				out = append(out, leaves.Dot(at(s.SHU), y, shape, hue, round)...)
			}
		}
		return out
	}
}

var (
	sampleSign = sign{Shape: leaves.Round, Fill: red, Words: "a sample, dried fruit"}
	lowSign    = sign{Shape: leaves.Down, Fill: yellow, Words: "capsaicin alone: too low"}
	noneSign   = sign{Shape: leaves.Diamond, Fill: white, Words: "a sample with none found"}
	quotedSign = sign{Bar: true, Fill: quotedFill, Words: "the range usually quoted"}
)

// manyHeats is every sample beside the ranges that are quoted (FR-041).
func (b *Book) manyHeats() leaves.Leaf {
	rows := b.heats(heat.Chilli.Measured)
	most := func(c heat.Chilli) (top float64) {
		for _, s := range c.Samples {
			top = max(top, s.SHU)
		}
		return top
	}
	slices.SortStableFunc(rows, func(x, y heat.Chilli) int { return cmp.Compare(most(x), most(y)) })
	samples, both, outside := 0, 0, 0
	var from []string
	for _, c := range rows {
		samples += len(c.Samples)
		for _, s := range c.Samples {
			if !slices.Contains(from, s.Paper) {
				from = append(from, s.Paper)
			}
		}
		if c.Quoted() && most(c) > 0 {
			both++
			if c.Outside() {
				outside++
			}
		}
	}
	hot := heat.One(b.Heat, "jalapeno").Samples
	first := fmt.Sprintf("Each mark is one sample in a laboratory: %d of them, from %d papers. One jalapeño variety gave %s from a field and %s from a hot greenhouse.", samples, len(from), thousands(hot[0].SHU), thousands(hot[1].SHU))
	second := fmt.Sprintf("Of the %d names that have a sample and a quoted range, %d have every sample outside it.", both, outside)
	note := leaves.Note{Words: "The quoted ranges never say whether the fruit was fresh or dried, so the two are not to be averaged."}
	key := signs(1, sampleSign, lowSign, noneSign, quotedSign)
	return leaves.Leaf{
		Title: manyHeats, Kind: compendium.Measured, Middle: back(Chillies),
		Credit: "Samples: " + strings.Join(from, ", ") + ", open papers, CC BY 4.0. Quoted ranges: " + wiki + ". Scoville heat units; each line is ten times the last.",
		Wide:   []leaves.Column{{Share: 2.5, Blocks: []leaves.Block{leaves.Draw{What: b.heatRows(rows, false), Low: 46*len(rows) + 100, Weight: 1}}}, {Share: 1, Blocks: []leaves.Block{says(first), key, says(second), note}}},
		Tall:   []leaves.Block{says(first), signs(2, sampleSign, lowSign, noneSign, quotedSign), leaves.Draw{What: b.heatRows(rows, false), Low: 54*len(rows) + 100, Weight: 1}, says(second), note},
		Foot:   []leaves.Button{way("How it is measured", Chillies, howHotView, ""), way(fmt.Sprintf("Quoted only: %d", len(b.quotedOnly())), Chillies, quotedView, ""), way(fmt.Sprintf("Neither: %d", len(b.neither())), Chillies, neitherView, "")},
	}
}

// sampleRow is a sample as a row: its heat, what it was of and how sure it is. A name that is the page's own is left out.
func sampleRow(name string, s heat.Sample) leaves.Item {
	row := leaves.Item{Before: thousands(s.SHU), Name: capital(strings.TrimPrefix(strings.TrimPrefix(s.Of, name+"; "), name+" cv. "))}
	switch {
	case s.None:
		row.Before, row.Under = "none", "none found that could be measured"
	case s.Low:
		row.Under = "capsaicin alone counted, so low"
	case s.Spread > 0:
		row.Under = "give or take " + thousands(s.Spread)
	default:
		row.Under = "no spread printed"
	}
	row.Under += "; " + s.Paper
	return row
}

// samplesShown is how many samples a page of a chilli has.
const samplesShown = 4

// oneChilli is the page of a chilli (FR-042).
func (b *Book) oneChilli(id string) (leaves.Leaf, bool) {
	t := b.one(chilli, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	c := heat.One(b.Heat, id)
	name := leaves.Name{Name: t.Name, Under: t.Under}
	var facts [][2]string
	for _, f := range t.Facts {
		facts = append(facts, [2]string{f.Name, f.Value})
	}
	var found []leaves.Block
	n := len(c.Samples)
	if n > 0 {
		rows := leaves.Items{First: 190, Low: 84}
		for _, s := range c.Samples[:min(n, samplesShown)] {
			rows.Rows = append(rows.Rows, sampleRow(t.Name, s))
		}
		head := numbered(n, "sample", "samples")
		if n > samplesShown {
			head += fmt.Sprintf(", %d of them", samplesShown)
		}
		found = append(found, bar(head, "Scoville heat units, dried fruit"), rows)
	}
	if c.Quoted() {
		found = append(found, bar("Usually quoted", quotedRange(c)), leaves.Note{Words: "Whether of fresh or dried fruit is not stated."})
	} else {
		found = append(found, leaves.Note{Words: "Our sources quote no range for it."})
	}
	if n == 0 {
		found = append(found, leaves.Note{Words: "No paper that we read measured it."})
	}
	var key []sign
	if c.Quoted() {
		key = append(key, quotedSign)
	}
	if slices.ContainsFunc(c.Samples, func(s heat.Sample) bool { return !s.None && !s.Low }) {
		key = append(key, sampleSign)
	}
	if slices.ContainsFunc(c.Samples, func(s heat.Sample) bool { return s.Low }) {
		key = append(key, lowSign)
	}
	if len(key) > 0 {
		found = append(found, leaves.Draw{What: b.heatRows([]heat.Chilli{plain(c)}, true), Low: 150, Most: 220}, signs(min(len(key), 2), key...))
	}
	var ways []leaves.Button
	for _, r := range t.See {
		ways = append(ways, b.to("", r))
	}
	see := leaves.See{Title: "See also", Ways: ways}
	say := []leaves.Block{leaves.Say{Words: t.Says()}, leaves.Facts{Rows: facts}}
	if len(t.Says()) == 0 {
		say[0] = leaves.Note{Words: "Our sources say nothing of it that can stand by itself."}
	}
	shots := t.Photographs[:min(1, len(t.Photographs))]
	credit := b.pages.Credit(t.Words, shots...)
	if c.Measured() {
		credit += " Samples: open papers, CC BY 4.0."
	}
	if c.Quoted() {
		credit += " Quoted range: " + wiki + "."
	}
	out := leaves.Leaf{Title: t.Name, Kind: compendium.Sourced, Credit: strings.TrimSpace(credit), Foot: []leaves.Button{way(manyHeats, Chillies, heatsView, "")}}
	if c.Measured() {
		out.Kind = compendium.Measured
	}
	var shot []leaves.Block
	if len(shots) > 0 {
		shot = b.pages.Shot(shots[0], 330, 0, 1)
		out.Tall = flat([]leaves.Block{leaves.Split{Weight: 1, Parts: []leaves.Column{{Share: 1, Blocks: shot}, {Share: 1, Blocks: []leaves.Block{name, say[0]}}}}, say[1]}, found, []leaves.Block{see})
	} else {
		out.Tall = flat([]leaves.Block{name}, say, found, []leaves.Block{see})
	}
	out.Wide = []leaves.Column{{Share: 1, Blocks: flat(shot, []leaves.Block{say[0], say[1], see})}, {Share: 1.15, Blocks: flat([]leaves.Block{name}, found)}}
	return b.own(chilli, t, b.kept(chilli), out), true
}

// plain is a chilli without the samples in which nothing was found, which have no place on the scale alone.
func plain(c heat.Chilli) heat.Chilli {
	c.Samples = slices.DeleteFunc(slices.Clone(c.Samples), func(s heat.Sample) bool { return s.None })
	return c
}
